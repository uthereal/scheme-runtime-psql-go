package column

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// ArrayColumn represents a strongly-typed column schema for database arrays.
type ArrayColumn[Model any, Elem any] struct {
	Column[Model, []Elem]
}

// ToTypedSlice converts a generic []any slice of array values to a PostgreSQL
// array literal []string slice for non-nullable array columns.
func (ac ArrayColumn[Model, Elem]) ToTypedSlice(slice []any) any {
	res := make([]string, len(slice))
	for i, v := range slice {
		res[i] = formatArrayLiteral(extractArrayValue[Elem](v))
	}
	return res
}

// PostgresCast returns the PostgreSQL array cast suffix for Elem.
func (ac ArrayColumn[Model, Elem]) PostgresCast() string {
	return Column[Model, Elem]{}.PostgresCast()
}

// IsArray returns true for ArrayColumn.
func (ac ArrayColumn[Model, Elem]) IsArray() bool {
	return true
}

// Contains returns a condition checking if the array contains all
// specified values.
func (ac ArrayColumn[Model, Elem]) Contains(
	vals []Elem,
) contract.ModelWhere[Model] {
	return basicWhere[Model](ac.Name, contract.OpArrayContains, vals)
}

// Overlaps returns a condition checking if the array shares any
// elements with the specified values.
func (ac ArrayColumn[Model, Elem]) Overlaps(
	vals []Elem,
) contract.ModelWhere[Model] {
	return basicWhere[Model](ac.Name, contract.OpArrayOverlap, vals)
}

// ContainedBy returns a condition checking if the array is contained by
// the specified values.
func (ac ArrayColumn[Model, Elem]) ContainedBy(
	vals []Elem,
) contract.ModelWhere[Model] {
	return basicWhere[Model](ac.Name, contract.OpArrayContainedBy, vals)
}

// Concat returns a condition checking if concatenating elements matches the
// given array.
func (ac ArrayColumn[Model, Elem]) Concat(
	vals []Elem,
) contract.ModelWhere[Model] {
	return basicWhere[Model](ac.Name, contract.OpArrayConcat, vals)
}

// isNilArrayValue reports whether v is nil or a typed-nil *[]Elem.
func isNilArrayValue[Elem any](v any) bool {
	if v == nil {
		return true
	}
	ptr, ok := v.(*[]Elem)
	return ok && ptr == nil
}

// extractArrayValue unwraps a []Elem or *[]Elem value.
func extractArrayValue[Elem any](v any) []Elem {
	switch val := v.(type) {
	case []Elem:
		return val
	case *[]Elem:
		if val != nil {
			return *val
		}
	}
	return nil
}

// formatArrayLiteral encodes target as a PostgreSQL array literal string.
func formatArrayLiteral[Elem any](target []Elem) string {
	if len(target) == 0 {
		return "{}"
	}
	strs, ok := any(target).([]string)
	if ok {
		var sb strings.Builder
		sb.WriteByte('{')
		for i, s := range strs {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteByte('"')
			for j := 0; j < len(s); j++ {
				if s[j] == '\\' || s[j] == '"' {
					sb.WriteByte('\\')
				}
				sb.WriteByte(s[j])
			}
			sb.WriteByte('"')
		}
		sb.WriteByte('}')
		return sb.String()
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(target)
	if err != nil {
		return "{}"
	}
	raw := bytes.TrimSuffix(buf.Bytes(), []byte{'\n'})
	if len(raw) >= 2 && raw[0] == '[' && raw[len(raw)-1] == ']' {
		return "{" + string(raw[1:len(raw)-1]) + "}"
	}
	return string(raw)
}
