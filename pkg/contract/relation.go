package contract

import "context"

// Relation marks any typed relation object that can be preloaded,
// strictly bound to its ParentModel.
type Relation[ParentModel any] interface {
	// GetRelationQuery returns the underlying query provider for the relation.
	GetRelationQuery() QueryStateProvider

	// EagerLoad accepts fetched parent models and hydrates them directly.
	EagerLoad(
		ctxEagerLoad context.Context,
		db DB,
		parents []ParentModel,
	) error
}

// FilterableRelation represents a relationship from ParentModel to ChildModel
// that lifts a child predicate into a correlated EXISTS predicate on
// ParentModel.
type FilterableRelation[ParentModel any, ChildModel any] interface {
	// WhereChildExists returns a correlated EXISTS predicate on ParentModel
	// requiring at least one related ChildModel matching w.
	WhereChildExists(w ModelWhere[ChildModel]) (cond ModelWhere[ParentModel])
}
