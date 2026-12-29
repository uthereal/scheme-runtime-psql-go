package column

import (
	"github.com/google/uuid"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// NullableUUIDColumn represents a strongly-typed column schema for nullable
// UUID fields.
type NullableUUIDColumn[Model any] struct {
	UUIDColumn[Model]
}

// IsNull returns a condition checking if this column is NULL.
func (c NullableUUIDColumn[Model]) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (c NullableUUIDColumn[Model]) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS NULL
// when val is nil.
func (c NullableUUIDColumn[Model]) EqPtr(
	val *uuid.UUID,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableUUIDColumn[Model]) NeqPtr(
	val *uuid.UUID,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (c NullableUUIDColumn[Model]) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (c NullableUUIDColumn[Model]) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (c NullableUUIDColumn[Model]) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (c NullableUUIDColumn[Model]) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
