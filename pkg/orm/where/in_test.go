package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_InWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    InWhere
	}{
		{
			name: "in with values",
			w: InWhere{
				Column:  "id",
				Values:  []any{1, 2, 3},
				Not:     false,
				Boolean: contract.BoolAnd,
			},
		},
		{
			name: "not in with nil values",
			w: InWhere{
				Column:  "status",
				Values:  nil,
				Not:     true,
				Boolean: contract.BoolOr,
			},
		},
		{
			name: "in with empty values",
			w: InWhere{
				Column:  "role",
				Values:  []any{},
				Not:     false,
				Boolean: contract.BoolAnd,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Column, tt.w.GetColumn())
			assert.Equal(t, tt.w.Values, tt.w.GetValues())
			assert.Equal(t, tt.w.Not, tt.w.IsNot())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_InWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := InWhere{
		Column:  "id",
		Values:  []any{1, 2},
		Not:     true,
		Boolean: contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(InWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.Equal(t, orig.Values, updated.GetValues())
	assert.True(t, updated.IsNot())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())

	gotVals := updated.GetValues()
	gotVals[0] = 99
	assert.Equal(t, []any{1, 2}, orig.GetValues())
	assert.Equal(t, []any{1, 2}, updated.GetValues())
}
