package grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_BindingsTracker_Bind(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		initial      []any
		bindVal      any
		wantHolder   string
		wantBindings []any
	}{
		{
			name:         "first bind",
			initial:      nil,
			bindVal:      "first",
			wantHolder:   "$1",
			wantBindings: []any{"first"},
		},
		{
			name:         "subsequent bind",
			initial:      []any{"first"},
			bindVal:      "second",
			wantHolder:   "$2",
			wantBindings: []any{"first", "second"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{values: tt.initial}
			got := tracker.Bind(tt.bindVal)

			assert.Equal(t, tt.wantHolder, got)
			assert.Equal(t, tt.wantBindings, tracker.values)
		})
	}
}
