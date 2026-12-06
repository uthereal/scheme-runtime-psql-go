package grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_PostgresGrammar_CompileInsert(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	baseState := mockQueryState{
		schemaName: "public",
		tableName:  "users",
	}

	tests := []struct {
		name         string
		state        mockQueryState
		values       [][]contract.ColumnValue
		wantSql      string
		wantBindings []any
	}{
		{
			name:    "empty values",
			state:   baseState,
			values:  nil,
			wantSql: "",
		},
		{
			name:    "empty inner row",
			state:   baseState,
			values:  [][]contract.ColumnValue{{}},
			wantSql: "",
		},
		{
			name:  "multiple rows",
			state: baseState,
			values: [][]contract.ColumnValue{
				{
					{Column: "email", Value: "alice@example.com"},
					{Column: "role", Value: "user"},
				},
				{
					{Column: "email", Value: "bob@example.com"},
					{Column: "role", Value: "admin"},
				},
			},
			wantSql: `INSERT INTO "public"."users" ("email", "role") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::text[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2)`,
			wantBindings: []any{
				[]string{"alice@example.com", "bob@example.com"},
				[]string{"user", "admin"},
			},
		},
		{
			name:  "non-rectangular rows",
			state: baseState,
			values: [][]contract.ColumnValue{
				{{Column: "email", Value: "alice@example.com"}},
				{
					{Column: "email", Value: "bob@example.com"},
					{Column: "role", Value: "admin"},
				},
			},
			wantSql: `INSERT INTO "public"."users" ("email", "role") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::text[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2)`,
			wantBindings: []any{
				[]string{"alice@example.com", "bob@example.com"},
				[]string{"", "admin"},
			},
		},
		{
			name:  "array column casts unnested selection",
			state: baseState,
			values: [][]contract.ColumnValue{
				{{Column: "tags", Value: "{a,b}"}},
			},
			wantSql:      `INSERT INTO "public"."users" ("tags") SELECT unnested.unnested_column_1::text[] FROM UNNEST($1::text[]) AS unnested(unnested_column_1)`,
			wantBindings: []any{[]string{"{a,b}"}},
		},
		{
			name:  "without schema name",
			state: mockQueryState{tableName: "users"},
			values: [][]contract.ColumnValue{
				{{Column: "email", Value: "a@b.com"}},
			},
			wantSql:      `INSERT INTO "users" ("email") SELECT unnested.unnested_column_1 FROM UNNEST($1::text[]) AS unnested(unnested_column_1)`,
			wantBindings: []any{[]string{"a@b.com"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileInsert(tt.state, tt.values)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileInsert_OnConflict(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	values := [][]contract.ColumnValue{
		{
			{Column: "id", Value: int64(1)},
			{Column: "email", Value: "upsert@example.com"},
		},
	}
	wantBindings := []any{[]int64{1}, []string{"upsert@example.com"}}

	tests := []struct {
		name     string
		conflict *contract.OnConflictClause
		wantSql  string
	}{
		{
			name: "on conflict none",
			conflict: &contract.OnConflictClause{
				Action: contract.OnConflictNone,
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2)`,
		},
		{
			name: "unknown action ignored",
			conflict: &contract.OnConflictClause{
				Action: contract.OnConflictAction(99),
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2)`,
		},
		{
			name: "do update",
			conflict: &contract.OnConflictClause{
				Action:          contract.OnConflictDoUpdate,
				ConflictColumns: []string{"id"},
				UpdateColumns:   []string{"email"},
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2) ON CONFLICT ("id") DO UPDATE SET "email" = EXCLUDED."email"`,
		},
		{
			name: "do nothing with target",
			conflict: &contract.OnConflictClause{
				Action:          contract.OnConflictDoNothing,
				ConflictColumns: []string{"id", "email"},
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2) ON CONFLICT ("id", "email") DO NOTHING`,
		},
		{
			name: "do nothing targetless",
			conflict: &contract.OnConflictClause{
				Action: contract.OnConflictDoNothing,
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2) ON CONFLICT DO NOTHING`,
		},
		{
			name: "do update empty update columns falls back to do nothing",
			conflict: &contract.OnConflictClause{
				Action:          contract.OnConflictDoUpdate,
				ConflictColumns: []string{"id"},
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2) ON CONFLICT ("id") DO NOTHING`,
		},
		{
			name: "do update empty conflict columns falls back to do nothing",
			conflict: &contract.OnConflictClause{
				Action:        contract.OnConflictDoUpdate,
				UpdateColumns: []string{"email"},
			},
			wantSql: `INSERT INTO "public"."users" ("id", "email") SELECT unnested.unnested_column_1, unnested.unnested_column_2 FROM UNNEST($1::bigint[], $2::text[]) AS unnested(unnested_column_1, unnested_column_2) ON CONFLICT DO NOTHING`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state := mockQueryState{
				schemaName: "public",
				tableName:  "users",
				onConflict: tt.conflict,
			}
			sql, bindings := g.CompileInsert(state, values)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileInsertReturning(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	state := mockQueryState{schemaName: "public", tableName: "users"}
	values := [][]contract.ColumnValue{
		{{Column: "email", Value: "alice@example.com"}},
	}

	tests := []struct {
		name         string
		values       [][]contract.ColumnValue
		returning    []string
		wantSql      string
		wantBindings []any
	}{
		{
			name:         "with returning columns",
			values:       values,
			returning:    []string{"id", "email"},
			wantSql:      `INSERT INTO "public"."users" ("email") SELECT unnested.unnested_column_1 FROM UNNEST($1::text[]) AS unnested(unnested_column_1) RETURNING "id", "email"`,
			wantBindings: []any{[]string{"alice@example.com"}},
		},
		{
			name:         "without returning columns",
			values:       values,
			returning:    nil,
			wantSql:      `INSERT INTO "public"."users" ("email") SELECT unnested.unnested_column_1 FROM UNNEST($1::text[]) AS unnested(unnested_column_1)`,
			wantBindings: []any{[]string{"alice@example.com"}},
		},
		{
			name:      "empty values",
			values:    nil,
			returning: []string{"id"},
			wantSql:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileInsertReturning(
				state,
				tt.values,
				tt.returning,
			)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileUpdate(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	values := []contract.ColumnValue{
		{Column: "email", Value: "new@example.com"},
	}

	tests := []struct {
		name         string
		state        mockQueryState
		values       []contract.ColumnValue
		wantSql      string
		wantBindings []any
	}{
		{
			name:         "without wheres",
			state:        mockQueryState{schemaName: "public", tableName: "users"},
			values:       values,
			wantSql:      `UPDATE "public"."users" SET "email" = $1`,
			wantBindings: []any{"new@example.com"},
		},
		{
			name: "with wheres",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				wheres: []contract.Where{
					where.BasicWhere{
						Column:   "id",
						Operator: "=",
						Value:    int64(1),
						Boolean:  "AND",
					},
				},
			},
			values:       values,
			wantSql:      `UPDATE "public"."users" SET "email" = $1 WHERE "id" = $2`,
			wantBindings: []any{"new@example.com", int64(1)},
		},
		{
			name:    "empty values",
			state:   mockQueryState{schemaName: "public", tableName: "users"},
			values:  nil,
			wantSql: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileUpdate(tt.state, tt.values)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileUpdateReturning(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	state := mockQueryState{schemaName: "public", tableName: "users"}
	values := []contract.ColumnValue{
		{Column: "email", Value: "new@example.com"},
	}

	tests := []struct {
		name         string
		values       []contract.ColumnValue
		returning    []string
		wantSql      string
		wantBindings []any
	}{
		{
			name:         "with returning columns",
			values:       values,
			returning:    []string{"id", "email"},
			wantSql:      `UPDATE "public"."users" SET "email" = $1 RETURNING "id", "email"`,
			wantBindings: []any{"new@example.com"},
		},
		{
			name:         "without returning columns",
			values:       values,
			returning:    nil,
			wantSql:      `UPDATE "public"."users" SET "email" = $1`,
			wantBindings: []any{"new@example.com"},
		},
		{
			name:      "empty values",
			values:    nil,
			returning: []string{"id"},
			wantSql:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileUpdateReturning(
				state,
				tt.values,
				tt.returning,
			)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileDelete(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()

	tests := []struct {
		name         string
		state        mockQueryState
		wantSql      string
		wantBindings []any
	}{
		{
			name:    "without wheres",
			state:   mockQueryState{schemaName: "public", tableName: "users"},
			wantSql: `DELETE FROM "public"."users"`,
		},
		{
			name: "with wheres",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				wheres: []contract.Where{
					where.BasicWhere{
						Column:   "status",
						Operator: "=",
						Value:    "suspended",
						Boolean:  "AND",
					},
				},
			},
			wantSql:      `DELETE FROM "public"."users" WHERE "status" = $1`,
			wantBindings: []any{"suspended"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileDelete(tt.state)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}

func Test_PostgresGrammar_CompileDeleteReturning(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()

	tests := []struct {
		name         string
		state        mockQueryState
		returning    []string
		wantSql      string
		wantBindings []any
	}{
		{
			name:      "returning without wheres",
			state:     mockQueryState{schemaName: "public", tableName: "users"},
			returning: []string{"id"},
			wantSql:   `DELETE FROM "public"."users" RETURNING "id"`,
		},
		{
			name: "returning with wheres",
			state: mockQueryState{
				schemaName: "public",
				tableName:  "users",
				wheres: []contract.Where{
					where.BasicWhere{
						Column:   "status",
						Operator: "=",
						Value:    "suspended",
						Boolean:  "AND",
					},
				},
			},
			returning:    []string{"id"},
			wantSql:      `DELETE FROM "public"."users" WHERE "status" = $1 RETURNING "id"`,
			wantBindings: []any{"suspended"},
		},
		{
			name:      "empty returning",
			state:     mockQueryState{schemaName: "public", tableName: "users"},
			returning: nil,
			wantSql:   `DELETE FROM "public"."users"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sql, bindings := g.CompileDeleteReturning(tt.state, tt.returning)
			assert.Equal(t, tt.wantSql, sql)
			assert.Equal(t, tt.wantBindings, bindings)
		})
	}
}
