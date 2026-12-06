package where

import (
	"slices"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// InWhere represents a set-membership evaluation
// condition (e.g., column IN (values)).
type InWhere struct {
	Column  string
	Values  []any
	Not     bool
	Boolean contract.BooleanOperator
}

// GetColumn returns the name of the column being evaluated.
func (w InWhere) GetColumn() string {
	return w.Column
}

// GetValues returns a copy of the literal values being checked
// for set membership.
func (w InWhere) GetValues() []any {
	return slices.Clone(w.Values)
}

// IsNot returns true if the check is "NOT IN".
func (w InWhere) IsNot() bool {
	return w.Not
}

// GetBoolean returns the conjunction operator linking this condition.
func (w InWhere) GetBoolean() contract.BooleanOperator {
	return w.Boolean
}

// WithBoolean returns a copy of the condition with the new conjunction
// operator.
func (w InWhere) WithBoolean(op contract.BooleanOperator) contract.Where {
	w.Values = slices.Clone(w.Values)
	w.Boolean = op
	return w
}
