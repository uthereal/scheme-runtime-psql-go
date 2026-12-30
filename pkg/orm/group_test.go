package orm

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/grammar"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func TestGroup_AndOrNot(t *testing.T) {
	t.Parallel()

	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	assert.NoError(t, ctxTimeout.Err())

	g := grammar.NewPostgresGrammar()

	tests := []struct {
		name     string
		conds    []contract.ModelWhere[*testModel]
		wantSQL  string
		wantArgs []any
	}{
		{
			name:    "empty Or and Not nil are ignored",
			conds:   []contract.ModelWhere[*testModel]{Or[*testModel](), Not[*testModel](nil)},
			wantSQL: `SELECT "id", "email" FROM "public"."users"`,
		},
		{
			name: "single Or unwraps without extra parens",
			conds: []contract.ModelWhere[*testModel]{
				Or(nil, testSchema.ID.Eq(1), where.Bind[*testModel](nil)),
			},
			wantSQL:  `SELECT "id", "email" FROM "public"."users" WHERE "id" = $1`,
			wantArgs: []any{int64(1)},
		},
		{
			name: "Where combined with Or preserves precedence",
			conds: []contract.ModelWhere[*testModel]{
				testSchema.Age.IsNotNull(),
				Or(
					testSchema.Email.Eq("a@example.com"),
					testSchema.Email.Eq("b@example.com"),
				),
			},
			wantSQL: `SELECT "id", "email" FROM "public"."users" ` +
				`WHERE "age" IS NOT NULL AND ("email" = $1 OR "email" = $2)`,
			wantArgs: []any{"a@example.com", "b@example.com"},
		},
		{
			name: "nested Or of And groups and Not",
			conds: []contract.ModelWhere[*testModel]{
				Or(
					And(testSchema.ID.Gt(10), testSchema.Age.Lt(30)),
					Not(testSchema.Email.Eq("blocked@example.com")),
				),
			},
			wantSQL: `SELECT "id", "email" FROM "public"."users" ` +
				`WHERE (("id" > $1 AND "age" < $2) OR NOT ("email" = $3))`,
			wantArgs: []any{int64(10), 30, "blocked@example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			qb := NewQueryBuilder[testModel, testMutator](
				&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
			)
			for _, cond := range tt.conds {
				qb.Where(cond)
			}

			gotSQL, gotArgs := g.CompileSelect(qb)
			assert.Equal(t, tt.wantSQL, gotSQL)
			assert.Equal(t, tt.wantArgs, gotArgs)
		})
	}
}

func TestWhereGroupState_ProviderMethods(t *testing.T) {
	t.Parallel()

	state := whereGroupState{}
	assert.Empty(t, state.GetSchemaName())
	assert.Empty(t, state.GetTableName())
	assert.Nil(t, state.GetDefaultColumns())
	assert.Nil(t, state.GetSelectedColumns())
	assert.False(t, state.IsDistinct())
	assert.Nil(t, state.GetAggregate())
	assert.Nil(t, state.GetWheres())
	assert.Nil(t, state.GetOrders())
	assert.Nil(t, state.GetGroups())
	assert.Nil(t, state.GetHavings())
	lim, hasLim := state.GetLimit()
	assert.Zero(t, lim)
	assert.False(t, hasLim)
	off, hasOff := state.GetOffset()
	assert.Zero(t, off)
	assert.False(t, hasOff)
	cast, typed, isArr := state.GetColumnCastAndTypedSlice("id", []any{1})
	assert.Empty(t, cast)
	assert.Equal(t, []any{1}, typed)
	assert.False(t, isArr)
	assert.Nil(t, state.GetOnConflict())
}
