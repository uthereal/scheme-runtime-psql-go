// Package orm provides the generic, type-safe QueryBuilder for building and
// executing PostgreSQL queries, mutations, aggregations, eager-loaded
// relations, and Google AIP-132/158/160 operations.
package orm

import (
	"slices"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// SortDirection aliases contract.SortDirection for query ordering.
type SortDirection = contract.SortDirection

// SortAsc represents ascending sort order (ASC).
const SortAsc = contract.SortAsc

// SortDesc represents descending sort order (DESC).
const SortDesc = contract.SortDesc

// QueryBuilder compiles and executes SQL queries for a specific Model.
type QueryBuilder[Model any, Mutator any] struct {
	// db is the database connection interface.
	db contract.DB
	// compiler is the SQL compiler to compile the query state.
	compiler contract.SQLCompiler
	// schema is the metadata for the Model table.
	schema contract.TableMetadata[Model]
	// wheres is the list of filters to apply to the query.
	wheres []contract.Where
	// orders is the sorting criteria for the query.
	orders []contract.Order
	// relations is the list of relations to eager load.
	relations []contract.Relation[Model]
	// limit is the maximum number of rows to return.
	limit *uint64
	// offset is the number of rows to skip before returning.
	offset *uint64
	// distinct indicates whether to select unique records.
	distinct bool
	// groups is the columns to group results by.
	groups []string
	// havings is the filter conditions for grouped results.
	havings []contract.Where
	// aggregate is the select aggregate function state if any.
	aggregate *contract.AggregateState
	// columns is the list of specific columns to select.
	columns []string
	// hydrate is the function to populate model from columns.
	hydrate func(model *Model, columns []string) []any
	// dehydrate is the function to extract columns/values from mutator.
	dehydrate func(mutator *Mutator) ([]string, []any)
	// onConflict is the conflict resolution configuration for insert queries.
	onConflict *contract.OnConflictClause
	// defaultCols lazily caches schema.DefaultColumns column names.
	defaultCols []string
}

// NewQueryBuilder creates a new QueryBuilder instance.
func NewQueryBuilder[Model any, Mutator any](
	db contract.DB,
	compiler contract.SQLCompiler,
	schema contract.TableMetadata[Model],
	hydrate func(model *Model, columns []string) []any,
	dehydrate func(mutator *Mutator) ([]string, []any),
) *QueryBuilder[Model, Mutator] {
	return &QueryBuilder[Model, Mutator]{
		db:        db,
		compiler:  compiler,
		schema:    schema,
		hydrate:   hydrate,
		dehydrate: dehydrate,
	}
}

// Clone creates an independent copy of the QueryBuilder state.
func (qb *QueryBuilder[Model, Mutator]) Clone() *QueryBuilder[
	Model,
	Mutator,
] {
	var conflictClone *contract.OnConflictClause
	if qb.onConflict != nil {
		conflictClone = &contract.OnConflictClause{
			Action:          qb.onConflict.Action,
			ConflictColumns: slices.Clone(qb.onConflict.ConflictColumns),
			UpdateColumns:   slices.Clone(qb.onConflict.UpdateColumns),
		}
	}

	var aggregateClone *contract.AggregateState
	if qb.aggregate != nil {
		copied := *qb.aggregate
		aggregateClone = &copied
	}

	return &QueryBuilder[Model, Mutator]{
		db:          qb.db,
		compiler:    qb.compiler,
		schema:      qb.schema,
		wheres:      slices.Clone(qb.wheres),
		orders:      slices.Clone(qb.orders),
		relations:   slices.Clone(qb.relations),
		limit:       qb.limit,
		offset:      qb.offset,
		distinct:    qb.distinct,
		groups:      slices.Clone(qb.groups),
		havings:     slices.Clone(qb.havings),
		aggregate:   aggregateClone,
		columns:     slices.Clone(qb.columns),
		hydrate:     qb.hydrate,
		dehydrate:   qb.dehydrate,
		onConflict:  conflictClone,
		defaultCols: qb.defaultCols,
	}
}

// SetDB updates the database connection of the QueryBuilder.
func (qb *QueryBuilder[Model, Mutator]) SetDB(db contract.DB) {
	qb.db = db
}

// GetSchemaName returns the schema name of the model.
func (qb *QueryBuilder[Model, Mutator]) GetSchemaName() string {
	return qb.schema.SchemaName
}

// GetTableName returns the table name of the model.
func (qb *QueryBuilder[Model, Mutator]) GetTableName() string {
	return qb.schema.TableName
}

// GetDefaultColumns returns the default columns to select from the table.
func (qb *QueryBuilder[Model, Mutator]) GetDefaultColumns() []string {
	if qb.defaultCols == nil {
		cols := make([]string, len(qb.schema.DefaultColumns))
		for i, col := range qb.schema.DefaultColumns {
			cols[i] = col.ColumnName()
		}

		qb.defaultCols = cols
	}

	return qb.defaultCols
}

// GetColumnCastAndTypedSlice retrieves the SQL cast suffix, converts
// the untyped slice of values to its strongly-typed counterpart, and returns
// whether it is an array.
func (qb *QueryBuilder[Model, Mutator]) GetColumnCastAndTypedSlice(
	colName string,
	slice []any,
) (cast string, typed any, isArray bool) {
	for _, col := range qb.schema.DefaultColumns {
		if col.ColumnName() != colName {
			continue
		}
		return col.PostgresCast(), col.ToTypedSlice(slice), col.IsArray()
	}
	return "::text[]", slice, false
}

// GetSelectedColumns returns the selected columns for the query.
func (qb *QueryBuilder[Model, Mutator]) GetSelectedColumns() []string {
	if len(qb.columns) > 0 {
		return qb.columns
	}
	return qb.GetDefaultColumns()
}

// Select sets the specific columns to select from the table.
func (qb *QueryBuilder[Model, Mutator]) Select(
	columns ...contract.Column[Model],
) *QueryBuilder[Model, Mutator] {
	qb.columns = make([]string, len(columns))
	for i, col := range columns {
		qb.columns[i] = col.ColumnName()
	}
	return qb
}

// IsDistinct returns whether the query selects unique records.
func (qb *QueryBuilder[Model, Mutator]) IsDistinct() bool {
	return qb.distinct
}

// GetAggregate returns the aggregate state of the query or nil if not set.
func (
	qb *QueryBuilder[Model, Mutator],
) GetAggregate() *contract.AggregateState {
	return qb.aggregate
}

// GetWheres returns the slice of where clauses applied to the query.
func (qb *QueryBuilder[Model, Mutator]) GetWheres() []contract.Where {
	return qb.wheres
}

// GetOrders returns the slice of order clauses applied to the query.
func (qb *QueryBuilder[Model, Mutator]) GetOrders() []contract.Order {
	return qb.orders
}

// GetGroups returns the slice of group by columns.
func (qb *QueryBuilder[Model, Mutator]) GetGroups() []string {
	return qb.groups
}

// GetHavings returns the slice of having clauses applied to the query.
func (qb *QueryBuilder[Model, Mutator]) GetHavings() []contract.Where {
	return qb.havings
}

// GetLimit returns the limit and true if it is set.
func (qb *QueryBuilder[Model, Mutator]) GetLimit() (uint64, bool) {
	if qb.limit == nil {
		return 0, false
	}
	return *qb.limit, true
}

// GetOffset returns the offset and true if it is set.
func (qb *QueryBuilder[Model, Mutator]) GetOffset() (uint64, bool) {
	if qb.offset == nil {
		return 0, false
	}
	return *qb.offset, true
}

// GetOnConflict returns the conflict resolution clause if configured.
func (
	qb *QueryBuilder[Model, Mutator],
) GetOnConflict() *contract.OnConflictClause {
	return qb.onConflict
}

// OnConflictUpdate configures the query to perform DO UPDATE SET on conflict.
// Populated column names from updateMutator are used to construct assignments
// where values are set from EXCLUDED.<column>, excluding conflict targets.
func (qb *QueryBuilder[Model, Mutator]) OnConflictUpdate(
	conflictColumn contract.Column[Model],
	updateMutator Mutator,
	extraConflictColumns ...contract.Column[Model],
) *QueryBuilder[Model, Mutator] {
	conflicts := make([]string, 1+len(extraConflictColumns))
	conflicts[0] = conflictColumn.ColumnName()
	for i, col := range extraConflictColumns {
		conflicts[i+1] = col.ColumnName()
	}
	mapColumnToIsConflict := make(map[string]bool, len(conflicts))
	for _, col := range conflicts {
		mapColumnToIsConflict[col] = true
	}
	rawUpdateCols, _ := qb.dehydrate(&updateMutator)
	updateCols := make([]string, 0, len(rawUpdateCols))
	for _, col := range rawUpdateCols {
		if mapColumnToIsConflict[col] {
			continue
		}
		updateCols = append(updateCols, col)
	}
	qb.onConflict = &contract.OnConflictClause{
		Action:          contract.OnConflictDoUpdate,
		ConflictColumns: conflicts,
		UpdateColumns:   updateCols,
	}
	return qb
}

// OnConflictDoNothing configures the query to perform DO NOTHING on conflict.
func (qb *QueryBuilder[Model, Mutator]) OnConflictDoNothing(
	conflictColumns ...contract.Column[Model],
) *QueryBuilder[Model, Mutator] {
	conflicts := make([]string, len(conflictColumns))
	for i, col := range conflictColumns {
		conflicts[i] = col.ColumnName()
	}
	qb.onConflict = &contract.OnConflictClause{
		Action:          contract.OnConflictDoNothing,
		ConflictColumns: conflicts,
	}
	return qb
}

// Limit sets the maximum number of records to return.
func (qb *QueryBuilder[Model, Mutator]) Limit(
	limit uint64,
) *QueryBuilder[Model, Mutator] {
	qb.limit = &limit
	return qb
}

// Offset sets the number of records to skip before starting to return rows.
func (qb *QueryBuilder[Model, Mutator]) Offset(
	offset uint64,
) *QueryBuilder[Model, Mutator] {
	qb.offset = &offset
	return qb
}

// Where appends a Model-bound WHERE predicate to the query.
func (qb *QueryBuilder[Model, Mutator]) Where(
	w contract.ModelWhere[Model],
) *QueryBuilder[Model, Mutator] {
	if w == nil || w.WhereClause() == nil {
		return qb
	}

	qb.wheres = append(qb.wheres, w.WhereClause())
	return qb
}

// OrderBy appends a Model-bound ORDER BY clause to the query.
func (qb *QueryBuilder[Model, Mutator]) OrderBy(
	o contract.ModelOrder[Model],
) *QueryBuilder[Model, Mutator] {
	if o == nil || o.OrderClause() == nil {
		return qb
	}

	qb.orders = append(qb.orders, o.OrderClause())
	return qb
}

// With appends relation contracts bound to this exact Model type.
func (qb *QueryBuilder[Model, Mutator]) With(
	relations ...contract.Relation[Model],
) *QueryBuilder[Model, Mutator] {
	qb.relations = append(qb.relations, relations...)
	return qb
}

// Distinct marks the query to select unique records.
func (qb *QueryBuilder[Model, Mutator]) Distinct() *QueryBuilder[
	Model,
	Mutator,
] {
	qb.distinct = true
	return qb
}

// GroupBy adds Model-bound columns to group the query results by.
func (qb *QueryBuilder[Model, Mutator]) GroupBy(
	columns ...contract.Column[Model],
) *QueryBuilder[Model, Mutator] {
	for _, col := range columns {
		qb.groups = append(qb.groups, col.ColumnName())
	}

	return qb
}

// Having appends a Model-bound HAVING predicate for grouped results.
func (qb *QueryBuilder[Model, Mutator]) Having(
	w contract.ModelWhere[Model],
) *QueryBuilder[Model, Mutator] {
	if w == nil || w.WhereClause() == nil {
		return qb
	}

	qb.havings = append(qb.havings, w.WhereClause())
	return qb
}

// nestWheres groups where conditions into a nested where clause joined by
// the specified boolean.
func (qb *QueryBuilder[Model, Mutator]) nestWheres(
	parts []contract.Where,
	boolean contract.BooleanOperator,
	not bool,
) contract.Where {
	for i := 1; i < len(parts); i++ {
		parts[i] = parts[i].WithBoolean(boolean)
	}
	subQB := NewQueryBuilder[Model, Mutator](
		nil,
		nil,
		contract.TableMetadata[Model]{},
		nil,
		nil,
	)
	subQB.wheres = parts
	return where.NestedWhere{
		Query:   subQB,
		Not:     not,
		Boolean: contract.BoolAnd,
	}
}
