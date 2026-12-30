package relation

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
)

// HasOne represents a 1:1 relationship where the parent model owns the child
// model.
type HasOne[
	ParentModel any,
	ChildModel any,
	ChildModelMutator contract.Mutator,
] struct {
	Relation[ParentModel, ChildModel, ChildModelMutator]
}

var _ contract.FilterableRelation[*any, *any] = HasOne[
	any, any, contract.Mutator,
]{}

// Where allows filtering the relation's nested query builder inline while
// preserving exact types and avoiding query filter leakage via state
// cloning.
func (r HasOne[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Where(
	w contract.ModelWhere[*ChildModel],
) HasOne[ParentModel, ChildModel, ChildModelMutator] {
	r.Relation = r.Relation.Where(w)
	return r
}

// Constrain allows customizing the relation's nested query builder inline.
func (r HasOne[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Constrain(
	callback func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator],
) HasOne[ParentModel, ChildModel, ChildModelMutator] {
	r.Relation = r.Relation.Customise(callback)
	return r
}
