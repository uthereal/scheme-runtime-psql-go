package grammar

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// CompileInsert compiles an INSERT statement for multiple rows of column
// values using PostgreSQL UNNEST array functions.
func (g *PostgresGrammar) CompileInsert(
	state contract.QueryStateProvider,
	values [][]contract.ColumnValue,
) (string, []any) {
	if len(values) == 0 {
		return "", nil
	}

	var rawColumns []string
	mapColumnToIndex := make(map[string]int)
	for _, row := range values {
		for _, colVal := range row {
			_, ok := mapColumnToIndex[colVal.Column]
			if !ok {
				mapColumnToIndex[colVal.Column] = len(rawColumns)
				rawColumns = append(rawColumns, colVal.Column)
			}
		}
	}
	if len(rawColumns) == 0 {
		return "", nil
	}

	tracker := &bindingsTracker{values: make([]any, 0, len(rawColumns))}
	table := sanitizeTable(state.GetSchemaName(), state.GetTableName())
	columns := sanitizeColumns(rawColumns)

	// Vertically slice values into per-column arrays using a single
	// contiguous backing slice.
	backing := make([]any, len(columns)*len(values))
	columnArrays := make([][]any, len(columns))
	for i := range columns {
		columnArrays[i] = backing[i*len(values) : (i+1)*len(values)]
	}

	for rowIndex, row := range values {
		for _, colVal := range row {
			colIndex := mapColumnToIndex[colVal.Column]
			columnArrays[colIndex][rowIndex] = colVal.Value
		}
	}

	// Bind each column's array as a single placeholder with explicit
	// PostgreSQL casting.
	placeholders := make([]string, len(columns))
	selectCols := make([]string, len(columns))
	aliasCols := make([]string, len(columns))
	for i, colName := range rawColumns {
		suffix, typedArray, isArray := state.GetColumnCastAndTypedSlice(
			colName,
			columnArrays[i],
		)
		alias := fmt.Sprintf("unnested_column_%d", i+1)
		aliasCols[i] = alias
		if isArray {
			placeholders[i] = tracker.Bind(typedArray) + "::text[]"
			selectCols[i] = "unnested." + alias + suffix
		} else {
			placeholders[i] = tracker.Bind(typedArray) + suffix
			selectCols[i] = "unnested." + alias
		}
	}

	sql := fmt.Sprintf(
		"INSERT INTO %s (%s) SELECT %s FROM UNNEST(%s) AS unnested(%s)",
		table,
		strings.Join(columns, ", "),
		strings.Join(selectCols, ", "),
		strings.Join(placeholders, ", "),
		strings.Join(aliasCols, ", "),
	)

	conflictSql := g.compileOnConflict(state.GetOnConflict())
	if conflictSql != "" {
		sql = fmt.Sprintf("%s %s", sql, conflictSql)
	}

	return sql, tracker.values
}

// CompileInsertReturning compiles an INSERT statement and appends a
// RETURNING clause.
func (g *PostgresGrammar) CompileInsertReturning(
	state contract.QueryStateProvider,
	values [][]contract.ColumnValue,
	returning []string,
) (string, []any) {
	sql, bindings := g.CompileInsert(state, values)
	if sql == "" {
		return "", nil
	}
	return appendReturning(sql, returning), bindings
}

// CompileUpdate compiles an UPDATE statement for a slice of assignment
// values.
func (g *PostgresGrammar) CompileUpdate(
	state contract.QueryStateProvider,
	values []contract.ColumnValue,
) (string, []any) {
	if len(values) == 0 {
		return "", nil
	}

	tracker := &bindingsTracker{values: make([]any, 0, len(values))}
	table := sanitizeTable(state.GetSchemaName(), state.GetTableName())

	assignments := make([]string, len(values))
	for i, val := range values {
		placeholder := tracker.Bind(val.Value)
		assignments[i] = fmt.Sprintf(
			"%s = %s",
			sanitizeColumn(val.Column),
			placeholder,
		)
	}

	sql := fmt.Sprintf(
		"UPDATE %s SET %s",
		table,
		strings.Join(assignments, ", "),
	)

	wheresSql := g.compileWheresRaw(state.GetWheres(), tracker)
	if wheresSql != "" {
		sql = fmt.Sprintf("%s WHERE %s", sql, wheresSql)
	}

	return sql, tracker.values
}

// CompileUpdateReturning compiles an UPDATE statement and appends a
// RETURNING clause.
func (g *PostgresGrammar) CompileUpdateReturning(
	state contract.QueryStateProvider,
	values []contract.ColumnValue,
	returning []string,
) (string, []any) {
	sql, bindings := g.CompileUpdate(state, values)
	if sql == "" {
		return "", nil
	}
	return appendReturning(sql, returning), bindings
}

// CompileDelete compiles a DELETE statement.
func (g *PostgresGrammar) CompileDelete(
	state contract.QueryStateProvider,
) (string, []any) {
	tracker := &bindingsTracker{}
	table := sanitizeTable(state.GetSchemaName(), state.GetTableName())

	sql := fmt.Sprintf("DELETE FROM %s", table)
	wheresSql := g.compileWheresRaw(state.GetWheres(), tracker)
	if wheresSql != "" {
		sql = fmt.Sprintf("%s WHERE %s", sql, wheresSql)
	}

	return sql, tracker.values
}

// CompileDeleteReturning compiles a DELETE statement and appends a
// RETURNING clause.
func (g *PostgresGrammar) CompileDeleteReturning(
	state contract.QueryStateProvider,
	returning []string,
) (string, []any) {
	sql, bindings := g.CompileDelete(state)
	return appendReturning(sql, returning), bindings
}

// compileOnConflict formats an ON CONFLICT clause for insert statements.
func (g *PostgresGrammar) compileOnConflict(
	clause *contract.OnConflictClause,
) string {
	if clause == nil || clause.Action == contract.OnConflictNone {
		return ""
	}

	wrappedConflicts := make([]string, len(clause.ConflictColumns))
	for i, col := range clause.ConflictColumns {
		wrappedConflicts[i] = pgx.Identifier{col}.Sanitize()
	}
	conflictTarget := strings.Join(wrappedConflicts, ", ")

	switch clause.Action {
	case contract.OnConflictDoNothing:
		return formatDoNothing(conflictTarget)
	case contract.OnConflictDoUpdate:
		if len(wrappedConflicts) == 0 || len(clause.UpdateColumns) == 0 {
			return formatDoNothing(conflictTarget)
		}
		updates := make([]string, len(clause.UpdateColumns))
		for i, col := range clause.UpdateColumns {
			sanitized := pgx.Identifier{col}.Sanitize()
			updates[i] = fmt.Sprintf("%s = EXCLUDED.%s", sanitized, sanitized)
		}
		return fmt.Sprintf(
			"ON CONFLICT (%s) DO UPDATE SET %s",
			conflictTarget,
			strings.Join(updates, ", "),
		)
	default:
		return ""
	}
}

// appendReturning appends a RETURNING clause to sql when returning is
// non-empty.
func appendReturning(sql string, returning []string) string {
	if len(returning) == 0 {
		return sql
	}
	return fmt.Sprintf(
		"%s RETURNING %s",
		sql,
		strings.Join(sanitizeColumns(returning), ", "),
	)
}

// formatDoNothing formats an ON CONFLICT DO NOTHING clause with an optional
// target column list.
func formatDoNothing(conflictTarget string) string {
	if conflictTarget != "" {
		return fmt.Sprintf("ON CONFLICT (%s) DO NOTHING", conflictTarget)
	}
	return "ON CONFLICT DO NOTHING"
}
