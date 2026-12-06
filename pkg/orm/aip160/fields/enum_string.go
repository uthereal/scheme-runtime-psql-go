package fields

import (
	"fmt"
	"maps"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// stringEnumField is a filter field for string-based enums.
type stringEnumField[T ~string, R any] struct {
	subject         contract.Aip160EnumSubject[T, R]
	mapInputToValue map[string]T
	mapped          bool
}

// NewStringEnumField creates a new filter field for string-based enums.
func NewStringEnumField[T ~string, R any](
	subject contract.Aip160EnumSubject[T, R],
) contract.Aip160Field[R] {
	return &stringEnumField[T, R]{subject: subject}
}

// NewMappedStringEnumField creates a filter field for string-based enums that
// validates input values against mapInputToValue and maps them to T.
func NewMappedStringEnumField[T ~string, R any](
	subject contract.Aip160EnumSubject[T, R],
	mapInputToValue map[string]T,
) contract.Aip160Field[R] {
	return &stringEnumField[T, R]{
		subject:         subject,
		mapInputToValue: maps.Clone(mapInputToValue),
		mapped:          true,
	}
}

// Type returns the AIP-160 field type for this field.
func (f *stringEnumField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeEnum
}

// resolve coerces arg to a string and maps it when allowlist mapping is set.
func (f *stringEnumField[T, R]) resolve(arg *luciaip160.Arg) (T, error) {
	val, err := ormaip160.CoerceArgToStringConstant(arg)
	if err != nil {
		return "", err
	}
	if !f.mapped {
		return T(val), nil
	}
	mapped, ok := f.mapInputToValue[val]
	if !ok {
		return "", fmt.Errorf("invalid enum value %q", val)
	}
	return mapped, nil
}

// ValidateArg validates whether the provided argument is a valid enum value.
func (f *stringEnumField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := f.resolve(arg)
	return err
}

// BuildCondition builds the query condition for the string enum field.
func (f *stringEnumField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	val, err := f.resolve(arg)
	if err != nil {
		return zero, err
	}
	return buildEqualityCondition(f.subject, op, val, "string enum")
}
