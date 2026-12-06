// Package relation defines the concrete, strongly-typed relationship types
// used to declare relationship structures and compile nested sub-queries.
package relation

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// nestedQueryState provides a minimal QueryStateProvider implementation
// for compiling nested relationship conditions.
type nestedQueryState struct {
	// wheres holds the nested WHERE conditions.
	wheres []contract.Where
}

// Relation is the base concrete generic type representing any database
// relationship.
type Relation[
	ParentModel any,
	ChildModel any,
	ChildModelMutator contract.Mutator,
] struct {
	// QueryBuilder is an optional preconfigured child query builder.
	QueryBuilder *orm.QueryBuilder[ChildModel, ChildModelMutator]
	// ForeignKeyColumns lists the child table's foreign key columns.
	ForeignKeyColumns []contract.Column[ChildModel]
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

// GetSchemaName returns the schema name for nested query state.
func (n nestedQueryState) GetSchemaName() string {
	return ""
}

// GetTableName returns the table name for nested query state.
func (n nestedQueryState) GetTableName() string {
	return ""
}

// GetDefaultColumns returns default columns for nested query state.
func (n nestedQueryState) GetDefaultColumns() []string {
	return nil
}

// GetSelectedColumns returns selected columns for nested query state.
func (n nestedQueryState) GetSelectedColumns() []string {
	return nil
}

// IsDistinct returns whether the nested query is distinct.
func (n nestedQueryState) IsDistinct() bool {
	return false
}

// GetAggregate returns aggregate state for nested query state.
func (n nestedQueryState) GetAggregate() *contract.AggregateState {
	return nil
}

// GetWheres returns the nested where conditions.
func (n nestedQueryState) GetWheres() []contract.Where {
	return n.wheres
}

// GetOrders returns order clauses for nested query state.
func (n nestedQueryState) GetOrders() []contract.Order {
	return nil
}

// GetGroups returns group by columns for nested query state.
func (n nestedQueryState) GetGroups() []string {
	return nil
}

// GetHavings returns having conditions for nested query state.
func (n nestedQueryState) GetHavings() []contract.Where {
	return nil
}

// GetLimit returns the limit and whether it is set.
func (n nestedQueryState) GetLimit() (uint64, bool) {
	return 0, false
}

// GetOffset returns the offset and whether it is set.
func (n nestedQueryState) GetOffset() (uint64, bool) {
	return 0, false
}

// GetColumnCastAndTypedSlice returns column cast suffix and typed slice.
func (n nestedQueryState) GetColumnCastAndTypedSlice(
	_ string,
	slice []any,
) (cast string, typed any, isArray bool) {
	return "", slice, false
}

// GetOnConflict returns nil for nested relation query state.
func (n nestedQueryState) GetOnConflict() *contract.OnConflictClause {
	return nil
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

	localKeys := make([]any, 0, len(parents))
	mapKeyToSeen := make(map[any]bool, len(parents))
	for i := range parents {
		rawKey := r.LocalKeyExtractor(&parents[i])
		compKey := toComparableKey(rawKey)
		if compKey == nil || mapKeyToSeen[compKey] {
			continue
		}
		mapKeyToSeen[compKey] = true
		localKeys = append(localKeys, rawKey)
	}

	if len(localKeys) == 0 {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}
		return nil
	}

	if len(r.ForeignKeyColumns) == 1 {
		qb.Where(where.InWhere{
			Column:  r.ForeignKeyColumns[0].ColumnName(),
			Values:  localKeys,
			Boolean: contract.BoolAnd,
		})
	} else {
		compositeWheres := make([]contract.Where, 0, len(localKeys))
		for _, key := range localKeys {
			parts, ok := key.([]any)
			if !ok || len(parts) != len(r.ForeignKeyColumns) {
				continue
			}
			andWheres := make([]contract.Where, len(r.ForeignKeyColumns))
			for idx, col := range r.ForeignKeyColumns {
				andWheres[idx] = where.BasicWhere{
					Column:   col.ColumnName(),
					Operator: contract.OpEqual,
					Value:    parts[idx],
					Boolean:  contract.BoolAnd,
				}
			}
			compositeWheres = append(compositeWheres, where.NestedWhere{
				Query:   nestedQueryState{wheres: andWheres},
				Boolean: contract.BoolOr,
			})
		}
		if len(compositeWheres) == 0 {
			for i := range parents {
				r.Hydrator(&parents[i], nil)
			}
			return nil
		}
		qb.Where(where.NestedWhere{
			Query:   nestedQueryState{wheres: compositeWheres},
			Boolean: contract.BoolAnd,
		})
	}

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

// toComparableKey converts a scalar or composite key into a comparable map
// key, returning nil for nil or typed-nil values.
func toComparableKey(val any) any {
	slice, ok := val.([]any)
	if ok {
		derefed := make([]any, len(slice))
		for i, item := range slice {
			d := derefValue(item)
			if d == nil {
				return nil
			}
			derefed[i] = d
		}
		return fmt.Sprintf("%#v", derefed)
	}
	return derefValue(val)
}

// derefValue unwraps pointer values to their underlying comparable value,
// returning nil for nil or typed-nil pointers.
func derefValue(val any) any {
	if val == nil {
		return nil
	}
	switch p := val.(type) {
	case *int:
		if p == nil {
			return nil
		}
		return *p
	case *int64:
		if p == nil {
			return nil
		}
		return *p
	case *int32:
		if p == nil {
			return nil
		}
		return *p
	case *int16:
		if p == nil {
			return nil
		}
		return *p
	case *int8:
		if p == nil {
			return nil
		}
		return *p
	case *uint:
		if p == nil {
			return nil
		}
		return *p
	case *uint64:
		if p == nil {
			return nil
		}
		return *p
	case *uint32:
		if p == nil {
			return nil
		}
		return *p
	case *uint16:
		if p == nil {
			return nil
		}
		return *p
	case *uint8:
		if p == nil {
			return nil
		}
		return *p
	case *string:
		if p == nil {
			return nil
		}
		return *p
	case *bool:
		if p == nil {
			return nil
		}
		return *p
	case *float64:
		if p == nil {
			return nil
		}
		return *p
	case *float32:
		if p == nil {
			return nil
		}
		return *p
	case *netip.Addr:
		if p == nil {
			return nil
		}
		return *p
	case *netip.Prefix:
		if p == nil {
			return nil
		}
		return *p
	case *uuid.UUID:
		if p == nil {
			return nil
		}
		return *p
	case pgtype.UUID:
		if !p.Valid {
			return nil
		}
		return p
	case *pgtype.UUID:
		if p == nil || !p.Valid {
			return nil
		}
		return *p
	case *time.Time:
		if p == nil {
			return nil
		}
		return *p
	}
	return val
}
