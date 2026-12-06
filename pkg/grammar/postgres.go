// Package grammar compiles QueryStateProvider ASTs into parameterized
// PostgreSQL SQL statements and positional bind values.
package grammar

import (
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// PostgresGrammar compiles QueryStateProvider nodes into PostgreSQL-compatible
// SQL strings and positional bind values.
type PostgresGrammar struct{}

var _ contract.SQLCompiler = (*PostgresGrammar)(nil)

// NewPostgresGrammar constructs a new PostgresGrammar.
func NewPostgresGrammar() *PostgresGrammar {
	return &PostgresGrammar{}
}

// sanitizeIdentifier escapes a single or dot-separated SQL identifier.
func sanitizeIdentifier(identifier string) string {
	if !strings.Contains(identifier, ".") {
		return pgx.Identifier{identifier}.Sanitize()
	}
	return pgx.Identifier(strings.Split(identifier, ".")).Sanitize()
}

// sanitizeColumn sanitizes a column identifier for PostgreSQL query
// construction, preserving wildcards (* and table.*).
func sanitizeColumn(identifier string) string {
	if identifier == "*" {
		return "*"
	}

	before, ok := strings.CutSuffix(identifier, ".*")
	if ok {
		return sanitizeIdentifier(before) + ".*"
	}

	return sanitizeIdentifier(identifier)
}

// sanitizeColumns sanitizes each column identifier in cols.
func sanitizeColumns(cols []string) []string {
	wrapped := make([]string, len(cols))
	for i, col := range cols {
		wrapped[i] = sanitizeColumn(col)
	}
	return wrapped
}

// sanitizeTable sanitizes a schema-qualified or unqualified table name.
func sanitizeTable(schema string, table string) string {
	if schema == "" {
		return pgx.Identifier{table}.Sanitize()
	}
	return pgx.Identifier{schema, table}.Sanitize()
}
