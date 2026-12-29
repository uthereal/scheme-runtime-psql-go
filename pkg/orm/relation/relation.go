// Package relation defines the concrete, strongly-typed relationship types
// used to declare relationship structures and compile nested sub-queries.
package relation

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// selfRelationAlias aliases the inner table in self-referential subqueries.
const selfRelationAlias = "__scheme_rel"

// correlatedQueryState wraps a child QueryStateProvider with correlation
// predicates and an optional FROM table alias.
type correlatedQueryState struct {
	base            contract.QueryStateProvider
	alias           string
	selectedColumns []string
	wheres          []contract.Where
	includeOrders   bool
	forceLimitOne   bool
}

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
	// LocalKeyColumns lists the parent table's local key columns paired
	// positionally with ForeignKeyColumns.
	LocalKeyColumns []contract.Column[ParentModel]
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

// GetTableAlias returns the optional SQL alias for correlated subqueries.
func (c correlatedQueryState) GetTableAlias() string {
	return c.alias
}

// GetSchemaName returns the child schema name.
func (c correlatedQueryState) GetSchemaName() string {
	return c.base.GetSchemaName()
}

// GetTableName returns the child table name.
func (c correlatedQueryState) GetTableName() string {
	return c.base.GetTableName()
}

// GetDefaultColumns returns the child default columns.
func (c correlatedQueryState) GetDefaultColumns() []string {
	return c.base.GetDefaultColumns()
}

// GetSelectedColumns returns the correlated projection columns.
func (c correlatedQueryState) GetSelectedColumns() []string {
	return c.selectedColumns
}

// IsDistinct reports whether the child query is distinct.
func (c correlatedQueryState) IsDistinct() bool {
	return c.base.IsDistinct()
}

// GetAggregate returns the child aggregate state.
func (c correlatedQueryState) GetAggregate() *contract.AggregateState {
	return c.base.GetAggregate()
}

// GetWheres returns the merged customizer and correlation predicates.
func (c correlatedQueryState) GetWheres() []contract.Where {
	return c.wheres
}

// GetOrders returns child order clauses when enabled for scalar subqueries.
func (c correlatedQueryState) GetOrders() []contract.Order {
	if !c.includeOrders {
		return nil
	}

	return c.base.GetOrders()
}

// GetGroups returns the child GROUP BY columns.
func (c correlatedQueryState) GetGroups() []string {
	return c.base.GetGroups()
}

// GetHavings returns the child HAVING clauses.
func (c correlatedQueryState) GetHavings() []contract.Where {
	return c.base.GetHavings()
}

// GetLimit returns LIMIT 1 for scalar ordering subqueries or the child limit.
func (c correlatedQueryState) GetLimit() (uint64, bool) {
	if c.forceLimitOne {
		return 1, true
	}

	return c.base.GetLimit()
}

// GetOffset returns the child OFFSET value.
func (c correlatedQueryState) GetOffset() (uint64, bool) {
	return c.base.GetOffset()
}

// GetColumnCastAndTypedSlice delegates column cast metadata to base.
func (c correlatedQueryState) GetColumnCastAndTypedSlice(
	colName string,
	slice []any,
) (cast string, typed any, isArray bool) {
	return c.base.GetColumnCastAndTypedSlice(colName, slice)
}

// GetOnConflict returns nil for correlated subqueries.
func (c correlatedQueryState) GetOnConflict() *contract.OnConflictClause {
	return nil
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

// Where appends a ChildModel-bound filter to a cloned copy of the relation.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Where(
	w contract.ModelWhere[ChildModel],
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
]) Exists() contract.ModelWhere[ParentModel] {
	return where.Bind[ParentModel](where.ExistsWhere{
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
]) NotExists() contract.ModelWhere[ParentModel] {
	return where.Bind[ParentModel](where.ExistsWhere{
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
	w contract.ModelWhere[ChildModel],
) contract.ModelWhere[ParentModel] {
	return r.Where(w).Exists()
}

// Order returns a correlated scalar subquery ORDER BY clause on ParentModel
// sorting by col on ChildModel in direction dir.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) Order(
	col contract.Column[ChildModel],
	dir contract.SortDirection,
) contract.ModelOrder[ParentModel] {
	return order.Bind[ParentModel](order.SubQueryOrder{
		Query: r.buildCorrelatedState(
			[]contract.Column[ChildModel]{col}, true, true,
		),
		Direction: dir,
	})
}

// OrderFunc returns an orm.OrderFunc[ParentModel] sorting by col on ChildModel.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) OrderFunc(
	col contract.Column[ChildModel],
) orm.OrderFunc[ParentModel] {
	return func(dir orm.SortDirection) contract.ModelOrder[ParentModel] {
		return r.Order(col, dir)
	}
}

// buildCorrelatedState constructs the correlated child QueryStateProvider for
// EXISTS, NOT EXISTS, and scalar ORDER BY subqueries.
func (r Relation[
	ParentModel,
	ChildModel,
	ChildModelMutator,
]) buildCorrelatedState(
	selectCols []contract.Column[ChildModel],
	includeOrders bool,
	forceLimitOne bool,
) contract.QueryStateProvider {
	qb := r.resolveQuery(nil)
	if qb == nil ||
		len(r.LocalKeyColumns) == 0 ||
		len(r.LocalKeyColumns) != len(r.ForeignKeyColumns) {
		return nil
	}

	parentSchema, parentTable := splitColumnQualifier(
		r.LocalKeyColumns[0], r.LocalKeyColumns[0].ColumnName(),
	)
	childSchema := qb.GetSchemaName()
	childTable := qb.GetTableName()
	if childTable == "" {
		childSchema, childTable = splitColumnQualifier(
			r.ForeignKeyColumns[0], r.ForeignKeyColumns[0].ColumnName(),
		)
	}

	var alias string
	if childTable != "" &&
		childSchema == parentSchema &&
		childTable == parentTable {
		alias = selfRelationAlias
	}

	correlations := make([]contract.Where, len(r.ForeignKeyColumns))
	for i, fkCol := range r.ForeignKeyColumns {
		localCol := r.LocalKeyColumns[i]
		childRef := qualifyChildColumn(alias, childSchema, childTable, fkCol)
		correlations[i] = where.ColumnWhere{
			First:    childRef,
			Operator: contract.OpEqual,
			Second:   localCol.QualifiedColumnName(),
			Boolean:  contract.BoolAnd,
		}
	}

	var projected []string
	if len(selectCols) > 0 {
		projected = make([]string, len(selectCols))
		for i, col := range selectCols {
			projected[i] = qualifyChildColumn(
				alias, childSchema, childTable, col,
			)
		}
	}

	return correlatedQueryState{
		base:            qb,
		alias:           alias,
		selectedColumns: projected,
		wheres:          mergeCorrelatedWheres(qb.GetWheres(), correlations),
		includeOrders:   includeOrders,
		forceLimitOne:   forceLimitOne,
	}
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
		qb.Where(where.Bind[ChildModel](where.InWhere{
			Column:  r.ForeignKeyColumns[0].ColumnName(),
			Values:  localKeys,
			Boolean: contract.BoolAnd,
		}))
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
		qb.Where(where.Bind[ChildModel](where.NestedWhere{
			Query:   nestedQueryState{wheres: compositeWheres},
			Boolean: contract.BoolAnd,
		}))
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

// splitColumnQualifier extracts the schema and table qualifier from col.
func splitColumnQualifier(
	col contract.QualifiedColumn,
	colName string,
) (schema string, table string) {
	qualified := col.QualifiedColumnName()
	if qualified == "" || qualified == colName {
		return "", ""
	}

	prefix := strings.TrimSuffix(qualified, "."+colName)
	s, t, hasDot := strings.Cut(prefix, ".")
	if hasDot {
		return s, t
	}

	return "", prefix
}

// qualifyChildColumn qualifies col with alias when set, or with childSchema
// and childTable when col does not already carry a table qualifier.
func qualifyChildColumn(
	alias string,
	childSchema string,
	childTable string,
	col interface {
		ColumnName() string
		QualifiedColumnName() string
	},
) string {
	colName := col.ColumnName()
	if alias != "" {
		return alias + "." + colName
	}

	qualified := col.QualifiedColumnName()
	if qualified != colName {
		return qualified
	}

	return qualifyTableColumn(childSchema, childTable, colName)
}

// qualifyTableColumn qualifies colName with optional schema and table names.
func qualifyTableColumn(
	schema string, table string, colName string,
) string {
	if table == "" {
		return colName
	}

	if schema == "" {
		return table + "." + colName
	}

	return schema + "." + table + "." + colName
}

// mergeCorrelatedWheres wraps customizer wheres in a NestedWhere when needed
// so OR clauses cannot break correlation AND predicates.
func mergeCorrelatedWheres(
	existing []contract.Where,
	correlations []contract.Where,
) []contract.Where {
	if len(existing) == 0 {
		return correlations
	}

	_, isRaw := existing[0].(contract.RawWhere)
	if len(existing) == 1 && !isRaw {
		first := existing[0].WithBoolean(contract.BoolAnd)
		return append([]contract.Where{first}, correlations...)
	}

	nested := where.NestedWhere{
		Query:   nestedQueryState{wheres: slices.Clone(existing)},
		Boolean: contract.BoolAnd,
	}

	return append([]contract.Where{nested}, correlations...)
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
