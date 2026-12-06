package where

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_RawWhere(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		w    RawWhere
	}{
		{
			name: "raw with bindings",
			w: RawWhere{
				Sql:      "price > ? AND tax < ?",
				Bindings: []any{100, 10},
				Boolean:  contract.BoolAnd,
			},
		},
		{
			name: "raw with nil bindings",
			w: RawWhere{
				Sql:      "active = true",
				Bindings: nil,
				Boolean:  contract.BoolOr,
			},
		},
		{
			name: "raw with empty bindings",
			w: RawWhere{
				Sql:      "1 = 1",
				Bindings: []any{},
				Boolean:  contract.BoolAnd,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.w.Sql, tt.w.GetSql())
			assert.Equal(t, tt.w.Bindings, tt.w.GetBindings())
			assert.Equal(t, tt.w.Boolean, tt.w.GetBoolean())
		})
	}
}

func Test_RawWhere_WithBoolean(t *testing.T) {
	t.Parallel()

	orig := RawWhere{
		Sql:      "price > ?",
		Bindings: []any{100},
		Boolean:  contract.BoolAnd,
	}

	updated, ok := orig.WithBoolean(contract.BoolOr).(RawWhere)
	require.True(t, ok)
	assert.Equal(t, contract.BoolOr, updated.GetBoolean())
	assert.Equal(t, orig.Sql, updated.GetSql())
	assert.Equal(t, orig.Bindings, updated.GetBindings())
	assert.Equal(t, contract.BoolAnd, orig.GetBoolean())

	gotBindings := updated.GetBindings()
	gotBindings[0] = 999
	assert.Equal(t, []any{100}, orig.GetBindings())
	assert.Equal(t, []any{100}, updated.GetBindings())
}
