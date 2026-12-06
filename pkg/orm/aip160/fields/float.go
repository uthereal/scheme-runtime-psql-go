package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// floatField is a filter field for float-like columns.
type floatField[T contract.Float, R any] struct {
	subject contract.Aip160NumericSubject[T, R]
}

// NewFloatField creates a new filter field for float-like columns.
func NewFloatField[T contract.Float, R any](
	subject contract.Aip160NumericSubject[T, R],
) contract.Aip160Field[R] {
	return &floatField[T, R]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *floatField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeFloat
}

// ValidateArg validates whether the provided argument is a valid float in T.
func (f *floatField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseTypedFloat[T](arg)
	return err
}

// BuildCondition builds the query condition for the float field.
func (f *floatField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	val, err := parseTypedFloat[T](arg)
	if err != nil {
		return zero, err
	}
	return buildOrderedCondition(f.subject, op, val, "float")
}
