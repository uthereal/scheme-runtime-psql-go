package contract

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"go.chromium.org/luci/common/data/aip160"
)

// Aip160Field defines the interface required to build filter conditions.
type Aip160Field[Model any] interface {
	// Type returns the AIP-160 field type.
	Type() (fieldType Aip160FieldType)

	// ValidateArg validates the given filter argument.
	ValidateArg(arg *aip160.Arg) (err error)

	// BuildCondition builds the query condition for the operator and argument.
	BuildCondition(
		op Aip160Operator, arg *aip160.Arg,
	) (cond ModelWhere[Model], err error)
}

// Aip160StringSubject defines the database column methods required for strings.
type Aip160StringSubject[Model any, T ~string] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])

	// ContainsFold checks case-insensitively if the column contains the
	// given substring.
	ContainsFold(val string) (cond ModelWhere[Model])
}

// Aip160NumericSubject defines the database column methods required for
// numeric types.
type Aip160NumericSubject[Model any, T Number] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])

	// Gt checks if the column is greater than the given value.
	Gt(val T) (cond ModelWhere[Model])

	// Gte checks if the column is greater than or equal to the given value.
	Gte(val T) (cond ModelWhere[Model])

	// Lt checks if the column is less than the given value.
	Lt(val T) (cond ModelWhere[Model])

	// Lte checks if the column is less than or equal to the given value.
	Lte(val T) (cond ModelWhere[Model])
}

// Aip160DecimalSubject defines the database column methods required for exact
// decimal types (pgtype.Numeric).
type Aip160DecimalSubject[Model any, T pgtype.Numeric] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])

	// Gt checks if the column is greater than the given value.
	Gt(val T) (cond ModelWhere[Model])

	// Gte checks if the column is greater than or equal to the given value.
	Gte(val T) (cond ModelWhere[Model])

	// Lt checks if the column is less than the given value.
	Lt(val T) (cond ModelWhere[Model])

	// Lte checks if the column is less than or equal to the given value.
	Lte(val T) (cond ModelWhere[Model])
}

// Aip160BoolSubject defines the database column methods required for
// booleans.
type Aip160BoolSubject[Model any] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val bool) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val bool) (cond ModelWhere[Model])
}

// Aip160TimestampSubject defines the database column methods required for
// timestamps.
type Aip160TimestampSubject[Model any, T time.Time] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])

	// Gt checks if the column is greater than the given value.
	Gt(val T) (cond ModelWhere[Model])

	// Gte checks if the column is greater than or equal to the given value.
	Gte(val T) (cond ModelWhere[Model])

	// Lt checks if the column is less than the given value.
	Lt(val T) (cond ModelWhere[Model])

	// Lte checks if the column is less than or equal to the given value.
	Lte(val T) (cond ModelWhere[Model])
}

// Aip160DurationSubject defines the database column methods required for
// durations.
type Aip160DurationSubject[Model any, T time.Duration] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])

	// Gt checks if the column is greater than the given value.
	Gt(val T) (cond ModelWhere[Model])

	// Gte checks if the column is greater than or equal to the given value.
	Gte(val T) (cond ModelWhere[Model])

	// Lt checks if the column is less than the given value.
	Lt(val T) (cond ModelWhere[Model])

	// Lte checks if the column is less than or equal to the given value.
	Lte(val T) (cond ModelWhere[Model])
}

// EnumType represents any string or integer based type used for enum fields.
type EnumType interface {
	~string | Integer
}

// Aip160EnumSubject defines the database column methods required for enums.
type Aip160EnumSubject[Model any, T any] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])
}

// Aip160UUIDSubject defines the database column methods required for UUID
// fields.
type Aip160UUIDSubject[Model any, T uuid.UUID] interface {
	// Eq checks if the column is equal to the given value.
	Eq(val T) (cond ModelWhere[Model])

	// Neq checks if the column is not equal to the given value.
	Neq(val T) (cond ModelWhere[Model])
}

// Aip160FieldType represents the type of filter data.
type Aip160FieldType string

// Aip160Operator represents a comparison operator in a filter expression.
type Aip160Operator string

// TypeBool represents a boolean field type.
const TypeBool Aip160FieldType = "bool"

// TypeDecimal represents a decimal field type.
const TypeDecimal Aip160FieldType = "decimal"

// TypeDuration represents a duration field type.
const TypeDuration Aip160FieldType = "duration"

// TypeEnum represents an enum field type.
const TypeEnum Aip160FieldType = "enum"

// TypeFloat represents a float field type.
const TypeFloat Aip160FieldType = "float"

// TypeInt represents an integer field type.
const TypeInt Aip160FieldType = "int"

// TypeString represents a string field type.
const TypeString Aip160FieldType = "string"

// TypeTimestamp represents a timestamp field type.
const TypeTimestamp Aip160FieldType = "timestamp"

// TypeUUID represents a UUID field type.
const TypeUUID Aip160FieldType = "uuid"

// OpEq represents the equal comparison operator.
const OpEq Aip160Operator = "="

// OpNotEq represents the not-equal comparison operator.
const OpNotEq Aip160Operator = "!="

// OpGt represents the greater-than comparison operator.
const OpGt Aip160Operator = ">"

// OpGtEq represents the greater-than-or-equal comparison operator.
const OpGtEq Aip160Operator = ">="

// OpLt represents the less-than comparison operator.
const OpLt Aip160Operator = "<"

// OpLtEq represents the less-than-or-equal comparison operator.
const OpLtEq Aip160Operator = "<="

// OpHas represents the has/colon operator.
const OpHas Aip160Operator = ":"
