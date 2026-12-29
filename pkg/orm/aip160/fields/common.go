// Package fields provides strongly-typed contract.Aip160Field builders for
// evaluating AIP-160 filter restrictions against Scheme column subjects.
package fields

import (
	"fmt"
	"math"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// equalitySubject defines equality operations for AIP-160 field builders.
type equalitySubject[Model any, T any] interface {
	// Eq checks if the subject equals val.
	Eq(val T) (cond contract.ModelWhere[Model])

	// Neq checks if the subject does not equal val.
	Neq(val T) (cond contract.ModelWhere[Model])
}

// orderedSubject defines ordered comparison operations for AIP-160 field
// builders.
type orderedSubject[Model any, T any] interface {
	equalitySubject[Model, T]

	// Gt checks if the subject is greater than val.
	Gt(val T) (cond contract.ModelWhere[Model])

	// Gte checks if the subject is greater than or equal to val.
	Gte(val T) (cond contract.ModelWhere[Model])

	// Lt checks if the subject is less than val.
	Lt(val T) (cond contract.ModelWhere[Model])

	// Lte checks if the subject is less than or equal to val.
	Lte(val T) (cond contract.ModelWhere[Model])
}

// buildEqualityCondition dispatches = and != operators onto subject.
func buildEqualityCondition[Model any, T any](
	subject equalitySubject[Model, T],
	op contract.Aip160Operator,
	val T,
	fieldName string,
) (contract.ModelWhere[Model], error) {
	switch op {
	case contract.OpEq:
		return subject.Eq(val), nil
	case contract.OpNotEq:
		return subject.Neq(val), nil
	default:
		return nil, fmt.Errorf(
			"unsupported operator %q for %s field",
			op,
			fieldName,
		)
	}
}

// buildOrderedCondition dispatches =, !=, >, >=, <, <= operators onto subject.
func buildOrderedCondition[Model any, T any](
	subject orderedSubject[Model, T],
	op contract.Aip160Operator,
	val T,
	fieldName string,
) (contract.ModelWhere[Model], error) {
	switch op {
	case contract.OpEq:
		return subject.Eq(val), nil
	case contract.OpNotEq:
		return subject.Neq(val), nil
	case contract.OpGt:
		return subject.Gt(val), nil
	case contract.OpGtEq:
		return subject.Gte(val), nil
	case contract.OpLt:
		return subject.Lt(val), nil
	case contract.OpLtEq:
		return subject.Lte(val), nil
	default:
		return nil, fmt.Errorf(
			"unsupported operator %q for %s field",
			op,
			fieldName,
		)
	}
}

// parseTypedInt coerces arg to T and verifies that the value fits within T's
// range without truncation or signedness wraparound.
func parseTypedInt[T contract.Integer](arg *luciaip160.Arg) (T, error) {
	val, err := ormaip160.CoerceArgToIntConstant(arg)
	if err != nil {
		return 0, err
	}

	converted := T(val)
	if int64(converted) != val || (val < 0 && converted > 0) {
		return 0, fmt.Errorf("integer value %d out of range", val)
	}
	return converted, nil
}

// parseTypedFloat coerces arg to T and verifies that narrowing to float32 does
// not overflow to infinity.
func parseTypedFloat[T contract.Float](arg *luciaip160.Arg) (T, error) {
	val, err := ormaip160.CoerceArgToFloatConstant(arg)
	if err != nil {
		return 0, err
	}

	converted := T(val)
	if math.IsInf(float64(converted), 0) {
		return 0, fmt.Errorf("float value %g out of range", val)
	}
	return converted, nil
}
