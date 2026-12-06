package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// integerEnumField is a filter field for integer-based enums.
type integerEnumField[T contract.Integer, R any] struct {
	subject contract.Aip160EnumSubject[T, R]
}

// NewIntegerEnumField creates a new filter field for integer-based enums.
func NewIntegerEnumField[T contract.Integer, R any](
	subject contract.Aip160EnumSubject[T, R],
) contract.Aip160Field[R] {
	return &integerEnumField[T, R]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *integerEnumField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeEnum
}

// ValidateArg validates whether the provided argument is a valid integer in T.
func (f *integerEnumField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseTypedInt[T](arg)
	return err
}

// BuildCondition builds the query condition for the integer enum field.
func (f *integerEnumField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	val, err := parseTypedInt[T](arg)
	if err != nil {
		return zero, err
	}
	return buildEqualityCondition(f.subject, op, val, "integer enum")
}
