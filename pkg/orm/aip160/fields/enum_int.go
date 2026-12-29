package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// integerEnumField is a filter field for integer-based enums.
type integerEnumField[Model any, T contract.Integer] struct {
	subject contract.Aip160EnumSubject[Model, T]
}

// NewIntegerEnumField creates a new filter field for integer-based enums.
func NewIntegerEnumField[Model any, T contract.Integer](
	subject contract.Aip160EnumSubject[Model, T],
) contract.Aip160Field[Model] {
	return &integerEnumField[Model, T]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *integerEnumField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeEnum
}

// ValidateArg validates whether the provided argument is a valid integer in T.
func (f *integerEnumField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseTypedInt[T](arg)
	return err
}

// BuildCondition builds the query condition for the integer enum field.
func (f *integerEnumField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := parseTypedInt[T](arg)
	if err != nil {
		return nil, err
	}

	return buildEqualityCondition(f.subject, op, val, "integer enum")
}
