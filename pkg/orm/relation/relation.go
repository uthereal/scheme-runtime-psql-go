// Package relation defines the concrete, strongly-typed relationship types
// used to declare relationship structures and compile nested sub-queries.
package relation

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// Relation is the base concrete generic type representing any database
// relationship.
type Relation[
	ParentModel any,
	ChildModel any,
	ChildModelMutator contract.Mutator,
] struct {
	// QueryBuilder is an optional preconfigured child query builder.
	QueryBuilder *orm.QueryBuilder[ChildModel, ChildModelMutator]
	// LocalKeyColumns lists the parent table's local key columns paired
	// positionally with ForeignKeyColumns.
	LocalKeyColumns []contract.Column[*ParentModel]
	// ForeignKeyColumns lists the child table's foreign key columns.
	ForeignKeyColumns []contract.Column[*ChildModel]
	// ChildQueryFactory constructs a child QueryBuilder bound to db.
	ChildQueryFactory func(
		db contract.DB,
	) *orm.QueryBuilder[ChildModel, ChildModelMutator]
	// LocalKeyExtractor extracts the local key from a parent model.
	LocalKeyExtractor func(parent *ParentModel) any
	// ForeignKeyExtractor extracts the foreign key from a child model.
	ForeignKeyExtractor func(child *ChildModel) any
	// Hydrator assigns loaded child models onto a parent model.
	Hydrator func(parent *ParentModel, children []ChildModel)
	// Customizers holds query builder customizers applied before loading.
	Customizers []func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator]
}

// Customise appends a query customizer to the relationship.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Customise(
	customizer func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator],
) Relation[ParentModel, ChildModel, ChildModelMutator] {
	if customizer == nil {
		return r
	}

	r.Customizers = append(slices.Clone(r.Customizers), customizer)
	return r
}

// Where appends a ChildModel-bound filter to a cloned copy of the relation.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Where(
	w contract.ModelWhere[*ChildModel],
) Relation[ParentModel, ChildModel, ChildModelMutator] {
	return r.Customise(func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator] {
		return qb.Where(w)
	})
}

// Exists returns a correlated EXISTS predicate on ParentModel.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Exists() contract.ModelWhere[*ParentModel] {
	return where.Bind[*ParentModel](where.ExistsWhere{
		Query:   r.buildCorrelatedState(nil, false, false),
		Not:     false,
		Boolean: contract.BoolAnd,
	})
}

// NotExists returns a correlated NOT EXISTS predicate on ParentModel.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) NotExists() contract.ModelWhere[*ParentModel] {
	return where.Bind[*ParentModel](where.ExistsWhere{
		Query:   r.buildCorrelatedState(nil, false, false),
		Not:     true,
		Boolean: contract.BoolAnd,
	})
}

// WhereChildExists returns a correlated EXISTS predicate on ParentModel
// requiring at least one related ChildModel matching w.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) WhereChildExists(
	w contract.ModelWhere[*ChildModel],
) contract.ModelWhere[*ParentModel] {
	return r.Where(w).Exists()
}

// Order returns a correlated scalar subquery ORDER BY clause on ParentModel
// sorting by col on ChildModel in direction dir.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Order(
	col contract.Column[*ChildModel],
	dir contract.SortDirection,
) contract.ModelOrder[*ParentModel] {
	return order.Bind[*ParentModel](order.SubQueryOrder{
		Query: r.buildCorrelatedState(
			[]relationCol{col}, true, true,
		),
		Direction: dir,
	})
}

// OrderFunc returns an orm.OrderFunc[*ParentModel] sorting by col on
// ChildModel.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) OrderFunc(
	col contract.Column[*ChildModel],
) orm.OrderFunc[*ParentModel] {
	return func(dir orm.SortDirection) contract.ModelOrder[*ParentModel] {
		return r.Order(col, dir)
	}
}

// buildCorrelatedState delegates correlated subquery assembly to the
// non-generic relation core.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) buildCorrelatedState(
	selectCols []relationCol,
	includeOrders bool,
	forceLimitOne bool,
) contract.QueryStateProvider {
	qb := r.resolveQuery(nil)
	if qb == nil {
		return nil
	}

	localCols := make([]relationCol, len(r.LocalKeyColumns))
	for i, col := range r.LocalKeyColumns {
		localCols[i] = col
	}

	foreignCols := make([]relationCol, len(r.ForeignKeyColumns))
	for i, col := range r.ForeignKeyColumns {
		foreignCols[i] = col
	}

	return buildCorrelatedStateCore(
		qb, localCols, foreignCols, selectCols, includeOrders, forceLimitOne,
	)
}

// resolveQuery builds a cloned child QueryBuilder and applies customizers.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) resolveQuery(
	db contract.DB,
) *orm.QueryBuilder[ChildModel, ChildModelMutator] {
	var qb *orm.QueryBuilder[ChildModel, ChildModelMutator]
	switch {
	case r.ChildQueryFactory != nil:
		rawQb := r.ChildQueryFactory(db)
		if rawQb == nil {
			return nil
		}
		qb = rawQb.Clone()
	case r.QueryBuilder != nil:
		qb = r.QueryBuilder.Clone()
		if db != nil {
			qb.SetDB(db)
		}
	default:
		return nil
	}

	for _, customizer := range r.Customizers {
		if customizer == nil {
			continue
		}

		qb = customizer(qb)
	}

	return qb
}

// GetRelationQuery returns the underlying child sub-query state provider.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) GetRelationQuery() contract.QueryStateProvider {
	qb := r.resolveQuery(nil)
	if qb == nil {
		return nil
	}

	return qb
}

// EagerLoad loads relation records and assigns them to parents.
func (r Relation[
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
	case r.ForeignKeyExtractor == nil:
		return errors.New("relation has no foreign key extractor")
	case r.Hydrator == nil:
		return errors.New("relation has no hydrator")
	case len(r.ForeignKeyColumns) == 0:
		return errors.New("relation has no foreign key columns defined")
	}

	qb := r.resolveQuery(db)
	if qb == nil {
		return errors.New("relation has no query builder or factory")
	}

	localKeys := collectParentKeys(len(parents), func(i int) any {
		return r.LocalKeyExtractor(&parents[i])
	})
	if len(localKeys) == 0 {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}

		return nil
	}

	foreignColNames := make([]string, len(r.ForeignKeyColumns))
	for i, col := range r.ForeignKeyColumns {
		foreignColNames[i] = col.ColumnName()
	}

	filter, ok := buildRelationKeyFilter(foreignColNames, localKeys)
	if !ok {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}

		return nil
	}

	qb.Where(where.Bind[*ChildModel](filter))

	children, err := qb.Get(ctx)
	if err != nil {
		return fmt.Errorf("failed executing relation query -> %w", err)
	}

	mapParentKeyToChildren := make(map[any][]ChildModel, len(children))
	for i := range children {
		key := toComparableKey(r.ForeignKeyExtractor(&children[i]))
		if key == nil {
			continue
		}

		mapParentKeyToChildren[key] = append(
			mapParentKeyToChildren[key],
			children[i],
		)
	}

	for i := range parents {
		key := toComparableKey(r.LocalKeyExtractor(&parents[i]))
		if key == nil {
			r.Hydrator(&parents[i], nil)
			continue
		}

		r.Hydrator(&parents[i], mapParentKeyToChildren[key])
	}

	return nil
}
