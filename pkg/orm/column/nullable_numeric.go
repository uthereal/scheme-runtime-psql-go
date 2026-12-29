package column

import (
	"cmp"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// NullableNumericColumn represents a strongly-typed column schema
// for nullable numeric fields.
type NullableNumericColumn[Model any, Type cmp.Ordered] struct {
	NumericColumn[Model, Type]
}

// IsNull returns a condition checking if this column is NULL.
func (
	c NullableNumericColumn[Model, Type],
) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (
	c NullableNumericColumn[Model, Type],
) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS
// NULL when val is nil.
func (c NullableNumericColumn[Model, Type]) EqPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableNumericColumn[Model, Type]) NeqPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (
	c NullableNumericColumn[Model, Type],
) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (
	c NullableNumericColumn[Model, Type],
) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (
	c NullableNumericColumn[Model, Type],
) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (
	c NullableNumericColumn[Model, Type],
) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
