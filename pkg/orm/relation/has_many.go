package relation

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
)

// HasMany represents a 1:N relationship where the parent model has many
// child models.
type HasMany[
	ParentModel any,
	ChildModel any,
	ChildModelMutator contract.Mutator,
] struct {
	Relation[ParentModel, ChildModel, ChildModelMutator]
}

var _ contract.FilterableRelation[*any, *any] = HasMany[
	any, any, contract.Mutator,
]{}

// Where allows filtering the relation's nested query builder inline while
// preserving exact types and avoiding query filter leakage via state
// cloning.
func (r HasMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Where(
	w contract.ModelWhere[*ChildModel],
) HasMany[ParentModel, ChildModel, ChildModelMutator] {
	r.Relation = r.Relation.Where(w)
	return r
}

// Constrain allows customizing the relation's nested query builder inline.
func (r HasMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Constrain(
	callback func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator],
) HasMany[ParentModel, ChildModel, ChildModelMutator] {
	r.Relation = r.Relation.Customise(callback)
	return r
}
