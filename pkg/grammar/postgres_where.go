package grammar

import (
	"fmt"
	"strings"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// compileWheres compiles a query state's WHERE clauses.
func (g *PostgresGrammar) compileWheres(
	state contract.QueryStateProvider,
	tracker *bindingsTracker,
) string {
	wheresSql := g.compileWheresRaw(state.GetWheres(), tracker)
	if wheresSql == "" {
		return ""
	}
	return fmt.Sprintf("WHERE %s", wheresSql)
}

// compileHavings compiles a query state's HAVING clauses.
func (g *PostgresGrammar) compileHavings(
	state contract.QueryStateProvider,
	tracker *bindingsTracker,
) string {
	havingsSql := g.compileWheresRaw(state.GetHavings(), tracker)
	if havingsSql == "" {
		return ""
	}
	return fmt.Sprintf("HAVING %s", havingsSql)
}

// compileWheresRaw transforms a slice of generic Where interfaces into SQL.
func (g *PostgresGrammar) compileWheresRaw(
	wheres []contract.Where,
	tracker *bindingsTracker,
) string {
	if len(wheres) == 0 {
		return ""
	}

	var sb strings.Builder

	for _, w := range wheres {
		if w == nil {
			continue
		}

		var conditionSql string
		switch cond := w.(type) {
		case contract.JsonWhere:
			conditionSql = g.compileJsonWhere(cond, tracker)
		case contract.SubQueryWhere:
			conditionSql = g.compileSubQueryWhere(cond, tracker)
		case contract.DateWhere:
			conditionSql = g.compileDateWhere(cond, tracker)
		case contract.ColumnWhere:
			conditionSql = g.compileColumnWhere(cond)
		case contract.BetweenWhere:
			conditionSql = g.compileBetweenWhere(cond, tracker)
		case contract.InWhere:
			conditionSql = g.compileInWhere(cond, tracker)
		case contract.BasicWhere:
			conditionSql = g.compileBasicWhere(cond, tracker)
		case contract.ExistsWhere:
			conditionSql = g.compileExistsWhere(cond, tracker)
		case contract.NullWhere:
			conditionSql = g.compileNullWhere(cond)
		case contract.NestedWhere:
			conditionSql = g.compileNestedWhere(cond, tracker)
		case contract.RawWhere:
			conditionSql = g.compileRawWhere(cond, tracker)
		default:
			panic(fmt.Sprintf("unknown Where condition type: %T", w))
		}

		if conditionSql == "" {
			continue
		}

		boolean := w.GetBoolean()
		switch boolean {
		case "":
			boolean = contract.BoolAnd
		case contract.BoolAnd, contract.BoolOr:
		default:
			panic(fmt.Sprintf("unsupported boolean operator: %s", boolean))
		}

		if sb.Len() > 0 {
			sb.WriteByte(' ')
			sb.WriteString(string(boolean))
			sb.WriteByte(' ')
		}
		sb.WriteString(conditionSql)
	}

	return sb.String()
}

// compileBasicWhere compiles standard column-value conditions.
func (g *PostgresGrammar) compileBasicWhere(
	w contract.BasicWhere,
	tracker *bindingsTracker,
) string {
	placeholder := tracker.Bind(w.GetValue())
	return fmt.Sprintf(
		"%s %s %s",
		sanitizeColumn(w.GetColumn()),
		string(w.GetOperator()),
		placeholder,
	)
}

// compileNullWhere compiles null check conditions.
func (g *PostgresGrammar) compileNullWhere(w contract.NullWhere) string {
	op := "IS NULL"
	if w.IsNot() {
		op = "IS NOT NULL"
	}
	return fmt.Sprintf("%s %s", sanitizeColumn(w.GetColumn()), op)
}

// compileInWhere compiles membership conditions.
func (g *PostgresGrammar) compileInWhere(
	w contract.InWhere,
	tracker *bindingsTracker,
) string {
	vals := w.GetValues()
	if len(vals) == 0 {
		if w.IsNot() {
			return "1 = 1"
		}
		return "1 = 0"
	}

	placeholders := make([]string, len(vals))
	for i, val := range vals {
		placeholders[i] = tracker.Bind(val)
	}

	op := string(contract.OpIn)
	if w.IsNot() {
		op = string(contract.OpNotIn)
	}

	return fmt.Sprintf(
		"%s %s (%s)",
		sanitizeColumn(w.GetColumn()),
		op,
		strings.Join(placeholders, ", "),
	)
}

// compileBetweenWhere compiles range-boundary conditions.
func (g *PostgresGrammar) compileBetweenWhere(
	w contract.BetweenWhere,
	tracker *bindingsTracker,
) string {
	op := string(contract.OpBetween)
	if w.IsNot() {
		op = string(contract.OpNotBetween)
	}
	pMin := tracker.Bind(w.GetMin())
	pMax := tracker.Bind(w.GetMax())
	return fmt.Sprintf(
		"%s %s %s AND %s",
		sanitizeColumn(w.GetColumn()),
		op,
		pMin,
		pMax,
	)
}

// compileNestedWhere compiles logical sub-groups enclosed in parentheses.
func (g *PostgresGrammar) compileNestedWhere(
	w contract.NestedWhere,
	tracker *bindingsTracker,
) string {
	query := w.GetQuery()
	if query == nil {
		return ""
	}

	sql := g.compileWheresRaw(query.GetWheres(), tracker)
	if sql == "" {
		return ""
	}
	if w.IsNegated() {
		return fmt.Sprintf("NOT (%s)", sql)
	}
	return fmt.Sprintf("(%s)", sql)
}

// compileRawWhere compiles raw SQL condition fragments with ? placeholders.
func (g *PostgresGrammar) compileRawWhere(
	w contract.RawWhere,
	tracker *bindingsTracker,
) string {
	sql := w.GetSql()
	for _, bindVal := range w.GetBindings() {
		if !strings.Contains(sql, "?") {
			break
		}
		placeholder := tracker.Bind(bindVal)
		sql = strings.Replace(sql, "?", placeholder, 1)
	}
	return sql
}

// compileColumnWhere compiles comparisons of columns with other columns.
func (g *PostgresGrammar) compileColumnWhere(w contract.ColumnWhere) string {
	return fmt.Sprintf(
		"%s %s %s",
		sanitizeColumn(w.GetFirst()),
		string(w.GetOperator()),
		sanitizeColumn(w.GetSecond()),
	)
}

// compileDateWhere compiles date-specific operations.
func (g *PostgresGrammar) compileDateWhere(
	w contract.DateWhere,
	tracker *bindingsTracker,
) string {
	column := sanitizeColumn(w.GetColumn())
	placeholder := tracker.Bind(w.GetValue())
	operator := string(w.GetOperator())

	switch strings.ToLower(w.GetType()) {
	case "date", "time":
		return fmt.Sprintf(
			"%s::%s %s %s",
			column,
			strings.ToLower(w.GetType()),
			operator,
			placeholder,
		)
	case "year", "month", "day":
		return fmt.Sprintf(
			"EXTRACT(%s FROM %s) %s %s",
			strings.ToUpper(w.GetType()),
			column,
			operator,
			placeholder,
		)
	default:
		panic(fmt.Sprintf(
			"unsupported DateWhere extract type: %s",
			w.GetType(),
		))
	}
}

// compileExistsWhere compiles existence assertions.
func (g *PostgresGrammar) compileExistsWhere(
	w contract.ExistsWhere,
	tracker *bindingsTracker,
) string {
	query := w.GetQuery()
	if query == nil {
		return ""
	}

	subQuerySql := g.compileSelectWithTracker(query, tracker)
	op := "EXISTS"
	if w.IsNot() {
		op = "NOT EXISTS"
	}
	return fmt.Sprintf("%s (%s)", op, subQuerySql)
}

// compileSubQueryWhere compiles sub-query scalar checks.
func (g *PostgresGrammar) compileSubQueryWhere(
	w contract.SubQueryWhere,
	tracker *bindingsTracker,
) string {
	query := w.GetQuery()
	if query == nil {
		return ""
	}

	subQuerySql := g.compileSelectWithTracker(query, tracker)
	return fmt.Sprintf(
		"%s %s (%s)",
		sanitizeColumn(w.GetColumn()),
		string(w.GetOperator()),
		subQuerySql,
	)
}

// compileJsonWhere compiles JSON path-key extract value conditions.
func (g *PostgresGrammar) compileJsonWhere(
	w contract.JsonWhere,
	tracker *bindingsTracker,
) string {
	pKey := tracker.Bind(w.GetKey())
	pVal := tracker.Bind(w.GetValue())
	return fmt.Sprintf(
		"%s %s %s %s %s",
		sanitizeColumn(w.GetColumn()),
		string(contract.OpJsonGetTextField),
		pKey,
		string(w.GetOperator()),
		pVal,
	)
}
