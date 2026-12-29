package fields

import (
	"github.com/jackc/pgx/v5/pgtype"
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// decimalField is a filter field for exact decimal (pgtype.Numeric) columns.
type decimalField[Model any, T pgtype.Numeric] struct {
	subject contract.Aip160DecimalSubject[Model, T]
}

// NewDecimalField creates a new filter field for exact decimal columns.
func NewDecimalField[Model any, T pgtype.Numeric](
	subject contract.Aip160DecimalSubject[Model, T],
) contract.Aip160Field[Model] {
	return &decimalField[Model, T]{subject: subject}
}

// Type returns the AIP-160 field type for this field.
func (f *decimalField[Model, T]) Type() contract.Aip160FieldType {
	return contract.TypeDecimal
}

// ValidateArg validates whether the provided argument is a valid decimal.
func (f *decimalField[Model, T]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := ormaip160.CoerceArgToNumericConstant(arg)
	return err
}

// BuildCondition builds the query condition for the decimal field.
func (f *decimalField[Model, T]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[Model], error) {
	val, err := ormaip160.CoerceArgToNumericConstant(arg)
	if err != nil {
		return nil, err
	}

	return buildOrderedCondition(f.subject, op, T(val), "decimal")
}
