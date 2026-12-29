package fields

import (
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// boolField is a filter field for boolean columns.
type boolField[Model any] struct {
	subject contract.Aip160BoolSubject[Model]
}

// NewBoolField creates a new filter field for boolean columns.
func NewBoolField[Model any](
	subject contract.Aip160BoolSubject[Model],
) contract.Aip160Field[Model] {
	return &boolField[Model]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *boolField[Model]) Type() contract.Aip160FieldType {
	return contract.TypeBool
}

// ValidateArg validates whether the provided argument is a valid boolean.
func (f *boolField[Model]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToBoolConstant(arg)
	return err
}

// BuildCondition builds the query condition for the boolean field.
func (f *boolField[Model]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := ormaip160.CoerceArgToBoolConstant(arg)
	if err != nil {
		return nil, err
	}

	return buildEqualityCondition(f.subject, op, val, "bool")
}
