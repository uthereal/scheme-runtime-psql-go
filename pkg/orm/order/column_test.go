package order

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_ColumnOrder_GetColumn(t *testing.T) {
	t.Parallel()

	o := ColumnOrder{
		Column: "created_at",
	}
	assert.Equal(t, "created_at", o.GetColumn())
}

func Test_ColumnOrder_GetDirection(t *testing.T) {
	t.Parallel()

	o := ColumnOrder{
		Direction: contract.SortDesc,
	}
	assert.Equal(t, contract.SortDesc, o.GetDirection())
}

func Test_ColumnOrder_GetNulls(t *testing.T) {
	t.Parallel()

	o := ColumnOrder{
		Nulls: contract.NullsLast,
	}
	assert.Equal(t, contract.NullsLast, o.GetNulls())
}

func Test_ColumnOrder_GetUsingOperator(t *testing.T) {
	t.Parallel()

	o := ColumnOrder{
		UsingOperator: contract.OpEqual,
	}
	assert.Equal(t, contract.OpEqual, o.GetUsingOperator())
}
