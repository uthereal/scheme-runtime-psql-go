package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_NullWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    NullWhere
	}{
		{
			name: "is null",
			w: NullWhere{
				Column:  "deleted_at",
				Not:     false,
				Boolean: contract.BoolAnd,
			},
		},
		{
			name: "is not null",
			w: NullWhere{
				Column:  "verified_at",
				Not:     true,
				Boolean: contract.BoolOr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Column, tt.w.GetColumn())
			assert.Equal(t, tt.w.Not, tt.w.IsNot())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_NullWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := NullWhere{
		Column:  "deleted_at",
		Not:     true,
		Boolean: contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(NullWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Column, updated.GetColumn())
	assert.True(t, updated.IsNot())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())
}
