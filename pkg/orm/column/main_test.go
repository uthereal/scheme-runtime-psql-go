package column

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// mockQueryStateProvider is a stub contract.QueryStateProvider for tests.
type mockQueryStateProvider struct {
	contract.QueryStateProvider
}

// stringerVal is a fmt.Stringer helper for UUID parsing tests.
type stringerVal struct {
	text string
}

// String returns the wrapped string value.
func (s stringerVal) String() string {
	return s.text
}
