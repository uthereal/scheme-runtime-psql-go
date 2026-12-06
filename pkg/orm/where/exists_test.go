package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_ExistsWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    ExistsWhere
	}{
		{
			name: "exists with query",
			w: ExistsWhere{
				Query:   mockQueryStateProvider{id: "q1"},
				Not:     false,
				Boolean: contract.BoolAnd,
			},
		},
		{
			name: "not exists with nil query",
			w: ExistsWhere{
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
			assert.Equal(t, tt.w.Not, tt.w.IsNot())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_ExistsWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	q := mockQueryStateProvider{id: "q1"}
	orig := ExistsWhere{
		Query:   q,
		Not:     true,
		Boolean: contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(ExistsWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, q, updated.GetQuery())
	assert.True(t, updated.IsNot())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
