package orm

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// whereGroupState is a minimal QueryStateProvider holding grouped WHERE
// predicates for parenthesized AND, OR, and NOT expressions.
type whereGroupState struct {
	wheres []contract.Where
}

// And combines Model-bound predicates into a parenthesized AND group.
func And[Model any](
	conds ...contract.ModelWhere[Model],
) contract.ModelWhere[Model] {
	return groupModelWheres(contract.BoolAnd, conds)
}

// Or combines Model-bound predicates into a parenthesized OR group.
func Or[Model any](
	conds ...contract.ModelWhere[Model],
) contract.ModelWhere[Model] {
	return groupModelWheres(contract.BoolOr, conds)
}

// Not negates a Model-bound predicate inside NOT (...).
func Not[Model any](
	cond contract.ModelWhere[Model],
) contract.ModelWhere[Model] {
	if cond == nil || cond.WhereClause() == nil {
		return where.Bind[Model](nil)
	}

	clause := cond.WhereClause().WithBoolean(contract.BoolAnd)

	return where.Bind[Model](where.NestedWhere{
		Query:   whereGroupState{wheres: []contract.Where{clause}},
		Not:     true,
		Boolean: contract.BoolAnd,
	})
}

// groupModelWheres collects non-nil predicates and joins them with op.
func groupModelWheres[Model any](
	op contract.BooleanOperator,
	conds []contract.ModelWhere[Model],
) contract.ModelWhere[Model] {
	parts := make([]contract.Where, 0, len(conds))
	for _, cond := range conds {
		if cond == nil || cond.WhereClause() == nil {
			continue
		}

		parts = append(parts, cond.WhereClause())
	}

	if len(parts) == 0 {
		return where.Bind[Model](nil)
	}

	if len(parts) == 1 {
		return where.Bind[Model](parts[0].WithBoolean(contract.BoolAnd))
	}

	parts[0] = parts[0].WithBoolean(contract.BoolAnd)
	for i := 1; i < len(parts); i++ {
		parts[i] = parts[i].WithBoolean(op)
	}

	return where.Bind[Model](where.NestedWhere{
		Query:   whereGroupState{wheres: parts},
		Not:     false,
		Boolean: contract.BoolAnd,
	})
}

// GetSchemaName returns an empty schema for grouped where state.
func (w whereGroupState) GetSchemaName() string {
	return ""
}

// GetTableName returns an empty table for grouped where state.
func (w whereGroupState) GetTableName() string {
	return ""
}

// GetDefaultColumns returns nil for grouped where state.
func (w whereGroupState) GetDefaultColumns() []string {
	return nil
}

// GetSelectedColumns returns nil for grouped where state.
func (w whereGroupState) GetSelectedColumns() []string {
	return nil
}

// IsDistinct returns false for grouped where state.
func (w whereGroupState) IsDistinct() bool {
	return false
}

// GetAggregate returns nil for grouped where state.
func (w whereGroupState) GetAggregate() *contract.AggregateState {
	return nil
}

// GetWheres returns the grouped where clauses.
func (w whereGroupState) GetWheres() []contract.Where {
	return w.wheres
}

// GetOrders returns nil for grouped where state.
func (w whereGroupState) GetOrders() []contract.Order {
	return nil
}

// GetGroups returns nil for grouped where state.
func (w whereGroupState) GetGroups() []string {
	return nil
}

// GetHavings returns nil for grouped where state.
func (w whereGroupState) GetHavings() []contract.Where {
	return nil
}

// GetLimit returns unset limit for grouped where state.
func (w whereGroupState) GetLimit() (uint64, bool) {
	return 0, false
}

// GetOffset returns unset offset for grouped where state.
func (w whereGroupState) GetOffset() (uint64, bool) {
	return 0, false
}

// GetColumnCastAndTypedSlice returns empty cast metadata for grouped where.
func (w whereGroupState) GetColumnCastAndTypedSlice(
	_ string, slice []any,
) (cast string, typedSlice any, isArray bool) {
	return "", slice, false
}

// GetOnConflict returns nil for grouped where state.
func (w whereGroupState) GetOnConflict() *contract.OnConflictClause {
	return nil
}
