package orm

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// ScalarQuery wraps a cloned single-column QueryStateProvider and binds its
// projected column value type T at compile time for IN and NOT IN subqueries.
type ScalarQuery[Model any, T any] struct {
	contract.QueryStateProvider
}

var _ contract.ScalarQuery[int] = (*ScalarQuery[any, int])(nil)

// BindValue satisfies contract.ScalarQuery for T.
func (sq *ScalarQuery[Model, T]) BindValue(_ T) {}

// SelectColumn clones qb, projects only col, and returns a type-safe
// ScalarQuery suitable for Column.InQuery and Column.NotInQuery.
func (qb *QueryBuilder[Model, Mutator]) SelectColumn[T any](
	col contract.TypedColumn[*Model, T],
) *ScalarQuery[*Model, T] {
	cloned := qb.Clone()
	cloned.Select(col)

	return &ScalarQuery[*Model, T]{
		QueryStateProvider: cloned,
	}
}
