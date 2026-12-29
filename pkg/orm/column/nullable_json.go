package column

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// NullableJSONColumn represents a strongly-typed column schema for
// nullable JSON or JSONB fields.
type NullableJSONColumn[Model any, Type any] struct {
	JSONColumn[Model, Type]
}

// ToTypedSlice converts a generic []any slice to a JSON []*string slice,
// preserving nil elements as SQL NULL.
func (c NullableJSONColumn[Model, Type]) ToTypedSlice(slice []any) any {
	res := make([]*string, len(slice))
	for i, v := range slice {
		if isNilJSONValue(v) {
			continue
		}
		encoded := encodeJSONValue(v)
		res[i] = &encoded
	}
	return res
}

// IsNull returns a condition checking if this column is NULL.
func (
	c NullableJSONColumn[Model, Type],
) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (
	c NullableJSONColumn[Model, Type],
) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS
// NULL when val is nil.
func (c NullableJSONColumn[Model, Type]) EqPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableJSONColumn[Model, Type]) NeqPtr(
	val *Type,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (
	c NullableJSONColumn[Model, Type],
) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (
	c NullableJSONColumn[Model, Type],
) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (
	c NullableJSONColumn[Model, Type],
) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (
	c NullableJSONColumn[Model, Type],
) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
