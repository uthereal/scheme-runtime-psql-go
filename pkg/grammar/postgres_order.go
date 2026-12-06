package grammar

import (
	"fmt"
	"strings"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// compileOrders compiles query ORDER BY clauses into SQL.
func (g *PostgresGrammar) compileOrders(
	state contract.QueryStateProvider,
	tracker *bindingsTracker,
) string {
	orders := state.GetOrders()
	if len(orders) == 0 {
		return ""
	}

	compiledParts := make([]string, 0, len(orders))
	for _, orderClause := range orders {
		if orderClause == nil {
			continue
		}
		part := g.compileOrder(orderClause, tracker)
		if part == "" {
			continue
		}
		compiledParts = append(compiledParts, part)
	}
	if len(compiledParts) == 0 {
		return ""
	}

	return fmt.Sprintf("ORDER BY %s", strings.Join(compiledParts, ", "))
}

// compileOrder compiles a single Order clause into SQL.
func (g *PostgresGrammar) compileOrder(
	order contract.Order,
	tracker *bindingsTracker,
) string {
	switch ord := order.(type) {
	case contract.ColumnOrder:
		return g.compileColumnOrder(ord)
	case contract.SubQueryOrder:
		return g.compileSubQueryOrder(ord, tracker)
	case contract.RawOrder:
		return g.compileRawOrder(ord)
	default:
		panic(fmt.Sprintf("unknown Order clause type: %T", order))
	}
}

// compileRawOrder compiles a raw SQL sorting expression.
func (g *PostgresGrammar) compileRawOrder(order contract.RawOrder) string {
	sql := order.GetSql()
	if sql == "" {
		return ""
	}
	direction := g.compileSortDirection(order.GetDirection(), "")
	if direction != "" {
		sql = fmt.Sprintf("%s %s", sql, direction)
	}
	return sql
}

// compileColumnOrder compiles a standard column sort order.
func (g *PostgresGrammar) compileColumnOrder(
	order contract.ColumnOrder,
) string {
	column := sanitizeColumn(order.GetColumn())
	direction := g.compileSortDirection(
		order.GetDirection(),
		order.GetUsingOperator(),
	)
	nulls := compileNullsOrder(order.GetNulls())

	sql := column
	if direction != "" {
		sql = fmt.Sprintf("%s %s", sql, direction)
	}
	if nulls != "" {
		sql = fmt.Sprintf("%s %s", sql, nulls)
	}
	return sql
}

// compileSubQueryOrder compiles a sort order based on a scalar subquery.
func (g *PostgresGrammar) compileSubQueryOrder(
	order contract.SubQueryOrder,
	tracker *bindingsTracker,
) string {
	query := order.GetQuery()
	if query == nil {
		return ""
	}

	subQuerySql := g.compileSelectWithTracker(query, tracker)
	direction := g.compileSortDirection(order.GetDirection(), "")
	nulls := compileNullsOrder(order.GetNulls())

	sql := fmt.Sprintf("(%s)", subQuerySql)
	if direction != "" {
		sql = fmt.Sprintf("%s %s", sql, direction)
	}
	if nulls != "" {
		sql = fmt.Sprintf("%s %s", sql, nulls)
	}
	return sql
}

// compileSortDirection compiles the sorting direction or custom USING
// operator.
func (g *PostgresGrammar) compileSortDirection(
	direction contract.SortDirection,
	customOperator contract.ComparisonOperator,
) string {
	switch direction {
	case contract.SortAsc, contract.SortDesc:
		return string(direction)
	case contract.SortUsing:
		if customOperator == "" {
			return ""
		}
		return fmt.Sprintf(string(direction), customOperator)
	default:
		return ""
	}
}

// compileNullsOrder validates and returns the NULLS ordering clause.
func compileNullsOrder(nulls contract.NullsOrder) string {
	switch nulls {
	case contract.NullsFirst, contract.NullsLast:
		return string(nulls)
	default:
		return ""
	}
}
