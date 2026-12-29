package fields

import (
	"time"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// timestampField represents a filter field for timestamp columns.
type timestampField[Model any, T time.Time] struct {
	subject contract.Aip160TimestampSubject[Model, T]
}

// NewTimestampField creates a new filter field for timestamp columns.
func NewTimestampField[Model any, T time.Time](
	subject contract.Aip160TimestampSubject[Model, T],
) contract.Aip160Field[Model] {
	return &timestampField[Model, T]{subject: subject}
}

// Type returns the field type.
func (f *timestampField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeTimestamp
}

// ValidateArg validates that the provided argument can be coerced to a
// timestamp.
func (f *timestampField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToTimestampConstant(arg)
	return err
}

// BuildCondition builds an AIP-160 filter condition for a timestamp field.
func (f *timestampField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := ormaip160.CoerceArgToTimestampConstant(arg)
	if err != nil {
		return nil, err
	}

	return buildOrderedCondition(f.subject, op, T(val), "timestamp")
}
