package column

import (
	"fmt"
	"reflect"

	"github.com/google/uuid"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// UUIDColumn represents a strongly-typed column schema for UUID fields.
type UUIDColumn[Model any] struct {
	Column[Model, uuid.UUID]
}

// ToTypedSlice converts an untyped slice of values to a strongly-typed slice.
func (c UUIDColumn[Model]) ToTypedSlice(slice []any) any {
	if len(slice) == 0 {
		return []uuid.UUID{}
	}

	isPointer := false
	for _, v := range slice {
		if v != nil {
			isPointer = reflect.TypeOf(v).Kind() == reflect.Pointer
			break
		}
	}

	if isPointer {
		res := make([]*uuid.UUID, len(slice))
		for i, v := range slice {
			parsed, ok := parseUUIDValue(v)
			if !ok {
				continue
			}
			copied := parsed
			res[i] = &copied
		}
		return res
	}

	res := make([]uuid.UUID, len(slice))
	for i, v := range slice {
		parsed, ok := parseUUIDValue(v)
		if !ok {
			continue
		}
		res[i] = parsed
	}
	return res
}

// Gt returns a greater-than comparison condition (e.g., column > value).
func (c UUIDColumn[Model]) Gt(val uuid.UUID) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThan, val)
}

// Gte returns a greater-than-or-equal-to comparison condition
// (e.g., column >= value).
func (c UUIDColumn[Model]) Gte(val uuid.UUID) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGreaterThanOrEqual, val)
}

// Lt returns a less-than comparison condition (e.g., column < value).
func (c UUIDColumn[Model]) Lt(val uuid.UUID) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThan, val)
}

// Lte returns a less-than-or-equal-to comparison condition
// (e.g., column <= value).
func (c UUIDColumn[Model]) Lte(val uuid.UUID) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpLessThanOrEqual, val)
}

// parseUUIDValue parses a uuid.UUID from a value, pointer, string, or
// fmt.Stringer, safely skipping nil and typed-nil pointers.
func parseUUIDValue(v any) (uuid.UUID, bool) {
	if v == nil {
		return uuid.Nil, false
	}

	switch val := v.(type) {
	case uuid.UUID:
		return val, true
	case *uuid.UUID:
		if val == nil {
			return uuid.Nil, false
		}
		return *val, true
	case string:
		parsed, err := uuid.Parse(val)
		return parsed, err == nil
	case *string:
		if val == nil {
			return uuid.Nil, false
		}
		parsed, err := uuid.Parse(*val)
		return parsed, err == nil
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return uuid.Nil, false
		}
		v = rv.Elem().Interface()
	}

	stringer, ok := v.(fmt.Stringer)
	if ok {
		parsed, err := uuid.Parse(stringer.String())
		return parsed, err == nil
	}

	parsed, err := uuid.Parse(fmt.Sprint(v))
	return parsed, err == nil
}
