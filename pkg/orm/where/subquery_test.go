package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_SubQueryWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    SubQueryWhere
	}{
		{
			name: "subquery comparison",
			w: SubQueryWhere{
				Column:   "id",
				Operator: contract.OpEqual,
				Query:    mockQueryStateProvider{id: "s1"},
				Boolean:  contract.BoolAnd,
			},
		},
		{
			name: "subquery with nil query",
			w: SubQueryWhere{
				Column:   "user_id",
				Operator: contract.OpNotEqual,
				Query:    nil,
				Boolean:  contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Column, tt.w.GetColumn())
			assert.Equal(t, tt.w.Operator, tt.w.GetOperator())
			assert.Equal(t, tt.w.Query, tt.w.GetQuery())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_SubQueryWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	q := mockQueryStateProvider{id: "s1"}
	orig := SubQueryWhere{
		Column:   "id",
		Operator: contract.OpEqual,
		Query:    q,
		Boolean:  contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(SubQueryWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.Equal(t, orig.Operator, updated.GetOperator())
	assert.Equal(t, q, updated.GetQuery())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
