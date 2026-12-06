package fields

import (
	"time"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// durationField is a filter field for duration columns.
type durationField[T time.Duration, R any] struct {
	subject contract.Aip160DurationSubject[T, R]
}

// NewDurationField creates a new filter field for duration columns.
func NewDurationField[T time.Duration, R any](
	subject contract.Aip160DurationSubject[T, R],
) contract.Aip160Field[R] {
	return &durationField[T, R]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *durationField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeDuration
}

// ValidateArg validates whether the provided argument is a valid duration.
func (f *durationField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToDurationConstant(arg)
	return err
}

// BuildCondition builds the query condition for the duration field.
func (f *durationField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	val, err := ormaip160.CoerceArgToDurationConstant(arg)
	if err != nil {
		return zero, err
	}
	return buildOrderedCondition(f.subject, op, T(val), "duration")
}
