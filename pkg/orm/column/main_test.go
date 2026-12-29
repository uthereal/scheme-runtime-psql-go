package column

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// mockQueryStateProvider is a stub contract.ScalarQuery for tests.
type mockQueryStateProvider[T any] struct {
	contract.QueryStateProvider
}

// BindValue satisfies contract.ScalarQuery for T.
func (mockQueryStateProvider[T]) BindValue(_ T) {}

// stringerVal is a fmt.Stringer helper for UUID parsing tests.
type stringerVal struct {
	text string
}

// String returns the wrapped string value.
func (s stringerVal) String() string {
	return s.text
}
