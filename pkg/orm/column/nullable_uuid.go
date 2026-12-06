package column

import (
	"github.com/google/uuid"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// NullableUUIDColumn represents a strongly-typed column schema for nullable
// UUID fields.
type NullableUUIDColumn[Model any] struct {
	UUIDColumn[Model]
}

// IsNull returns a condition checking if this column is NULL.
func (c NullableUUIDColumn[Model]) IsNull() contract.Where {
	return where.NullWhere{
		Column:  c.Name,
		Not:     false,
		Boolean: contract.BoolAnd,
	}
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (c NullableUUIDColumn[Model]) IsNotNull() contract.Where {
	return where.NullWhere{
		Column:  c.Name,
		Not:     true,
		Boolean: contract.BoolAnd,
	}
}

// EqPtr returns an equality check condition against a pointer value, or IS NULL
// when val is nil.
func (c NullableUUIDColumn[Model]) EqPtr(val *uuid.UUID) contract.Where {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableUUIDColumn[Model]) NeqPtr(val *uuid.UUID) contract.Where {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (c NullableUUIDColumn[Model]) AscNullsFirst() contract.Order {
	return order.ColumnOrder{
		Column:    c.Name,
		Direction: contract.SortAsc,
		Nulls:     contract.NullsFirst,
	}
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (c NullableUUIDColumn[Model]) AscNullsLast() contract.Order {
	return order.ColumnOrder{
		Column:    c.Name,
		Direction: contract.SortAsc,
		Nulls:     contract.NullsLast,
	}
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (c NullableUUIDColumn[Model]) DescNullsFirst() contract.Order {
	return order.ColumnOrder{
		Column:    c.Name,
		Direction: contract.SortDesc,
		Nulls:     contract.NullsFirst,
	}
}

// DescNullsLast returns a descending sort order with NULL values last.
func (c NullableUUIDColumn[Model]) DescNullsLast() contract.Order {
	return order.ColumnOrder{
		Column:    c.Name,
		Direction: contract.SortDesc,
		Nulls:     contract.NullsLast,
	}
}
