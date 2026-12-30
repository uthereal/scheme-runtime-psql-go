package relation

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_HasMany_WhereAndConstrain(t *testing.T) {
	t.Parallel()

	r := HasMany[relParent, relChild, relMutator]{
		Relation: Relation[relParent, relChild, relMutator]{
			ChildQueryFactory: newChildQB,
		},
	}
	dummyFilter := where.Bind[*relChild](
		where.BasicWhere{Column: "dummy"},
	)
	filtered := r.Where(dummyFilter).Constrain(func(
		qb *orm.QueryBuilder[relChild, relMutator],
	) *orm.QueryBuilder[relChild, relMutator] {
		return qb.Limit(5)
	})

	assert.Empty(t, r.Customizers)
	assert.Len(t, filtered.Customizers, 2)
	assert.NotNil(t, filtered.Exists())
	assert.NotNil(t, filtered.NotExists())
}
