package testutil_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/testutil"
)

func TestPostgresContainer_Lifecycle(t *testing.T) {
	t.Parallel()

	ctxTimeout, cancelTimeout := context.WithTimeout(
		t.Context(),
		2*time.Minute,
	)
	defer cancelTimeout()

	assert.NoError(t, testutil.StopPostgresContainer(ctxTimeout, nil))

	ctxCanceled, cancelNow := context.WithCancel(t.Context())
	cancelNow()
	_, err := testutil.StartPostgresContainer(ctxCanceled)
	assert.Error(t, err)

	pgContainer, err := testutil.StartPostgresContainer(ctxTimeout)
	require.NoError(t, err)

	t.Cleanup(func() {
		ctxStop, cancelStop := context.WithTimeout(
			context.WithoutCancel(ctxTimeout),
			30*time.Second,
		)
		defer cancelStop()
		err := testutil.StopPostgresContainer(ctxStop, pgContainer)
		assert.NoError(t, err)
	})

	assert.NotNil(t, pgContainer)

	_, _, err = pgContainer.CreateDB(ctxTimeout, t)
	assert.Error(t, err)

	err = pgContainer.SetupTemplateDB(
		ctxTimeout,
		"bad_template_db",
		"INVALID SQL SYNTAX;",
	)
	assert.Error(t, err)

	schemaDDL := `CREATE TABLE test_table (id INT PRIMARY KEY);`
	err = pgContainer.SetupTemplateDB(
		ctxTimeout,
		"test_template_db",
		schemaDDL,
	)
	require.NoError(t, err)

	err = pgContainer.SetupTemplateDB(
		ctxTimeout,
		"test_template_db",
		schemaDDL,
	)
	assert.Error(t, err)

	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			db, cleanup, err := pgContainer.CreateDB(ctxTimeout, t)
			if !assert.NoError(t, err) || !assert.NotNil(t, db) {
				return
			}
			defer cleanup()

			_, err = db.Exec(
				ctxTimeout,
				"INSERT INTO test_table (id) VALUES ($1)",
				i+1,
			)
			assert.NoError(t, err)
		})
	}
	wg.Wait()
}
