package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_JsonWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    JsonWhere
	}{
		{
			name: "json key equality",
			w: JsonWhere{
				Column:   "metadata",
				Key:      "theme",
				Operator: contract.OpEqual,
				Value:    "dark",
				Boolean:  contract.BoolAnd,
			},
		},
		{
			name: "json key with nil value",
			w: JsonWhere{
				Column:   "settings",
				Key:      "alerts",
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
			assert.Equal(t, tt.w.Key, tt.w.GetKey())
			assert.Equal(t, tt.w.Operator, tt.w.GetOperator())
			assert.Equal(t, tt.w.Value, tt.w.GetValue())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_JsonWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := JsonWhere{
		Column:   "metadata",
		Key:      "theme",
		Operator: contract.OpEqual,
		Value:    "dark",
		Boolean:  contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(JsonWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.Equal(t, orig.Key, updated.GetKey())
	assert.Equal(t, orig.Operator, updated.GetOperator())
	assert.Equal(t, orig.Value, updated.GetValue())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
