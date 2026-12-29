// Package grammar compiles QueryStateProvider ASTs into parameterized
// PostgreSQL SQL statements and positional bind values.
package grammar

import (
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// PostgresGrammar compiles QueryStateProvider nodes into PostgreSQL-compatible
// SQL strings and positional bind values.
type PostgresGrammar struct{}

// tableCacheKey keys memoized schema-qualified SQL table names.
type tableCacheKey struct {
	schema string
	table  string
}

var _ contract.SQLCompiler = (*PostgresGrammar)(nil)

// identCache memoizes escaped SQL column, table, and alias identifiers.
var identCache sync.Map

// tableCache memoizes escaped schema-qualified table identifiers.
var tableCache sync.Map

// NewPostgresGrammar constructs a new PostgresGrammar.
func NewPostgresGrammar() *PostgresGrammar {
	return &PostgresGrammar{}
}

// sanitizeIdentifier escapes a single or dot-separated SQL identifier.
func sanitizeIdentifier(identifier string) string {
	v, ok := identCache.Load(identifier)
	if ok {
		escaped, isStr := v.(string)
		if isStr {
			return escaped
		}
	}

	var escaped string
	switch strings.Contains(identifier, ".") {
	case true:
		escaped = pgx.Identifier(strings.Split(identifier, ".")).Sanitize()
	case false:
		escaped = pgx.Identifier{identifier}.Sanitize()
	}

	identCache.Store(identifier, escaped)
	return escaped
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

// joinSanitizedColumns formats cols as a comma-separated sanitized SQL list.
func joinSanitizedColumns(cols []string) string {
	var b strings.Builder
	b.Grow(len(cols) * 16)
	for i, col := range cols {
		if i > 0 {
			b.WriteString(", ")
		}

		b.WriteString(sanitizeColumn(col))
	}

	return b.String()
}

// sanitizeTable sanitizes a schema-qualified or unqualified table name.
func sanitizeTable(schema string, table string) string {
	key := tableCacheKey{schema: schema, table: table}
	v, ok := tableCache.Load(key)
	if ok {
		escaped, isStr := v.(string)
		if isStr {
			return escaped
		}
	}

	var escaped string
	switch schema == "" {
	case true:
		escaped = pgx.Identifier{table}.Sanitize()
	case false:
		escaped = pgx.Identifier{schema, table}.Sanitize()
	}

	tableCache.Store(key, escaped)
	return escaped
}
