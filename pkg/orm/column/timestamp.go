package column

import (
	"time"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// TimestampColumn represents a strongly-typed column schema for timestamp
// (time.Time) values.
type TimestampColumn[Model any, Type time.Time] struct {
	Column[Model, Type]
}

// Gt returns a greater-than comparison condition (e.g., column > value).
func (c TimestampColumn[Model, Type]) Gt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThan, val)
}

// Gte returns a greater-than-or-equal-to comparison condition
// (e.g., column >= value).
func (c TimestampColumn[Model, Type]) Gte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThanOrEqual, val)
}

// Lt returns a less-than comparison condition (e.g., column < value).
func (c TimestampColumn[Model, Type]) Lt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThan, val)
}

// Lte returns a less-than-or-equal-to comparison condition
// (e.g., column <= value).
func (c TimestampColumn[Model, Type]) Lte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThanOrEqual, val)
}
