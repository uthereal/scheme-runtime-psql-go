package relation

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// BelongsToMany represents an N:N relationship linked via a pivot table.
type BelongsToMany[
	ParentModel any,
	ChildModel any,
	ChildModelMutator contract.Mutator,
] struct {
	// PivotSchema is the optional schema name of the pivot table.
	PivotSchema string
	// PivotTable is the pivot table name (optionally schema-qualified).
	PivotTable string
	// PivotForeignKeyToParent is the pivot column referencing the parent.
	PivotForeignKeyToParent string
	// PivotForeignKeyToChild is the pivot column referencing the child.
	PivotForeignKeyToChild string
	// LocalKeyColumn is the parent table column matched against pivot.
	LocalKeyColumn contract.Column[*ParentModel]
	// ChildForeignKeyColumn is the child table column matched against pivot.
	ChildForeignKeyColumn contract.Column[*ChildModel]
	// ChildQueryFactory constructs a child QueryBuilder bound to db.
	ChildQueryFactory func(
		db contract.DB,
	) *orm.QueryBuilder[ChildModel, ChildModelMutator]
	// LocalKeyExtractor extracts the local key from a parent model.
	LocalKeyExtractor func(parent *ParentModel) any
	// ChildKeyExtractor extracts the key from a loaded child model.
	ChildKeyExtractor func(child *ChildModel) any
	// Hydrator assigns loaded child models onto a parent model.
	Hydrator func(parent *ParentModel, children []ChildModel)
	// Customizers holds query builder customizers applied before loading.
	Customizers []func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator]
}

var _ contract.FilterableRelation[*any, *any] = BelongsToMany[
	any, any, contract.Mutator,
]{}

// Customise appends a query customizer to the relationship.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Customise(
	customizer func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator],
) BelongsToMany[ParentModel, ChildModel, ChildModelMutator] {
	if customizer == nil {
		return r
	}

	r.Customizers = append(slices.Clone(r.Customizers), customizer)
	return r
}

// Where allows filtering the relation's nested query builder inline while
// preserving exact types and avoiding query filter leakage via state
// cloning.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Where(
	w contract.ModelWhere[*ChildModel],
) BelongsToMany[ParentModel, ChildModel, ChildModelMutator] {
	return r.Customise(func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator] {
		return qb.Where(w)
	})
}

// Exists returns a correlated EXISTS predicate on ParentModel traversing the
// pivot and child tables.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Exists() contract.ModelWhere[*ParentModel] {
	return where.Bind[*ParentModel](where.ExistsWhere{
		Query:   r.buildExistsQuery(),
		Not:     false,
		Boolean: contract.BoolAnd,
	})
}

// NotExists returns a correlated NOT EXISTS predicate on ParentModel
// traversing the pivot and child tables.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) NotExists() contract.ModelWhere[*ParentModel] {
	return where.Bind[*ParentModel](where.ExistsWhere{
		Query:   r.buildExistsQuery(),
		Not:     true,
		Boolean: contract.BoolAnd,
	})
}

// WhereChildExists returns a correlated EXISTS predicate on ParentModel
// requiring at least one related ChildModel matching w.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) WhereChildExists(
	w contract.ModelWhere[*ChildModel],
) contract.ModelWhere[*ParentModel] {
	return r.Where(w).Exists()
}

// Constrain allows customizing the relation's nested query builder inline.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Constrain(
	callback func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator],
) BelongsToMany[ParentModel, ChildModel, ChildModelMutator] {
	return r.Customise(callback)
}

// resolveChildQuery builds a cloned child QueryBuilder with customizers.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) resolveChildQuery(
	db contract.DB,
) *orm.QueryBuilder[ChildModel, ChildModelMutator] {
	if r.ChildQueryFactory == nil {
		return nil
	}

	rawQb := r.ChildQueryFactory(db)
	if rawQb == nil {
		return nil
	}

	qb := rawQb.Clone()
	for _, customizer := range r.Customizers {
		if customizer == nil {
			continue
		}

		qb = customizer(qb)
	}

	return qb
}

// GetRelationQuery returns the underlying child sub-query state provider.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) GetRelationQuery() contract.QueryStateProvider {
	qb := r.resolveChildQuery(nil)
	if qb == nil {
		return nil
	}

	return qb
}

// buildExistsQuery delegates correlated child+pivot query assembly to the
// non-generic relation core.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) buildExistsQuery() contract.QueryStateProvider {
	qb := r.resolveChildQuery(nil)
	if qb == nil {
		return nil
	}

	return buildPivotExistsCore(
		qb,
		r.LocalKeyColumn,
		r.ChildForeignKeyColumn,
		r.PivotSchema,
		r.PivotTable,
		r.PivotForeignKeyToParent,
		r.PivotForeignKeyToChild,
	)
}

// EagerLoad loads relation records via pivot table and assigns them to parents.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) EagerLoad(
	ctx context.Context,
	db contract.DB,
	parents []ParentModel,
) error {
	if len(parents) == 0 {
		return nil
	}

	switch {
	case r.LocalKeyExtractor == nil:
		return errors.New("relation has no local key extractor")
	case r.ChildQueryFactory == nil:
		return errors.New("relation has no child query factory")
	case r.ChildForeignKeyColumn == nil:
		return errors.New("relation has no child foreign key column")
	case r.ChildKeyExtractor == nil:
		return errors.New("relation has no child key extractor")
	case r.Hydrator == nil:
		return errors.New("relation has no hydrator")
	case r.PivotTable == "":
		return errors.New("relation has no pivot table defined")
	case r.PivotForeignKeyToParent == "":
		return errors.New("relation has no pivot parent foreign key defined")
	case r.PivotForeignKeyToChild == "":
		return errors.New("relation has no pivot child foreign key defined")
	}

	localKeys := collectNormalizedParentKeys(len(parents), func(i int) any {
		return r.LocalKeyExtractor(&parents[i])
	})
	if len(localKeys) == 0 {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}

		return nil
	}

	mapParentKeyToChildKeys, childKeys, err := queryPivotLinks(
		ctx,
		db,
		r.PivotSchema,
		r.PivotTable,
		r.PivotForeignKeyToParent,
		r.PivotForeignKeyToChild,
		localKeys,
	)
	if err != nil {
		return err
	}

	if len(childKeys) == 0 {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}

		return nil
	}

	qb := r.resolveChildQuery(db)
	if qb == nil {
		return errors.New("relation child query factory returned nil")
	}

	qb.Where(where.Bind[*ChildModel](where.InWhere{
		Column:  r.ChildForeignKeyColumn.ColumnName(),
		Values:  childKeys,
		Boolean: contract.BoolAnd,
	}))

	children, err := qb.Get(ctx)
	if err != nil {
		return fmt.Errorf("failed querying relation children -> %w", err)
	}

	mapChildKeyToChild := make(map[any]ChildModel, len(children))
	for i := range children {
		cKey := normalizeKey(r.ChildKeyExtractor(&children[i]))
		if cKey == nil {
			continue
		}

		mapChildKeyToChild[cKey] = children[i]
	}

	for i := range parents {
		pKey := normalizeKey(r.LocalKeyExtractor(&parents[i]))
		cKeys := mapParentKeyToChildKeys[pKey]
		parentChildren := make([]ChildModel, 0, len(cKeys))
		for _, cKey := range cKeys {
			child, exists := mapChildKeyToChild[cKey]
			if exists {
				parentChildren = append(parentChildren, child)
			}
		}

		r.Hydrator(&parents[i], parentChildren)
	}

	return nil
}
