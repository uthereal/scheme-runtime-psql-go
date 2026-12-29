package column

import (
	"cmp"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// NumericColumn represents a strongly-typed column schema for numeric values
// (integers and floats).
type NumericColumn[Model any, Type cmp.Ordered] struct {
	Column[Model, Type]
}

// Gt returns a greater-than comparison condition (e.g., column > value).
func (c NumericColumn[Model, Type]) Gt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThan, val)
}

// Gte returns a greater-than-or-equal-to comparison condition
// (e.g., column >= value).
func (c NumericColumn[Model, Type]) Gte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThanOrEqual, val)
}

// Lt returns a less-than comparison condition (e.g., column < value).
func (c NumericColumn[Model, Type]) Lt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThan, val)
}

// Lte returns a less-than-or-equal-to comparison condition
// (e.g., column <= value).
func (c NumericColumn[Model, Type]) Lte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThanOrEqual, val)
}
