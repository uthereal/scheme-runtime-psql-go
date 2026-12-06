package aip160

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_HasOperator(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  contract.Aip160FieldType
		op   contract.Aip160Operator
		want bool
	}{
		{name: "bool eq", typ: contract.TypeBool, op: contract.OpEq, want: true},
		{name: "bool gt", typ: contract.TypeBool, op: contract.OpGt, want: false},
		{name: "decimal gt", typ: contract.TypeDecimal, op: contract.OpGt, want: true},
		{name: "duration lte", typ: contract.TypeDuration, op: contract.OpLtEq, want: true},
		{name: "enum neq", typ: contract.TypeEnum, op: contract.OpNotEq, want: true},
		{name: "float gte", typ: contract.TypeFloat, op: contract.OpGtEq, want: true},
		{name: "int lt", typ: contract.TypeInt, op: contract.OpLt, want: true},
		{name: "string has", typ: contract.TypeString, op: contract.OpHas, want: true},
		{name: "timestamp eq", typ: contract.TypeTimestamp, op: contract.OpEq, want: true},
		{name: "uuid neq", typ: contract.TypeUUID, op: contract.OpNotEq, want: true},
		{name: "unknown type", typ: "unknown", op: contract.OpEq, want: false},
		{name: "unknown op", typ: contract.TypeBool, op: "unknown", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, HasOperator(tt.typ, tt.op))
		})
	}
}
