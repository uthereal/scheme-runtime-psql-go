// Package testutil provides ephemeral PostgreSQL testcontainer helpers with
// fast template-database cloning for isolated integration tests.
package testutil

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// PostgresContainer represents a PostgreSQL container for testing.
type PostgresContainer struct {
	*tcpostgres.PostgresContainer

	mu             sync.Mutex
	dbNameTemplate string
	dbSeq          atomic.Uint64
}

// postgresImage defines the Docker image for PostgreSQL.
const postgresImage = "postgres:18-alpine"

// StartPostgresContainer starts a new PostgreSQL container using
// testcontainers.
func StartPostgresContainer(ctx context.Context) (*PostgresContainer, error) {
	pgContainer, err := tcpostgres.Run(
		ctx,
		postgresImage,
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("user"),
		tcpostgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog(
				"database system is ready to accept connections",
			).WithOccurrence(2).WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to start postgres container -> %w",
			err,
		)
	}

	return &PostgresContainer{
		PostgresContainer: pgContainer,
	}, nil
}

// StopPostgresContainer stops a PostgreSQL container.
func StopPostgresContainer(
	ctx context.Context,
	pgContainer *PostgresContainer,
) error {
	if pgContainer == nil {
		return nil
	}
	return pgContainer.Terminate(ctx)
}

// SetupTemplateDB creates a template database with the initial schema DDL.
func (c *PostgresContainer) SetupTemplateDB(
	ctx context.Context,
	dbNameTemplate string,
	schemaDDL string,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	ctxAdmin, cancelAdmin := context.WithTimeout(ctx, 10*time.Second)
	defer cancelAdmin()

	adminURL, err := c.baseURL(ctxAdmin)
	if err != nil {
		return err
	}

	adminConnStr := withDBPath(adminURL, "postgres")
	adminConn, err := pgx.Connect(ctxAdmin, adminConnStr)
	if err != nil {
		return fmt.Errorf("failed to connect to admin database -> %w", err)
	}
	defer func() {
		_ = adminConn.Close(context.WithoutCancel(ctxAdmin))
	}()

	safeTemplateDBName := pgx.Identifier{dbNameTemplate}.Sanitize()
	createQ := fmt.Sprintf("CREATE DATABASE %s", safeTemplateDBName)
	_, err = adminConn.Exec(ctxAdmin, createQ)
	if err != nil {
		return fmt.Errorf(
			"failed to create template db %s -> %w",
			dbNameTemplate,
			err,
		)
	}

	ctxTarget, cancelTarget := context.WithTimeout(ctx, 30*time.Second)
	defer cancelTarget()

	targetConnStr := withDBPath(adminURL, dbNameTemplate)
	targetConn, err := pgx.Connect(ctxTarget, targetConnStr)
	if err != nil {
		dropDatabase(ctx, adminConnStr, dbNameTemplate)
		return fmt.Errorf("failed to connect to template database -> %w", err)
	}

	_, err = targetConn.Exec(ctxTarget, schemaDDL)
	if err != nil {
		_ = targetConn.Close(context.WithoutCancel(ctxTarget))
		dropDatabase(ctx, adminConnStr, dbNameTemplate)
		return fmt.Errorf(
			"failed to initialize template database schema -> %w",
			err,
		)
	}
	err = targetConn.Close(context.WithoutCancel(ctxTarget))
	if err != nil {
		dropDatabase(ctx, adminConnStr, dbNameTemplate)
		return fmt.Errorf(
			"failed to close template database connection -> %w",
			err,
		)
	}

	ctxTemplate, cancelTemplate := context.WithTimeout(ctx, 10*time.Second)
	defer cancelTemplate()

	alterQ := fmt.Sprintf(
		"ALTER DATABASE %s IS_TEMPLATE = true",
		safeTemplateDBName,
	)
	_, err = adminConn.Exec(ctxTemplate, alterQ)
	if err != nil {
		dropDatabase(ctx, adminConnStr, dbNameTemplate)
		return fmt.Errorf(
			"failed to set template db %s to template -> %w",
			dbNameTemplate,
			err,
		)
	}

	c.dbNameTemplate = dbNameTemplate
	return nil
}

// CreateDB creates a new isolated database cloned from the template.
// It returns the pgx connection, cleanup function, and any error.
func (c *PostgresContainer) CreateDB(
	ctx context.Context,
	t *testing.T,
) (db contract.DB, cleanup func(), err error) {
	t.Helper()

	c.mu.Lock()
	templateName := c.dbNameTemplate
	if templateName == "" {
		c.mu.Unlock()
		return nil, nil, errors.New(
			"template database not initialized -> call SetupTemplateDB first",
		)
	}

	seq := c.dbSeq.Add(1)
	hash := md5.Sum([]byte(t.Name()))
	dbName := fmt.Sprintf(
		"test_db_%s_%d",
		hex.EncodeToString(hash[:8]),
		seq,
	)

	ctxAdmin, cancelAdmin := context.WithTimeout(ctx, 10*time.Second)
	defer cancelAdmin()

	adminURL, err := c.baseURL(ctxAdmin)
	if err != nil {
		c.mu.Unlock()
		return nil, nil, err
	}

	adminConnStr := withDBPath(adminURL, "postgres")
	adminConn, err := pgx.Connect(ctxAdmin, adminConnStr)
	if err != nil {
		c.mu.Unlock()
		return nil, nil, fmt.Errorf("failed to connect to admin db -> %w", err)
	}

	safeDBName := pgx.Identifier{dbName}.Sanitize()
	safeTemplateName := pgx.Identifier{templateName}.Sanitize()
	cmd := fmt.Sprintf(
		"CREATE DATABASE %s WITH TEMPLATE %s",
		safeDBName,
		safeTemplateName,
	)
	_, err = adminConn.Exec(ctxAdmin, cmd)
	_ = adminConn.Close(context.WithoutCancel(ctxAdmin))
	c.mu.Unlock()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to clone template -> %w", err)
	}

	ctxTarget, cancelTarget := context.WithTimeout(ctx, 10*time.Second)
	defer cancelTarget()

	targetConnStr := withDBPath(adminURL, dbName)
	conn, err := pgx.Connect(ctxTarget, targetConnStr)
	if err != nil {
		dropDatabase(ctx, adminConnStr, dbName)
		return nil, nil, fmt.Errorf("failed to connect to cloned db -> %w", err)
	}

	cleanup = func() {
		ctxCleanup, cancelCleanup := context.WithTimeout(
			context.WithoutCancel(ctx),
			10*time.Second,
		)
		defer cancelCleanup()

		_ = conn.Close(ctxCleanup)
		dropDatabase(ctxCleanup, adminConnStr, dbName)
	}

	return conn, cleanup, nil
}

// baseURL returns the parsed connection URL for the container.
func (c *PostgresContainer) baseURL(ctx context.Context) (*url.URL, error) {
	rawConn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf(
			"failed to get base admin connection string -> %w",
			err,
		)
	}

	parsed, err := url.Parse(rawConn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse connection string -> %w", err)
	}
	return parsed, nil
}

// withDBPath returns a copy of base with its path set to /<dbName>.
func withDBPath(base *url.URL, dbName string) string {
	cloned := *base
	cloned.Path = "/" + dbName
	return cloned.String()
}

// dropDatabase forcefully drops dbName using a fresh admin connection.
func dropDatabase(ctx context.Context, adminConnStr string, dbName string) {
	ctxDrop, cancelDrop := context.WithTimeout(
		context.WithoutCancel(ctx),
		10*time.Second,
	)
	defer cancelDrop()

	conn, err := pgx.Connect(ctxDrop, adminConnStr)
	if err != nil {
		return
	}
	defer func() {
		_ = conn.Close(ctxDrop)
	}()

	drop := fmt.Sprintf(
		"DROP DATABASE IF EXISTS %s WITH (FORCE)",
		pgx.Identifier{dbName}.Sanitize(),
	)
	_, _ = conn.Exec(ctxDrop, drop)
}
