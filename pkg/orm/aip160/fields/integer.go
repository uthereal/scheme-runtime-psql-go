package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// integerField represents a filter field for integer columns.
type integerField[Model any, T contract.Integer] struct {
	subject contract.Aip160NumericSubject[Model, T]
}

// NewIntegerField creates a new filter field for integer-like columns.
func NewIntegerField[Model any, T contract.Integer](
	subject contract.Aip160NumericSubject[Model, T],
) contract.Aip160Field[Model] {
	return &integerField[Model, T]{subject: subject}
}

// Type returns the field type.
func (f *integerField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeInt
}

// ValidateArg validates that the provided argument can be coerced to T.
func (f *integerField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseTypedInt[T](arg)
	return err
}

// BuildCondition builds an AIP-160 filter condition for an integer field.
func (f *integerField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := parseTypedInt[T](arg)
	if err != nil {
		return nil, err
	}

	return buildOrderedCondition(f.subject, op, val, "integer")
}
