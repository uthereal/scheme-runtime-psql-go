package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_DateWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    DateWhere
	}{
		{
			name: "year equality",
			w: DateWhere{
				Type:     "year",
				Column:   "created_at",
				Operator: contract.OpEqual,
				Value:    2026,
				Boolean:  contract.BoolAnd,
			},
		},
		{
			name: "date with nil value",
			w: DateWhere{
				Type:     "date",
				Column:   "deleted_at",
				Operator: contract.OpGreaterThan,
				Value:    nil,
				Boolean:  contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Type, tt.w.GetType())
			assert.Equal(t, tt.w.Column, tt.w.GetColumn())
			assert.Equal(t, tt.w.Operator, tt.w.GetOperator())
			assert.Equal(t, tt.w.Value, tt.w.GetValue())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_DateWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := DateWhere{
		Type:     "month",
		Column:   "created_at",
		Operator: contract.OpEqual,
		Value:    12,
		Boolean:  contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(DateWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Type, updated.GetType())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.Equal(t, orig.Operator, updated.GetOperator())
	assert.Equal(t, orig.Value, updated.GetValue())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
