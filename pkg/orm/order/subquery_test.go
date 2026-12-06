package order

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_SubQueryOrder_GetQuery(t *testing.T) {
	t.Parallel()

	type mockQuery struct {
		contract.QueryStateProvider
	}
	m := mockQuery{}
	o := SubQueryOrder{
		Query: m,
	}
	assert.Equal(t, m, o.GetQuery())
}

func Test_SubQueryOrder_GetDirection(t *testing.T) {
	t.Parallel()

	o := SubQueryOrder{
		Direction: contract.SortAsc,
	}
	assert.Equal(t, contract.SortAsc, o.GetDirection())
}

func Test_SubQueryOrder_GetNulls(t *testing.T) {
	t.Parallel()

	o := SubQueryOrder{
		Nulls: contract.NullsFirst,
	}
	assert.Equal(t, contract.NullsFirst, o.GetNulls())
}
