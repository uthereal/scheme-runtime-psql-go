// Package column defines the generic, strongly-typed column schemas
// used to build type-safe SQL query predicates and ordering clauses.
package column

import (
	"net"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// Column represents a base database column schema mapped to a specific
// Model and field type.
type Column[Model any, Type any] struct {
	Schema string
	Table  string
	Name   string
}

var _ contract.TypedColumn[any, int] = Column[any, int]{}
var _ contract.TypedQualifiedColumn[int] = Column[any, int]{}

// ColumnName returns the physical name of the column in the database table.
func (c Column[Model, Type]) ColumnName() string {
	return c.Name
}

// QualifiedColumnName returns the schema- and table-qualified column name,
// omitting empty qualifiers.
func (c Column[Model, Type]) QualifiedColumnName() string {
	if c.Table == "" {
		return c.Name
	}

	if c.Schema == "" {
		return c.Table + "." + c.Name
	}

	return c.Schema + "." + c.Table + "." + c.Name
}

// PostgresCast returns the PostgreSQL array cast suffix for Type.
func (c Column[Model, Type]) PostgresCast() string {
	var zero Type
	switch any(zero).(type) {
	case string, *string:
		return "::text[]"
	case int, int32, *int, *int32:
		return "::integer[]"
	case int64, *int64:
		return "::bigint[]"
	case int16, *int16, int8, *int8:
		return "::smallint[]"
	case uint, *uint, uint64, *uint64:
		return "::bigint[]"
	case uint32, *uint32:
		return "::integer[]"
	case uint16, *uint16, uint8, *uint8:
		return "::smallint[]"
	case bool, *bool:
		return "::boolean[]"
	case float32, *float32:
		return "::real[]"
	case float64, *float64:
		return "::double precision[]"
	case time.Time, *time.Time:
		return "::timestamp with time zone[]"
	case pgtype.Interval, *pgtype.Interval, time.Duration, *time.Duration:
		return "::interval[]"
	case pgtype.Numeric, *pgtype.Numeric:
		return "::numeric[]"
	case pgtype.Point, *pgtype.Point:
		return "::point[]"
	case pgtype.Bits, *pgtype.Bits:
		return "::varbit[]"
	case []byte, *[]byte:
		return "::bytea[]"
	case netip.Addr, *netip.Addr:
		return "::inet[]"
	case netip.Prefix, *netip.Prefix:
		return "::cidr[]"
	case net.HardwareAddr, *net.HardwareAddr:
		return "::macaddr[]"
	case uuid.UUID, *uuid.UUID:
		return "::uuid[]"
	default:
		return "::text[]"
	}
}

// ToTypedSlice converts a generic []any slice to a strongly-typed
// []Type or []*Type slice.
func (c Column[Model, Type]) ToTypedSlice(slice []any) any {
	var isPointer bool
	for _, v := range slice {
		if v == nil {
			continue
		}
		_, isPointer = v.(*Type)
		break
	}

	if isPointer {
		res := make([]*Type, len(slice))
		for i, v := range slice {
			if v == nil {
				continue
			}
			switch val := v.(type) {
			case *Type:
				res[i] = val
			case Type:
				copied := val
				res[i] = &copied
			}
		}
		return res
	}

	res := make([]Type, len(slice))
	for i, v := range slice {
		if v == nil {
			continue
		}
		switch val := v.(type) {
		case Type:
			res[i] = val
		case *Type:
			if val == nil {
				continue
			}
			res[i] = *val
		}
	}
	return res
}

// IsArray returns false by default for standard scalar columns.
func (c Column[Model, Type]) IsArray() bool {
	return false
}

// BindType returns a zero value of Type to satisfy type-binding
// contract interfaces.
func (c Column[Model, Type]) BindType() Type {
	var zero Type
	return zero
}

// Asc returns an ascending order clause for this column.
func (c Column[Model, Type]) Asc() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, "")
}

// Desc returns a descending order clause for this column.
func (c Column[Model, Type]) Desc() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, "")
}

// Order returns an ORDER BY clause for this column in direction dir.
func (c Column[Model, Type]) Order(
	dir contract.SortDirection,
) contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, dir, "")
}

// EqColumn returns a column-to-column equality condition (e.g., a = b).
func (c Column[Model, Type]) EqColumn(
	other contract.TypedQualifiedColumn[Type],
) contract.ModelWhere[Model] {
	return columnWhere[Model](
		c.QualifiedColumnName(), contract.OpEqual, other.QualifiedColumnName(),
	)
}

// NeqColumn returns a column-to-column inequality condition (e.g., a != b).
func (c Column[Model, Type]) NeqColumn(
	other contract.TypedQualifiedColumn[Type],
) contract.ModelWhere[Model] {
	return columnWhere[Model](
		c.QualifiedColumnName(), contract.OpNotEqual,
		other.QualifiedColumnName(),
	)
}

// GtColumn returns a column-to-column greater-than condition (e.g., a > b).
func (c Column[Model, Type]) GtColumn(
	other contract.TypedQualifiedColumn[Type],
) contract.ModelWhere[Model] {
	return columnWhere[Model](
		c.QualifiedColumnName(), contract.OpGreaterThan,
		other.QualifiedColumnName(),
	)
}

// GteColumn returns a column-to-column greater-than-or-equal condition
// (e.g., a >= b).
func (c Column[Model, Type]) GteColumn(
	other contract.TypedQualifiedColumn[Type],
) contract.ModelWhere[Model] {
	return columnWhere[Model](
		c.QualifiedColumnName(), contract.OpGreaterThanOrEqual,
		other.QualifiedColumnName(),
	)
}

// LtColumn returns a column-to-column less-than condition (e.g., a < b).
func (c Column[Model, Type]) LtColumn(
	other contract.TypedQualifiedColumn[Type],
) contract.ModelWhere[Model] {
	return columnWhere[Model](
		c.QualifiedColumnName(), contract.OpLessThan,
		other.QualifiedColumnName(),
	)
}

// LteColumn returns a column-to-column less-than-or-equal condition
// (e.g., a <= b).
func (c Column[Model, Type]) LteColumn(
	other contract.TypedQualifiedColumn[Type],
) contract.ModelWhere[Model] {
	return columnWhere[Model](
		c.QualifiedColumnName(), contract.OpLessThanOrEqual,
		other.QualifiedColumnName(),
	)
}

// Eq returns a standard equality check condition (e.g., column = value).
func (c Column[Model, Type]) Eq(val Type) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpEqual, val)
}

// Neq returns a standard inequality check condition (e.g., column != value).
func (c Column[Model, Type]) Neq(val Type) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpNotEqual, val)
}

// In returns a set-membership evaluation condition
// (e.g., column IN (values)).
func (c Column[Model, Type]) In(vals ...Type) contract.ModelWhere[Model] {
	return where.Bind[Model](where.InWhere{
		Column:  c.Name,
		Values:  toAnySlice(vals),
		Not:     false,
		Boolean: contract.BoolAnd,
	})
}

// NotIn returns a negative set-membership evaluation condition
// (e.g., column NOT IN (values)).
func (c Column[Model, Type]) NotIn(vals ...Type) contract.ModelWhere[Model] {
	return where.Bind[Model](where.InWhere{
		Column:  c.Name,
		Values:  toAnySlice(vals),
		Not:     true,
		Boolean: contract.BoolAnd,
	})
}

// InQuery returns a set-membership evaluation condition against a sub-query.
func (c Column[Model, Type]) InQuery(
	subQuery contract.ScalarQuery[Type],
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.SubQueryWhere{
		Column:   c.Name,
		Operator: contract.OpIn,
		Query:    subQuery,
		Boolean:  contract.BoolAnd,
	})
}

// NotInQuery returns a negative set-membership evaluation condition
// against a sub-query.
func (c Column[Model, Type]) NotInQuery(
	subQuery contract.ScalarQuery[Type],
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.SubQueryWhere{
		Column:   c.Name,
		Operator: contract.OpNotIn,
		Query:    subQuery,
		Boolean:  contract.BoolAnd,
	})
}

// Between returns a range comparison condition
// (e.g., column BETWEEN minVal AND maxVal).
func (c Column[Model, Type]) Between(
	minVal Type, maxVal Type,
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.BetweenWhere{
		Column:  c.Name,
		Min:     minVal,
		Max:     maxVal,
		Not:     false,
		Boolean: contract.BoolAnd,
	})
}

// NotBetween returns a negative range comparison condition
// (e.g., column NOT BETWEEN minVal AND maxVal).
func (c Column[Model, Type]) NotBetween(
	minVal Type, maxVal Type,
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.BetweenWhere{
		Column:  c.Name,
		Min:     minVal,
		Max:     maxVal,
		Not:     true,
		Boolean: contract.BoolAnd,
	})
}

// toAnySlice converts a typed slice into []any.
func toAnySlice[T any](vals []T) []any {
	out := make([]any, len(vals))
	for i := range vals {
		out[i] = vals[i]
	}
	return out
}

// basicWhere constructs an AND-linked BasicWhere condition.
func basicWhere[Model any](
	col string,
	op contract.ComparisonOperator,
	val any,
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.BasicWhere{
		Column:   col,
		Operator: op,
		Value:    val,
		Boolean:  contract.BoolAnd,
	})
}

// columnWhere constructs an AND-linked ColumnWhere condition.
func columnWhere[Model any](
	first string, op contract.ComparisonOperator, second string,
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.ColumnWhere{
		First:    first,
		Operator: op,
		Second:   second,
		Boolean:  contract.BoolAnd,
	})
}

// nullWhere constructs an AND-linked NullWhere condition.
func nullWhere[Model any](
	col string, not bool,
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.NullWhere{
		Column:  col,
		Not:     not,
		Boolean: contract.BoolAnd,
	})
}

// columnOrder constructs a ColumnOrder clause.
func columnOrder[Model any](
	col string,
	dir contract.SortDirection,
	nulls contract.NullsOrder,
) contract.ModelOrder[Model] {
	return order.Bind[Model](order.ColumnOrder{
		Column:    col,
		Direction: dir,
		Nulls:     nulls,
	})
}
