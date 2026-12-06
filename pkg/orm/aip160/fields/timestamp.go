package fields

import (
	"time"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// timestampField represents a filter field for timestamp columns.
type timestampField[T time.Time, R any] struct {
	subject contract.Aip160TimestampSubject[T, R]
}

// NewTimestampField creates a new filter field for timestamp columns.
func NewTimestampField[T time.Time, R any](
	subject contract.Aip160TimestampSubject[T, R],
) contract.Aip160Field[R] {
	return &timestampField[T, R]{subject: subject}
}

// Type returns the field type.
func (f *timestampField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeTimestamp
}

// ValidateArg validates that the provided argument can be coerced to a
// timestamp.
func (f *timestampField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToTimestampConstant(arg)
	return err
}

// BuildCondition builds an AIP-160 filter condition for a timestamp field.
func (f *timestampField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	val, err := ormaip160.CoerceArgToTimestampConstant(arg)
	if err != nil {
		return zero, err
	}
	return buildOrderedCondition(f.subject, op, T(val), "timestamp")
}
