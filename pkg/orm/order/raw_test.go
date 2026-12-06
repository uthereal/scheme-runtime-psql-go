package order

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_RawOrder_GetSql(t *testing.T) {
	t.Parallel()

	o := RawOrder{
		Sql: "random()",
	}
	assert.Equal(t, "random()", o.GetSql())
}

func Test_RawOrder_GetDirection(t *testing.T) {
	t.Parallel()

	o := RawOrder{
		Direction: contract.SortAsc,
	}
	assert.Equal(t, contract.SortAsc, o.GetDirection())
}
