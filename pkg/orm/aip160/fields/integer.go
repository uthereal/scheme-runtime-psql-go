package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// integerField represents a filter field for integer columns.
type integerField[T contract.Integer, R any] struct {
	subject contract.Aip160NumericSubject[T, R]
}

// NewIntegerField creates a new filter field for integer-like columns.
func NewIntegerField[T contract.Integer, R any](
	subject contract.Aip160NumericSubject[T, R],
) contract.Aip160Field[R] {
	return &integerField[T, R]{subject: subject}
}

// Type returns the field type.
func (f *integerField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeInt
}

// ValidateArg validates that the provided argument can be coerced to T.
func (f *integerField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseTypedInt[T](arg)
	return err
}

// BuildCondition builds an AIP-160 filter condition for an integer field.
func (f *integerField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	val, err := parseTypedInt[T](arg)
	if err != nil {
		return zero, err
	}
	return buildOrderedCondition(f.subject, op, val, "integer")
}
