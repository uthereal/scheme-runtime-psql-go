package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_BasicWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    BasicWhere
	}{
		{
			name: "standard equality",
			w: BasicWhere{
				Column:   "email",
				Operator: contract.OpEqual,
				Value:    "test@example.com",
				Boolean:  contract.BoolAnd,
			},
		},
		{
			name: "nil value with or",
			w: BasicWhere{
				Column:   "age",
				Operator: contract.OpNotEqual,
				Value:    nil,
				Boolean:  contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Column, tt.w.GetColumn())
			assert.Equal(t, tt.w.Operator, tt.w.GetOperator())
			assert.Equal(t, tt.w.Value, tt.w.GetValue())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_BasicWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := BasicWhere{
		Column:   "email",
		Operator: contract.OpEqual,
		Value:    "a@b.com",
		Boolean:  contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(BasicWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.Equal(t, orig.Operator, updated.GetOperator())
	assert.Equal(t, orig.Value, updated.GetValue())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
