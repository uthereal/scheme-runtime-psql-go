package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_BetweenWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    BetweenWhere
	}{
		{
			name: "between inclusive",
			w: BetweenWhere{
				Column:  "age",
				Min:     18,
				Max:     65,
				Not:     false,
				Boolean: contract.BoolAnd,
			},
		},
		{
			name: "not between with nil bounds",
			w: BetweenWhere{
				Column:  "score",
				Min:     nil,
				Max:     nil,
				Not:     true,
				Boolean: contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Column, tt.w.GetColumn())
			assert.Equal(t, tt.w.Min, tt.w.GetMin())
			assert.Equal(t, tt.w.Max, tt.w.GetMax())
			assert.Equal(t, tt.w.Not, tt.w.IsNot())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_BetweenWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := BetweenWhere{
		Column:  "age",
		Min:     18,
		Max:     65,
		Not:     true,
		Boolean: contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(BetweenWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.Equal(t, orig.Min, updated.GetMin())
	assert.Equal(t, orig.Max, updated.GetMax())
	assert.Equal(t, orig.Not, updated.IsNot())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
