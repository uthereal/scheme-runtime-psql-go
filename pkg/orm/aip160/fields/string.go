package fields

import (
	"fmt"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// stringField represents a filter field for string columns.
type stringField[Model any, T ~string] struct {
	subject contract.Aip160StringSubject[Model, T]
}

// NewStringField creates a new filter field for string-like columns.
func NewStringField[Model any, T ~string](
	subject contract.Aip160StringSubject[Model, T],
) contract.Aip160Field[Model] {
	return &stringField[Model, T]{subject: subject}
}

// Type returns the field type.
func (f *stringField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeString
}

// ValidateArg validates that the provided argument can be coerced to a
// string.
func (f *stringField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToStringConstant(arg)
	return err
}

// BuildCondition builds an AIP-160 filter condition for a string field.
func (f *stringField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := ormaip160.CoerceArgToStringConstant(arg)
	if err != nil {
		return nil, err
	}

	switch op {
	case contract.OpEq:
		return f.subject.Eq(T(val)), nil
	case contract.OpNotEq:
		return f.subject.Neq(T(val)), nil
	case contract.OpHas:
		return f.subject.ContainsFold(val), nil
	default:
		return nil, fmt.Errorf(
			"unsupported operator %q for string field",
			op,
		)
	}
}
