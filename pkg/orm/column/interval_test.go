package column

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_IntervalColumn_Comparisons(t *testing.T) {
	t.Parallel()

	c := IntervalColumn[any, pgtype.Interval]{
		Column: Column[any, pgtype.Interval]{Name: "duration"},
	}
	val := pgtype.Interval{Days: 1, Valid: true}

	tests := []struct {
		name   string
		cond   contract.ModelWhere[any]
		wantOp contract.ComparisonOperator
	}{
		{name: "Gt", cond: c.Gt(val), wantOp: contract.OpGreaterThan},
		{name: "Gte", cond: c.Gte(val), wantOp: contract.OpGreaterThanOrEqual},
		{name: "Lt", cond: c.Lt(val), wantOp: contract.OpLessThan},
		{name: "Lte", cond: c.Lte(val), wantOp: contract.OpLessThanOrEqual},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			bw, ok := tt.cond.WhereClause().(where.BasicWhere)
			require.True(t, ok)
			assert.Equal(t, "duration", bw.Column)
			assert.Equal(t, tt.wantOp, bw.Operator)
			assert.Equal(t, val, bw.Value)
		})
	}
}

func Test_NullableIntervalColumn(t *testing.T) {
	t.Parallel()

	c := NullableIntervalColumn[any, pgtype.Interval]{
		IntervalColumn: IntervalColumn[any, pgtype.Interval]{
			Column: Column[any, pgtype.Interval]{Name: "duration"},
		},
	}
	val := pgtype.Interval{Days: 2, Valid: true}

	assert.Equal(t, nullWhere[any]("duration", false), c.IsNull())
	assert.Equal(t, nullWhere[any]("duration", true), c.IsNotNull())
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpEqual, val),
		c.EqPtr(&val),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpNotEqual, val),
		c.NeqPtr(&val),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpGreaterThan, val),
		c.GtPtr(&val),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpGreaterThanOrEqual, val),
		c.GtePtr(&val),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpLessThan, val),
		c.LtPtr(&val),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpLessThanOrEqual, val),
		c.LtePtr(&val),
	)

	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpGreaterThan, nil),
		c.GtPtr(nil),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpGreaterThanOrEqual, nil),
		c.GtePtr(nil),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpLessThan, nil),
		c.LtPtr(nil),
	)
	assert.Equal(
		t,
		basicWhere[any]("duration", contract.OpLessThanOrEqual, nil),
		c.LtePtr(nil),
	)

	assert.Equal(
		t,
		order.ColumnOrder{
			Column:    "duration",
			Direction: contract.SortAsc,
			Nulls:     contract.NullsFirst,
		},
		c.AscNullsFirst().OrderClause(),
	)
	assert.Equal(
		t,
		order.ColumnOrder{
			Column:    "duration",
			Direction: contract.SortAsc,
			Nulls:     contract.NullsLast,
		},
		c.AscNullsLast().OrderClause(),
	)
	assert.Equal(
		t,
		order.ColumnOrder{
			Column:    "duration",
			Direction: contract.SortDesc,
			Nulls:     contract.NullsFirst,
		},
		c.DescNullsFirst().OrderClause(),
	)
	assert.Equal(
		t,
		order.ColumnOrder{
			Column:    "duration",
			Direction: contract.SortDesc,
			Nulls:     contract.NullsLast,
		},
		c.DescNullsLast().OrderClause(),
	)
}
