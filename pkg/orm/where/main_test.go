package where

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// mockQueryStateProvider is a stub implementation of
// contract.QueryStateProvider for testing.
type mockQueryStateProvider struct {
	contract.QueryStateProvider
	id string
}
