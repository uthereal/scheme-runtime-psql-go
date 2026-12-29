package column

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// IntervalColumn represents a strongly-typed column schema for
// PostgreSQL interval (pgtype.Interval) values.
type IntervalColumn[Model any, Type pgtype.Interval] struct {
	Column[Model, Type]
}

// NullableIntervalColumn represents a strongly-typed column schema for
// nullable PostgreSQL interval (pgtype.Interval) fields.
type NullableIntervalColumn[Model any, Type pgtype.Interval] struct {
	IntervalColumn[Model, Type]
}

// Gt returns a greater-than comparison condition (e.g., column > value).
func (c IntervalColumn[Model, Type]) Gt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThan, val)
}

// Gte returns a greater-than-or-equal-to comparison condition
// (e.g., column >= value).
func (c IntervalColumn[Model, Type]) Gte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThanOrEqual, val)
}

// Lt returns a less-than comparison condition (e.g., column < value).
func (c IntervalColumn[Model, Type]) Lt(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThan, val)
}

// Lte returns a less-than-or-equal-to comparison condition
// (e.g., column <= value).
func (c IntervalColumn[Model, Type]) Lte(
	val Type,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThanOrEqual, val)
}

// IsNull returns a condition checking if this column is NULL.
func (
	c NullableIntervalColumn[Model, Type],
) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (
	c NullableIntervalColumn[Model, Type],
) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS
// NULL when val is nil.
func (c NullableIntervalColumn[Model, Type]) EqPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableIntervalColumn[Model, Type]) NeqPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// GtPtr returns a greater-than comparison condition against a pointer value,
// or a NULL comparison when val is nil.
func (c NullableIntervalColumn[Model, Type]) GtPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return basicWhere[Model](c.Name, contract.OpGreaterThan, nil)
	}

	return c.Gt(*val)
}

// GtePtr returns a greater-than-or-equal-to comparison condition against a
// pointer value, or a NULL comparison when val is nil.
func (c NullableIntervalColumn[Model, Type]) GtePtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return basicWhere[Model](c.Name, contract.OpGreaterThanOrEqual, nil)
	}

	return c.Gte(*val)
}

// LtPtr returns a less-than comparison condition against a pointer value,
// or a NULL comparison when val is nil.
func (c NullableIntervalColumn[Model, Type]) LtPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return basicWhere[Model](c.Name, contract.OpLessThan, nil)
	}

	return c.Lt(*val)
}

// LtePtr returns a less-than-or-equal-to comparison condition against a
// pointer value, or a NULL comparison when val is nil.
func (c NullableIntervalColumn[Model, Type]) LtePtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return basicWhere[Model](c.Name, contract.OpLessThanOrEqual, nil)
	}

	return c.Lte(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (
	c NullableIntervalColumn[Model, Type],
) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (
	c NullableIntervalColumn[Model, Type],
) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (
	c NullableIntervalColumn[Model, Type],
) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (
	c NullableIntervalColumn[Model, Type],
) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
