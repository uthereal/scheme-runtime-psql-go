package fields

import (
	"fmt"

	"github.com/google/uuid"
	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// uuidField represents a filter field for UUID columns.
type uuidField[T uuid.UUID, R any] struct {
	subject contract.Aip160UUIDSubject[T, R]
}

// NewUUIDField creates a new filter field for UUID columns.
func NewUUIDField[T uuid.UUID, R any](
	subject contract.Aip160UUIDSubject[T, R],
) contract.Aip160Field[R] {
	return &uuidField[T, R]{subject: subject}
}

// Type returns the field type.
func (f *uuidField[T, R]) Type() contract.Aip160FieldType {
	return contract.TypeUUID
}

// ValidateArg validates that the provided argument can be parsed as a UUID.
func (f *uuidField[T, R]) ValidateArg(arg *luciaip160.Arg) error {
	_, err := parseUUID[T](arg)
	return err
}

// BuildCondition builds an AIP-160 filter condition for a UUID field.
func (f *uuidField[T, R]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (R, error) {
	var zero R
	parsed, err := parseUUID[T](arg)
	if err != nil {
		return zero, err
	}
	return buildEqualityCondition(f.subject, op, parsed, "uuid")
}

// parseUUID coerces arg to a string and parses it as a UUID.
func parseUUID[T uuid.UUID](arg *luciaip160.Arg) (T, error) {
	var zero T
	val, err := ormaip160.CoerceArgToStringConstant(arg)
	if err != nil {
		return zero, err
	}
	parsed, err := uuid.Parse(val)
	if err != nil {
		return zero, fmt.Errorf(
			"failed to parse UUID value %q -> %w",
			val,
			err,
		)
	}
	return T(parsed), nil
}
