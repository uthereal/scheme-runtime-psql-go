package column

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_NullableUUIDColumn(t *testing.T) {
	t.Parallel()

	c := NullableUUIDColumn[any]{
		UUIDColumn: UUIDColumn[any]{
			Column: Column[any, uuid.UUID]{Name: "subscription_id"},
		},
	}
	u := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	isNull, ok := c.IsNull().WhereClause().(where.NullWhere)
	assert.True(t, ok)
	assert.Equal(t, "subscription_id", isNull.Column)
	assert.False(t, isNull.Not)

	isNotNull, ok := c.IsNotNull().WhereClause().(where.NullWhere)
	assert.True(t, ok)
	assert.Equal(t, "subscription_id", isNotNull.Column)
	assert.True(t, isNotNull.Not)

	eqPtr, ok := c.EqPtr(&u).WhereClause().(where.BasicWhere)
	assert.True(t, ok)
	assert.Equal(t, contract.OpEqual, eqPtr.Operator)
	assert.Equal(t, u, eqPtr.Value)

	neqPtr, ok := c.NeqPtr(&u).WhereClause().(where.BasicWhere)
	assert.True(t, ok)
	assert.Equal(t, contract.OpNotEqual, neqPtr.Operator)
	assert.Equal(t, u, neqPtr.Value)

	assert.Equal(t, order.ColumnOrder{
		Column:    "subscription_id",
		Direction: contract.SortAsc,
		Nulls:     contract.NullsFirst,
	}, c.AscNullsFirst().OrderClause())
	assert.Equal(t, order.ColumnOrder{
		Column:    "subscription_id",
		Direction: contract.SortAsc,
		Nulls:     contract.NullsLast,
	}, c.AscNullsLast().OrderClause())
	assert.Equal(t, order.ColumnOrder{
		Column:    "subscription_id",
		Direction: contract.SortDesc,
		Nulls:     contract.NullsFirst,
	}, c.DescNullsFirst().OrderClause())
	assert.Equal(t, order.ColumnOrder{
		Column:    "subscription_id",
		Direction: contract.SortDesc,
		Nulls:     contract.NullsLast,
	}, c.DescNullsLast().OrderClause())
}
