package fields

import (
	"time"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// durationField is a filter field for duration columns.
type durationField[Model any, T time.Duration] struct {
	subject contract.Aip160DurationSubject[Model, T]
}

// NewDurationField creates a new filter field for duration columns.
func NewDurationField[Model any, T time.Duration](
	subject contract.Aip160DurationSubject[Model, T],
) contract.Aip160Field[Model] {
	return &durationField[Model, T]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *durationField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeDuration
}

// ValidateArg validates whether the provided argument is a valid duration.
func (f *durationField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToDurationConstant(arg)
	return err
}

// BuildCondition builds the query condition for the duration field.
func (f *durationField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := ormaip160.CoerceArgToDurationConstant(arg)
	if err != nil {
		return nil, err
	}

	return buildOrderedCondition(f.subject, op, T(val), "duration")
}
