package column

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// NullableArrayColumn represents a strongly-typed column schema for
// nullable array fields.
type NullableArrayColumn[Model any, Elem any] struct {
	ArrayColumn[Model, Elem]
}

// ToTypedSlice converts a generic []any slice of nullable array values to a
// []*string slice, preserving nil elements as SQL NULL.
func (c NullableArrayColumn[Model, Elem]) ToTypedSlice(slice []any) any {
	res := make([]*string, len(slice))
	for i, v := range slice {
		if isNilArrayValue[Elem](v) {
			continue
		}
		formatted := formatArrayLiteral(extractArrayValue[Elem](v))
		res[i] = &formatted
	}
	return res
}

// IsNull returns a condition checking if this column is NULL.
func (
	c NullableArrayColumn[Model, Elem],
) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (
	c NullableArrayColumn[Model, Elem],
) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS
// NULL when val is nil.
func (c NullableArrayColumn[Model, Elem]) EqPtr(
	val *[]Elem,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableArrayColumn[Model, Elem]) NeqPtr(
	val *[]Elem,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (
	c NullableArrayColumn[Model, Elem],
) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (
	c NullableArrayColumn[Model, Elem],
) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (
	c NullableArrayColumn[Model, Elem],
) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (
	c NullableArrayColumn[Model, Elem],
) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
