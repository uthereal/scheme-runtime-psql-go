package orm

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/grammar"
)

func TestQueryBuilder_SelectColumn(t *testing.T) {
	t.Parallel()

	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	assert.NoError(t, ctxTimeout.Err())

	g := grammar.NewPostgresGrammar()
	base := NewQueryBuilder[testModel, testMutator](
		&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
	).Where(testSchema.Email.HasSuffix("@example.com"))

	scalar := base.SelectColumn(testSchema.ID)
	scalar.BindValue(int64(0))

	assert.Equal(t, []string{"id", "email"}, base.GetSelectedColumns())
	assert.Equal(t, []string{"id"}, scalar.GetSelectedColumns())

	inQB := NewQueryBuilder[testModel, testMutator](
		&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
	).Where(testSchema.ID.InQuery(scalar))
	inSQL, inArgs := g.CompileSelect(inQB)
	assert.Equal(
		t,
		`SELECT "id", "email" FROM "public"."users" `+
			`WHERE "id" IN (SELECT "id" FROM "public"."users" `+
			`WHERE "email" LIKE $1)`,
		inSQL,
	)
	assert.Equal(t, []any{"%@example.com"}, inArgs)

	notInQB := NewQueryBuilder[testModel, testMutator](
		&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
	).Where(testSchema.ID.NotInQuery(scalar))
	notInSQL, notInArgs := g.CompileSelect(notInQB)
	assert.Equal(
		t,
		`SELECT "id", "email" FROM "public"."users" `+
			`WHERE "id" NOT IN (SELECT "id" FROM "public"."users" `+
			`WHERE "email" LIKE $1)`,
		notInSQL,
	)
	assert.Equal(t, []any{"%@example.com"}, notInArgs)
}
