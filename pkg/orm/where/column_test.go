package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_ColumnWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    ColumnWhere
	}{
		{
			name: "equality comparison",
			w: ColumnWhere{
				First:    "updated_at",
				Operator: contract.OpGreaterThan,
				Second:   "created_at",
				Boolean:  contract.BoolAnd,
			},
		},
		{
			name: "or comparison",
			w: ColumnWhere{
				First:    "a",
				Operator: contract.OpEqual,
				Second:   "b",
				Boolean:  contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.First, tt.w.GetFirst())
			assert.Equal(t, tt.w.Operator, tt.w.GetOperator())
			assert.Equal(t, tt.w.Second, tt.w.GetSecond())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_ColumnWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := ColumnWhere{
		First:    "updated_at",
		Operator: contract.OpGreaterThan,
		Second:   "created_at",
		Boolean:  contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(ColumnWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.First, updated.GetFirst())
	assert.Equal(t, orig.Operator, updated.GetOperator())
	assert.Equal(t, orig.Second, updated.GetSecond())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
