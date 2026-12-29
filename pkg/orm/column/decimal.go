package column

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// DecimalColumn represents a strongly-typed column schema for exact
// decimal (pgtype.Numeric) values.
type DecimalColumn[Model any, Type pgtype.Numeric] struct {
	Column[Model, Type]
}

// Gt returns a greater-than comparison condition (e.g., column > value).
func (c DecimalColumn[Model, Type]) Gt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThan, val)
}

// Gte returns a greater-than-or-equal-to comparison condition
// (e.g., column >= value).
func (c DecimalColumn[Model, Type]) Gte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThanOrEqual, val)
}

// Lt returns a less-than comparison condition (e.g., column < value).
func (c DecimalColumn[Model, Type]) Lt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThan, val)
}

// Lte returns a less-than-or-equal-to comparison condition
// (e.g., column <= value).
func (c DecimalColumn[Model, Type]) Lte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThanOrEqual, val)
}
