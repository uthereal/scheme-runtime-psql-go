package grammar

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_PostgresGrammar_CompileSelect(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	limit := uint64(5)
	offset := uint64(10)
	subState := mockQueryState{
		schemaName: "public",
		tableName:  "roles",
		columns:    []string{"id"},
	}
	nestedState := mockQueryState{
		wheres: []contract.Where{
			where.BasicWhere{
				Column:   "status",
				Operator: "=",
				Value:    "active",
				Boolean:  "AND",
			},
		},
	}

	tests := []struct {
		name         string
		state        mockQueryState
		wantSql      string
		wantBindings []any
	}{
		{
			name: "basic select",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"id", "email"},
			},
			wantSql: `SELECT "id", "email" FROM "public"."users"`,
		},
		{
			name: "without schema",
			state: mockQueryState{
				tableName: "users",
				columns:   []string{"id"},
			},
			wantSql: `SELECT "id" FROM "users"`,
		},
		{
			name: "with table alias",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "categories",
				tableAlias: "__scheme_rel",
				columns:    []string{"__scheme_rel.name"},
			},
			wantSql: `SELECT "__scheme_rel"."name" FROM "public"."categories" AS "__scheme_rel"`,
		},
		{
			name: "with wheres",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"*"},
				wheres: []contract.Where{
					where.BasicWhere{
						Column:   "id",
						Operator: ">",
						Value:    int64(10),
						Boolean:  "AND",
					},
					where.NullWhere{
						Column:  "deleted_at",
						Boolean: "AND",
					},
					where.InWhere{
						Column:  "role",
						Values:  []any{"admin", "editor"},
						Boolean: "OR",
					},
				},
			},
			wantSql:      `SELECT * FROM "public"."users" WHERE "id" > $1 AND "deleted_at" IS NULL OR "role" IN ($2, $3)`,
			wantBindings: []any{int64(10), "admin", "editor"},
		},
		{
			name: "with ordering and pagination",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"id"},
				orders: []contract.Order{
					order.ColumnOrder{
						Column:    "created_at",
						Direction: contract.SortDesc,
						Nulls:     contract.NullsLast,
					},
				},
				limit:  &limit,
				offset: &offset,
			},
			wantSql: `SELECT "id" FROM "public"."users" ORDER BY "created_at" DESC NULLS LAST LIMIT 5 OFFSET 10`,
		},
		{
			name: "regular aggregate",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				aggregate: &contract.AggregateState{
					Function: contract.AggCount,
					Column:   "id",
				},
			},
			wantSql: `SELECT COUNT("id") AS aggregate FROM "public"."users"`,
		},
		{
			name: "distinct aggregate",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				distinct:   true,
				aggregate: &contract.AggregateState{
					Function: contract.AggCount,
					Column:   "id",
				},
			},
			wantSql: `SELECT COUNT(DISTINCT "id") AS aggregate FROM "public"."users"`,
		},
		{
			name: "distinct columns",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"id", "email"},
				distinct:   true,
			},
			wantSql: `SELECT DISTINCT "id", "email" FROM "public"."users"`,
		},
		{
			name: "distinct star",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				distinct:   true,
			},
			wantSql: `SELECT DISTINCT * FROM "public"."users"`,
		},
		{
			name: "all order types",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"id"},
				orders: []contract.Order{
					order.ColumnOrder{
						Column:    "created_at",
						Direction: contract.SortDesc,
						Nulls:     contract.NullsLast,
					},
					order.SubQueryOrder{
						Query:     subState,
						Direction: contract.SortAsc,
						Nulls:     contract.NullsFirst,
					},
					order.RawOrder{
						Sql:       "random()",
						Direction: contract.SortAsc,
					},
				},
			},
			wantSql: `SELECT "id" FROM "public"."users" ORDER BY "created_at" DESC NULLS LAST, (SELECT "id" FROM "public"."roles") ASC NULLS FIRST, random() ASC`,
		},
		{
			name: "all 11 where types",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"*"},
				wheres: []contract.Where{
					where.BasicWhere{
						Column:   "id",
						Operator: ">",
						Value:    10,
						Boolean:  "AND",
					},
					where.NullWhere{
						Column:  "deleted_at",
						Boolean: "AND",
					},
					where.InWhere{
						Column:  "role",
						Values:  []any{"admin"},
						Boolean: "AND",
					},
					where.BetweenWhere{
						Column:  "age",
						Min:     18,
						Max:     30,
						Boolean: "AND",
					},
					where.NestedWhere{
						Query:   nestedState,
						Boolean: "AND",
					},
					where.RawWhere{
						Sql:      "status = ?",
						Bindings: []any{"active"},
						Boolean:  "AND",
					},
					where.ColumnWhere{
						First:    "updated_at",
						Operator: ">",
						Second:   "created_at",
						Boolean:  "AND",
					},
					where.DateWhere{
						Column:   "created_at",
						Operator: "=",
						Value:    "2026-08-08",
						Type:     "date",
						Boolean:  "AND",
					},
					where.ExistsWhere{
						Query:   subState,
						Boolean: "AND",
					},
					where.SubQueryWhere{
						Column:   "role_id",
						Operator: "=",
						Query:    subState,
						Boolean:  "AND",
					},
					where.JsonWhere{
						Column:   "metadata",
						Key:      "preferences.theme",
						Operator: "=",
						Value:    "dark",
						Boolean:  "AND",
					},
				},
			},
			wantSql: `SELECT * FROM "public"."users" WHERE "id" > $1 AND "deleted_at" IS NULL AND "role" IN ($2) AND "age" BETWEEN $3 AND $4 AND ("status" = $5) AND status = $6 AND "updated_at" > "created_at" AND "created_at"::date = $7 AND EXISTS (SELECT "id" FROM "public"."roles") AND "role_id" = (SELECT "id" FROM "public"."roles") AND "metadata" ->> $8 = $9`,
			wantBindings: []any{
				10, "admin", 18, 30, "active",
				"active", "2026-08-08", "preferences.theme", "dark",
			},
		},
		{
			name: "with groups",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"role", "status"},
				groups:     []string{"role", "status"},
			},
			wantSql: `SELECT "role", "status" FROM "public"."users" GROUP BY "role", "status"`,
		},
		{
			name: "subquery with params",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"*"},
				wheres: []contract.Where{
					where.BasicWhere{
						Column:   "status",
						Operator: "=",
						Value:    "active",
						Boolean:  "AND",
					},
					where.SubQueryWhere{
						Column:   "role_id",
						Operator: "=",
						Query: mockQueryState{
							schemaName: "public",
							tableName:  "roles",
							columns:    []string{"id"},
							wheres: []contract.Where{
								where.BasicWhere{
									Column:   "name",
									Operator: "=",
									Value:    "admin",
									Boolean:  "AND",
								},
							},
						},
						Boolean: "AND",
					},
				},
			},
			wantSql:      `SELECT * FROM "public"."users" WHERE "status" = $1 AND "role_id" = (SELECT "id" FROM "public"."roles" WHERE "name" = $2)`,
			wantBindings: []any{"active", "admin"},
		},
		{
			name: "nil wheres ignored",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				columns:    []string{"*"},
				wheres: []contract.Where{
					nil,
					where.BasicWhere{
						Column:   "status",
						Operator: "=",
						Value:    "active",
						Boolean:  "AND",
					},
					nil,
				},
			},
			wantSql:      `SELECT * FROM "public"."users" WHERE "status" = $1`,
			wantBindings: []any{"active"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileSelect(tt.state)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileAggregate_Panic(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	state := mockQueryState{
		schemaName: "public",
		tableName:  "users",
		aggregate: &contract.AggregateState{
			Function: contract.AggregateFunction("DROP TABLE users"),
			Column:   "id",
		},
	}
	assert.Panics(t, func() {
		_, _ = g.CompileSelect(state)
	})
}

func Test_PostgresGrammar_Compile_ConcurrencyAndSafety(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	const goroutines = 20
	const iterations = 10

	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range iterations {
				stateSelect := mockQueryState{
					schemaName: "public",
					tableName:  "users",
					columns:    []string{"id"},
					wheres: []contract.Where{
						where.BasicWhere{
							Column:   "status",
							Operator: "=",
							Value:    "active",
							Boolean:  "AND",
						},
					},
				}
				sql, bindingsSel := g.CompileSelect(stateSelect)
				assert.Equal(
					t,
					`SELECT "id" FROM "public"."users" WHERE "status" = $1`,
					sql,
				)
				assert.Equal(t, []any{"active"}, bindingsSel)
			}
		})
	}

	wg.Wait()
}
