package grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_PostgresGrammar_CompileHavings(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()

	tests := []struct {
		name         string
		havings      []contract.Where
		wantSql      string
		wantBindings []any
	}{
		{
			name:    "empty havings",
			havings: nil,
			wantSql: "",
		},
		{
			name: "standard havings",
			havings: []contract.Where{
				where.BasicWhere{
					Column:   "sum(amount)",
					Operator: ">",
					Value:    100,
					Boolean:  "AND",
				},
			},
			wantSql:      `HAVING "sum(amount)" > $1`,
			wantBindings: []any{100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			got := g.compileHavings(
				mockQueryState{havings: tt.havings},
				tracker,
			)
			assert.Equal(t, tt.wantSql, got)
			assert.Equal(t, tt.wantBindings, tracker.values)
		})
	}
}

func Test_PostgresGrammar_CompileWheresRaw_EdgeCases(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()

	tests := []struct {
		name         string
		wheres       []contract.Where
		wantSql      string
		wantBindings []any
	}{
		{
			name: "empty boolean defaults to AND",
			wheres: []contract.Where{
				where.BasicWhere{Column: "a", Operator: "=", Value: 1},
				where.BasicWhere{Column: "b", Operator: "=", Value: 2},
			},
			wantSql:      `"a" = $1 AND "b" = $2`,
			wantBindings: []any{1, 2},
		},
		{
			name: "nil nested, exists, and subquery wheres skipped",
			wheres: []contract.Where{
				where.NestedWhere{Query: nil},
				where.NestedWhere{Query: mockQueryState{}},
				where.ExistsWhere{Query: nil},
				where.SubQueryWhere{Column: "id", Operator: "=", Query: nil},
			},
			wantSql: "",
		},
		{
			name: "raw where ignores excess bindings",
			wheres: []contract.Where{
				where.RawWhere{
					Sql:      "id = ?",
					Bindings: []any{10, "extra"},
					Boolean:  contract.BoolAnd,
				},
			},
			wantSql:      "id = $1",
			wantBindings: []any{10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			got := g.compileWheresRaw(tt.wheres, tracker)
			assert.Equal(t, tt.wantSql, got)
			assert.Equal(t, tt.wantBindings, tracker.values)
		})
	}
}

func Test_PostgresGrammar_CompileWheresRaw_Panic(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	assert.Panics(t, func() {
		_ = g.compileWheresRaw(
			[]contract.Where{unknownWhere{}},
			&bindingsTracker{},
		)
	})
	assert.Panics(t, func() {
		_ = g.compileWheresRaw(
			[]contract.Where{
				where.BasicWhere{
					Column:   "id",
					Operator: "=",
					Value:    1,
					Boolean:  contract.BooleanOperator("OR 1=1; --"),
				},
			},
			&bindingsTracker{},
		)
	})
}

func Test_PostgresGrammar_CompileNullWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	tests := []struct {
		name string
		w    where.NullWhere
		want string
	}{
		{
			name: "is null",
			w:    where.NullWhere{Column: "deleted_at", Not: false},
			want: `"deleted_at" IS NULL`,
		},
		{
			name: "is not null",
			w:    where.NullWhere{Column: "deleted_at", Not: true},
			want: `"deleted_at" IS NOT NULL`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, g.compileNullWhere(tt.w))
		})
	}
}

func Test_PostgresGrammar_CompileInWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	tests := []struct {
		name         string
		w            where.InWhere
		wantSql      string
		wantBindings []any
	}{
		{
			name:    "empty in",
			w:       where.InWhere{Column: "id", Not: false},
			wantSql: "1 = 0",
		},
		{
			name:    "empty not in",
			w:       where.InWhere{Column: "id", Not: true},
			wantSql: "1 = 1",
		},
		{
			name:         "non-empty not in",
			w:            where.InWhere{Column: "role", Values: []any{"admin"}, Not: true},
			wantSql:      `"role" NOT IN ($1)`,
			wantBindings: []any{"admin"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			assert.Equal(t, tt.wantSql, g.compileInWhere(tt.w, tracker))
			assert.Equal(t, tt.wantBindings, tracker.values)
		})
	}
}

func Test_PostgresGrammar_CompileBetweenWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	tests := []struct {
		name    string
		not     bool
		wantSql string
	}{
		{name: "between", not: false, wantSql: `"age" BETWEEN $1 AND $2`},
		{name: "not between", not: true, wantSql: `"age" NOT BETWEEN $1 AND $2`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			w := where.BetweenWhere{Column: "age", Min: 18, Max: 30, Not: tt.not}
			assert.Equal(t, tt.wantSql, g.compileBetweenWhere(w, tracker))
			assert.Equal(t, []any{18, 30}, tracker.values)
		})
	}
}

func Test_PostgresGrammar_CompileNestedWhere_IsNegated(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	tracker := &bindingsTracker{}
	subQuery := mockQueryState{
		wheres: []contract.Where{
			where.BasicWhere{
				Column:   "status",
				Operator: "=",
				Value:    "active",
				Boolean:  "AND",
			},
		},
	}
	w := where.NestedWhere{Query: subQuery, Not: true, Boolean: "AND"}
	assert.Equal(t, `NOT ("status" = $1)`, g.compileNestedWhere(w, tracker))
	assert.Equal(t, []any{"active"}, tracker.values)
}

func Test_PostgresGrammar_CompileRawWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	tracker := &bindingsTracker{}
	w := where.RawWhere{
		Sql:      "id > ? AND name = ?",
		Bindings: []any{10, "alice"},
		Boolean:  "AND",
	}
	assert.Equal(t, "id > $1 AND name = $2", g.compileRawWhere(w, tracker))
	assert.Equal(t, []any{10, "alice"}, tracker.values)
}

func Test_PostgresGrammar_CompileColumnWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	w := where.ColumnWhere{
		First:    "updated_at",
		Operator: ">",
		Second:   "created_at",
		Boolean:  "AND",
	}
	assert.Equal(t, `"updated_at" > "created_at"`, g.compileColumnWhere(w))
}

func Test_PostgresGrammar_CompileDateWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	tests := []struct {
		name    string
		typ     string
		val     any
		wantSql string
	}{
		{name: "date", typ: "date", val: "2026-08-08", wantSql: `"created_at"::date = $1`},
		{name: "year", typ: "year", val: 2026, wantSql: `EXTRACT(YEAR FROM "created_at") = $1`},
		{name: "month", typ: "month", val: 8, wantSql: `EXTRACT(MONTH FROM "created_at") = $1`},
		{name: "day", typ: "day", val: 8, wantSql: `EXTRACT(DAY FROM "created_at") = $1`},
		{name: "time", typ: "time", val: "12:34:56", wantSql: `"created_at"::time = $1`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			w := where.DateWhere{
				Column:   "created_at",
				Operator: "=",
				Value:    tt.val,
				Type:     tt.typ,
				Boolean:  "AND",
			}
			assert.Equal(t, tt.wantSql, g.compileDateWhere(w, tracker))
			assert.Equal(t, []any{tt.val}, tracker.values)
		})
	}

	t.Run("unknown type panics", func(t *testing.T) {
		t.Parallel()

		w := where.DateWhere{
			Column:   "created_at",
			Operator: "=",
			Value:    "foo",
			Type:     "unknown",
			Boolean:  "AND",
		}
		assert.Panics(t, func() {
			_ = g.compileDateWhere(w, &bindingsTracker{})
		})
	})
}

func Test_PostgresGrammar_CompileExistsWhere(t *testing.T) {
	t.Parallel()

	g := NewPostgresGrammar()
	subQuery := mockQueryState{
		schemaName: "public",
		tableName:  "roles",
		columns:    []string{"1"},
	}

	tests := []struct {
		name    string
		not     bool
		wantSql string
	}{
		{
			name:    "exists",
			not:     false,
			wantSql: `EXISTS (SELECT "1" FROM "public"."roles")`,
		},
		{
			name:    "not exists",
			not:     true,
			wantSql: `NOT EXISTS (SELECT "1" FROM "public"."roles")`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tracker := &bindingsTracker{}
			w := where.ExistsWhere{Query: subQuery, Not: tt.not, Boolean: "AND"}
			assert.Equal(t, tt.wantSql, g.compileExistsWhere(w, tracker))
			assert.Empty(t, tracker.values)
		})
	}
}
