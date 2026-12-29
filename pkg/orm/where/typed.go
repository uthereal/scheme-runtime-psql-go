package where

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// Typed wraps a contract.Where AST node and binds it to Model at compile time.
type Typed[Model any] struct {
	// Clause is the underlying SQL WHERE condition node.
	Clause contract.Where
}

// errCheckModelWhere verifies that Typed satisfies contract.ModelWhere.
var _ contract.ModelWhere[any] = Typed[any]{}

// Bind wraps w as a compile-time Model-bound predicate.
func Bind[Model any](w contract.Where) contract.ModelWhere[Model] {
	return Typed[Model]{Clause: w}
}

// WhereClause returns the underlying contract.Where AST node.
func (t Typed[Model]) WhereClause() contract.Where {
	return t.Clause
}

// BindModel satisfies contract.ModelWhere for Model.
func (t Typed[Model]) BindModel(_ Model) {}
