package contract

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB defines the interface for database execution operations.
type DB interface {
	// Exec executes a query without returning any rows, typically an INSERT,
	// UPDATE, or DELETE.
	Exec(
		ctxExec context.Context,
		sql string,
		arguments ...any,
	) (pgconn.CommandTag, error)

	// Query executes a query that returns multiple rows, typically a SELECT.
	Query(
		ctxQuery context.Context,
		sql string,
		arguments ...any,
	) (pgx.Rows, error)

	// QueryRow executes a query that is expected to return at most one row.
	QueryRow(
		ctxQueryRow context.Context,
		sql string,
		arguments ...any,
	) pgx.Row

	// Begin starts a new transaction with default options.
	Begin(ctxBegin context.Context) (pgx.Tx, error)

	// CopyFrom bulk-inserts rows into tableName using the PostgreSQL COPY
	// protocol.
	CopyFrom(
		ctxCopy context.Context,
		tableName pgx.Identifier,
		columnNames []string,
		rowSrc pgx.CopyFromSource,
	) (affected int64, err error)
}

// ErrMultipleRowsAffected is returned when a single-row mutation affects
// multiple rows.
var ErrMultipleRowsAffected = errors.New("multiple rows affected")
