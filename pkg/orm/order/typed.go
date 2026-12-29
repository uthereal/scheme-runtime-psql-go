package order

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// Typed wraps a contract.Order AST node and binds it to Model at compile time.
type Typed[Model any] struct {
	// Clause is the underlying SQL ORDER BY clause node.
	Clause contract.Order
}

// errCheckModelOrder verifies that Typed satisfies contract.ModelOrder.
var _ contract.ModelOrder[any] = Typed[any]{}

// Bind wraps o as a compile-time Model-bound ordering clause.
func Bind[Model any](o contract.Order) contract.ModelOrder[Model] {
	return Typed[Model]{Clause: o}
}

// OrderClause returns the underlying contract.Order AST node.
func (t Typed[Model]) OrderClause() contract.Order {
	return t.Clause
}

// BindModel satisfies contract.ModelOrder for Model.
func (t Typed[Model]) BindModel(_ Model) {}
