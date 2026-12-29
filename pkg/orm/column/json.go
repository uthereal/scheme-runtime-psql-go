package column

import (
	"encoding/json"
	"reflect"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// JSONColumn represents a strongly-typed column schema for JSON or
// JSONB fields.
type JSONColumn[Model any, Type any] struct {
	Column[Model, Type]
}

// ToTypedSlice converts a generic []any slice to a JSON []string slice for
// non-nullable JSON/JSONB columns.
func (c JSONColumn[Model, Type]) ToTypedSlice(slice []any) any {
	res := make([]string, len(slice))
	for i, v := range slice {
		if isNilJSONValue(v) {
			res[i] = "null"
			continue
		}
		res[i] = encodeJSONValue(v)
	}
	return res
}

// PostgresCast returns the PostgreSQL cast suffix for JSONB array.
func (c JSONColumn[Model, Type]) PostgresCast() string {
	return "::jsonb[]"
}

// Contains returns a condition checking if the JSON document contains
// the specified payload.
func (c JSONColumn[Model, Type]) Contains(
	val any,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpJsonContains, val)
}

// HasKey returns a condition checking if the JSON document contains
// the specified top-level key.
func (c JSONColumn[Model, Type]) HasKey(
	key string,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpJsonKeyExist, key)
}

// KeyEq returns a condition checking if a specific nested JSON key
// equals the given value.
func (c JSONColumn[Model, Type]) KeyEq(
	key string, val any,
) contract.ModelWhere[Model] {
	return where.Bind[Model](where.JsonWhere{
		Column:   c.Name,
		Key:      key,
		Operator: contract.OpEqual,
		Value:    val,
		Boolean:  contract.BoolAnd,
	})
}

// isNilJSONValue reports whether v is nil or a typed-nil pointer.
func isNilJSONValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

// encodeJSONValue encodes v as a JSON string, preserving raw []byte JSON.
func encodeJSONValue(v any) string {
	raw, ok := v.([]byte)
	if ok {
		return string(raw)
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(encoded)
}
