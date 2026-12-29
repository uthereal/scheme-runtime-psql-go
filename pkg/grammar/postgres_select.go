package grammar

import (
	"fmt"
	"strings"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// CompileSelect compiles a select QueryStateProvider into SELECT SQL.
func (g *PostgresGrammar) CompileSelect(
	state contract.QueryStateProvider,
) (string, []any) {
	tracker := &bindingsTracker{}
	sql := g.compileSelectWithTracker(state, tracker)
	return sql, tracker.values
}

// compileSelectWithTracker compiles a select query with the bindings tracker.
func (g *PostgresGrammar) compileSelectWithTracker(
	state contract.QueryStateProvider,
	tracker *bindingsTracker,
) string {
	var b strings.Builder
	b.Grow(256)
	writePart := func(part string) {
		if part == "" {
			return
		}

		if b.Len() > 0 {
			b.WriteByte(' ')
		}

		b.WriteString(part)
	}

	writePart(g.compileAggregate(state))
	writePart(g.compileColumns(state))
	writePart(g.compileFrom(state))
	writePart(g.compileWheres(state, tracker))
	writePart(g.compileGroups(state))
	writePart(g.compileHavings(state, tracker))
	writePart(g.compileOrders(state, tracker))
	writePart(g.compileLimit(state))
	writePart(g.compileOffset(state))

	return b.String()
}

// compileAggregate compiles select aggregate queries.
func (g *PostgresGrammar) compileAggregate(
	state contract.QueryStateProvider,
) string {
	agg := state.GetAggregate()
	if agg == nil {
		return ""
	}

	fn := contract.AggregateFunction(strings.ToUpper(string(agg.Function)))
	switch fn {
	case contract.AggCount, contract.AggSum, contract.AggAvg,
		contract.AggMin, contract.AggMax:
	default:
		panic(fmt.Sprintf("unsupported aggregate function: %s", agg.Function))
	}

	col := sanitizeColumn(agg.Column)
	if state.IsDistinct() {
		return fmt.Sprintf("SELECT %s(DISTINCT %s) AS aggregate", fn, col)
	}
	return fmt.Sprintf("SELECT %s(%s) AS aggregate", fn, col)
}

// compileColumns compiles select column projection lists.
func (g *PostgresGrammar) compileColumns(
	state contract.QueryStateProvider,
) string {
	// If aggregate compilation already handled selection, skip columns.
	if state.GetAggregate() != nil {
		return ""
	}

	cols := state.GetSelectedColumns()
	columnsSql := "*"
	if len(cols) > 0 {
		columnsSql = joinSanitizedColumns(cols)
	}

	if state.IsDistinct() {
		return fmt.Sprintf("SELECT DISTINCT %s", columnsSql)
	}
	return fmt.Sprintf("SELECT %s", columnsSql)
}

// compileFrom compiles the FROM table segment with an optional table alias.
func (g *PostgresGrammar) compileFrom(
	state contract.QueryStateProvider,
) string {
	table := sanitizeTable(state.GetSchemaName(), state.GetTableName())
	aliasProvider, ok := state.(contract.TableAliasProvider)
	if ok {
		alias := aliasProvider.GetTableAlias()
		if alias != "" {
			return fmt.Sprintf(
				"FROM %s AS %s",
				table,
				sanitizeIdentifier(alias),
			)
		}
	}

	return fmt.Sprintf("FROM %s", table)
}

// compileGroups compiles query GROUP BY columns.
func (g *PostgresGrammar) compileGroups(
	state contract.QueryStateProvider,
) string {
	groups := state.GetGroups()
	if len(groups) == 0 {
		return ""
	}
	return fmt.Sprintf("GROUP BY %s", joinSanitizedColumns(groups))
}

// compileLimit compiles query LIMIT boundaries.
func (g *PostgresGrammar) compileLimit(
	state contract.QueryStateProvider,
) string {
	lim, ok := state.GetLimit()
	if !ok {
		return ""
	}
	return fmt.Sprintf("LIMIT %d", lim)
}

// compileOffset compiles query OFFSET skips.
func (g *PostgresGrammar) compileOffset(
	state contract.QueryStateProvider,
) string {
	off, ok := state.GetOffset()
	if !ok {
		return ""
	}
	return fmt.Sprintf("OFFSET %d", off)
}
