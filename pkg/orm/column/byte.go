package column

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// ByteColumn represents a strongly-typed column schema for PostgreSQL
// bytea binary fields.
type ByteColumn[Model any] struct {
	Column[Model, []byte]
}

// NullableByteColumn represents a strongly-typed column schema for nullable
// PostgreSQL bytea binary fields.
type NullableByteColumn[Model any] struct {
	ByteColumn[Model]
}

var _ contract.Column[any] = (*ByteColumn[any])(nil)
var _ contract.Column[any] = (*NullableByteColumn[any])(nil)

// IsNull returns a condition checking if this column is NULL.
func (c NullableByteColumn[Model]) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (c NullableByteColumn[Model]) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS
// NULL when val is nil.
func (c NullableByteColumn[Model]) EqPtr(
	val *[]byte,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableByteColumn[Model]) NeqPtr(
	val *[]byte,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (c NullableByteColumn[Model]) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (c NullableByteColumn[Model]) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (c NullableByteColumn[Model]) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (c NullableByteColumn[Model]) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
