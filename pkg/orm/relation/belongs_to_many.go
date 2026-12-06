package relation

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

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
	// ChildForeignKeyColumn is the child table column matched against pivot.
	ChildForeignKeyColumn contract.Column[ChildModel]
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
	w contract.Where,
) BelongsToMany[ParentModel, ChildModel, ChildModelMutator] {
	return r.Customise(func(
		qb *orm.QueryBuilder[ChildModel, ChildModelMutator],
	) *orm.QueryBuilder[ChildModel, ChildModelMutator] {
		return qb.Where(w)
	})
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

// GetRelationQuery returns the underlying child sub-query state provider.
func (r BelongsToMany[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) GetRelationQuery() contract.QueryStateProvider {
	if r.ChildQueryFactory == nil {
		return nil
	}
	rawQb := r.ChildQueryFactory(nil)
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

	localKeys := make([]any, 0, len(parents))
	mapLocalKeyToIsSeen := make(map[any]bool, len(parents))
	for i := range parents {
		rawKey := derefValue(r.LocalKeyExtractor(&parents[i]))
		normKey := normalizeKey(rawKey)
		if normKey != nil && !mapLocalKeyToIsSeen[normKey] {
			mapLocalKeyToIsSeen[normKey] = true
			localKeys = append(localKeys, rawKey)
		}
	}

	if len(localKeys) == 0 {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}
		return nil
	}

	pivotTable := sanitizePivotTable(r.PivotSchema, r.PivotTable)
	parentCol := pgx.Identifier{r.PivotForeignKeyToParent}.Sanitize()
	childCol := pgx.Identifier{r.PivotForeignKeyToChild}.Sanitize()

	sqlPivot := fmt.Sprintf(
		"SELECT %s, %s FROM %s WHERE %s = ANY($1)",
		parentCol,
		childCol,
		pivotTable,
		parentCol,
	)

	rows, err := db.Query(ctx, sqlPivot, localKeys)
	if err != nil {
		return fmt.Errorf("failed querying pivot table -> %w", err)
	}
	defer rows.Close()

	mapParentKeyToChildKeys := make(map[any][]any)
	mapChildKeyToIsSeen := make(map[any]bool)
	var childKeys []any

	for rows.Next() {
		var parentKey any
		var childKey any
		err = rows.Scan(&parentKey, &childKey)
		if err != nil {
			return fmt.Errorf("failed scanning pivot row -> %w", err)
		}
		pKey := normalizeKey(parentKey)
		cKey := normalizeKey(childKey)
		if pKey == nil || cKey == nil {
			continue
		}
		mapParentKeyToChildKeys[pKey] = append(
			mapParentKeyToChildKeys[pKey],
			cKey,
		)
		if !mapChildKeyToIsSeen[cKey] {
			mapChildKeyToIsSeen[cKey] = true
			childKeys = append(childKeys, childKey)
		}
	}

	err = rows.Err()
	if err != nil {
		return fmt.Errorf("pivot row iteration error -> %w", err)
	}

	if len(childKeys) == 0 {
		for i := range parents {
			r.Hydrator(&parents[i], nil)
		}
		return nil
	}

	rawQb := r.ChildQueryFactory(db)
	if rawQb == nil {
		return errors.New("relation child query factory returned nil")
	}
	qb := rawQb.Clone()
	for _, customizer := range r.Customizers {
		if customizer == nil {
			continue
		}
		qb = customizer(qb)
	}

	qb.Where(where.InWhere{
		Column:  r.ChildForeignKeyColumn.ColumnName(),
		Values:  childKeys,
		Boolean: contract.BoolAnd,
	})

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

// sanitizePivotTable quotes a pivot table identifier with optional schema.
func sanitizePivotTable(schema string, table string) string {
	if strings.Contains(table, ".") {
		return pgx.Identifier(strings.Split(table, ".")).Sanitize()
	}
	if schema != "" {
		return pgx.Identifier{schema, table}.Sanitize()
	}
	return pgx.Identifier{table}.Sanitize()
}

// normalizeKey converts database/Go key representations into a canonical
// comparable map key without altering case-sensitive strings.
func normalizeKey(val any) any {
	val = derefValue(val)
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int16:
		return int64(v)
	case int8:
		return int64(v)
	case uint:
		if uint64(v) <= math.MaxInt64 {
			return int64(v)
		}
		return uint64(v)
	case uint64:
		if v <= math.MaxInt64 {
			return int64(v)
		}
		return v
	case uint32:
		return int64(v)
	case uint16:
		return int64(v)
	case uint8:
		return int64(v)
	case [16]byte:
		return uuid.UUID(v).String()
	case uuid.UUID:
		return v.String()
	case pgtype.UUID:
		if !v.Valid {
			return nil
		}
		return uuid.UUID(v.Bytes).String()
	case fmt.Stringer:
		return v.String()
	case string:
		return v
	}
	return val
}
