package grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_PostgresGrammar_CompileOrders(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()

	subState := mockQueryState{
		schemaName: "public",
		tableName:  "roles",
		columns:    []string{"id"},
		wheres: []contract.Where{
			where.BasicWhere{
				Column:   "active",
				Operator: contract.OpEqual,
				Value:    true,
				Boolean:  contract.BoolAnd,
			},
		},
	}

	tests := []struct {
		name         string
		orders       []contract.Order
		wantSql      string
		wantBindings []any
	}{
		{
			name:    "empty orders",
			orders:  nil,
			wantSql: "",
		},
		{
			name:    "nil order element skipped",
			orders:  []contract.Order{nil},
			wantSql: "",
		},
		{
			name: "empty raw order sql skipped",
			orders: []contract.Order{
				order.RawOrder{Sql: "", Direction: contract.SortAsc},
			},
			wantSql: "",
		},
		{
			name: "nil subquery order yields empty",
			orders: []contract.Order{
				order.SubQueryOrder{Query: nil, Direction: contract.SortAsc},
			},
			wantSql: "",
		},
		{
			name: "raw order empty direction",
			orders: []contract.Order{
				order.RawOrder{Sql: "id", Direction: ""},
			},
			wantSql: "ORDER BY id",
		},
		{
			name: "raw order with direction",
			orders: []contract.Order{
				order.RawOrder{Sql: "random()", Direction: contract.SortAsc},
			},
			wantSql: "ORDER BY random() ASC",
		},
		{
			name: "column order empty direction and nulls",
			orders: []contract.Order{
				order.ColumnOrder{Column: "id"},
			},
			wantSql: `ORDER BY "id"`,
		},
		{
			name: "column order custom using operator",
			orders: []contract.Order{
				order.ColumnOrder{
					Column:        "id",
					Direction:     contract.SortUsing,
					UsingOperator: "<",
					Nulls:         contract.NullsFirst,
				},
			},
			wantSql: `ORDER BY "id" USING < NULLS FIRST`,
		},
		{
			name: "column order using without operator omitted",
			orders: []contract.Order{
				order.ColumnOrder{
					Column:    "id",
					Direction: contract.SortUsing,
				},
			},
			wantSql: `ORDER BY "id"`,
		},
		{
			name: "subquery order with bindings",
			orders: []contract.Order{
				order.SubQueryOrder{
					Query:     subState,
					Direction: contract.SortAsc,
					Nulls:     contract.NullsFirst,
				},
			},
			wantSql:      `ORDER BY (SELECT "id" FROM "public"."roles" WHERE "active" = $1) ASC NULLS FIRST`,
			wantBindings: []any{true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			got := g.compileOrders(mockQueryState{orders: tt.orders}, tracker)
			assert.Equal(t, tt.wantSql, got)
			assert.Equal(t, tt.wantBindings, tracker.values)
		})
	}
}

func Test_PostgresGrammar_CompileOrder_Panic(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	assert.Panics(t, func() {
		_ = g.compileOrder(unknownOrder{}, &bindingsTracker{})
	})
}
