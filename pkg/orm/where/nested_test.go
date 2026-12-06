package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_NestedWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    NestedWhere
	}{
		{
			name: "nested group",
			w: NestedWhere{
				Query:   mockQueryStateProvider{id: "n1"},
				Not:     false,
				Boolean: contract.BoolAnd,
			},
		},
		{
			name: "negated nested with nil query",
			w: NestedWhere{
				Query:   nil,
				Not:     true,
				Boolean: contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Query, tt.w.GetQuery())
			assert.Equal(t, tt.w.Not, tt.w.IsNegated())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_NestedWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	q := mockQueryStateProvider{id: "n1"}
	orig := NestedWhere{
		Query:   q,
		Not:     true,
		Boolean: contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(NestedWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, q, updated.GetQuery())
	assert.True(t, updated.IsNegated())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
