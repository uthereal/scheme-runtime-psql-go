package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// floatField is a filter field for float-like columns.
type floatField[Model any, T contract.Float] struct {
	subject contract.Aip160NumericSubject[Model, T]
}

// NewFloatField creates a new filter field for float-like columns.
func NewFloatField[Model any, T contract.Float](
	subject contract.Aip160NumericSubject[Model, T],
) contract.Aip160Field[Model] {
	return &floatField[Model, T]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *floatField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeFloat
}

// ValidateArg validates whether the provided argument is a valid float in T.
func (f *floatField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseTypedFloat[T](arg)
	return err
}

// BuildCondition builds the query condition for the float field.
func (f *floatField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := parseTypedFloat[T](arg)
	if err != nil {
		return nil, err
	}

	return buildOrderedCondition(f.subject, op, val, "float")
}
