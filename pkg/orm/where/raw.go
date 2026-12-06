package where

import (
	"slices"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// RawWhere represents a raw SQL condition statement with its associated
// binding arguments.
type RawWhere struct {
	Sql      string
	Bindings []any
	Boolean  contract.BooleanOperator
}

// GetSql returns the raw SQL fragment of the condition.
func (w RawWhere) GetSql() string {
	return w.Sql
}

// GetBindings returns a copy of the bound parameters for the raw SQL query
// string placeholders.
func (w RawWhere) GetBindings() []any {
	return slices.Clone(w.Bindings)
}

// GetBoolean returns the conjunction operator linking this condition.
func (w RawWhere) GetBoolean() contract.BooleanOperator {
	return w.Boolean
}

// WithBoolean returns a copy of the condition with the new conjunction
// operator.
func (w RawWhere) WithBoolean(op contract.BooleanOperator) contract.Where {
	w.Bindings = slices.Clone(w.Bindings)
	w.Boolean = op
	return w
}
