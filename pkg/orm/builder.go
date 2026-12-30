// Package orm provides the generic, type-safe QueryBuilder for building and
// executing PostgreSQL queries, mutations, aggregations, eager-loaded
// relations, and Google AIP-132/158/160 operations.
package orm

import (
	"slices"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// SortDirection aliases contract.SortDirection for query ordering.
type SortDirection = contract.SortDirection

// SortAsc represents ascending sort order (ASC).
const SortAsc = contract.SortAsc

// SortDesc represents descending sort order (DESC).
const SortDesc = contract.SortDesc

// QueryBuilder compiles and executes SQL queries for a specific Model.
type QueryBuilder[Model any, Mutator any] struct {
	queryCore
	relations []contract.Relation[Model]
	hydrate   func(model *Model, columns []string) []any
	dehydrate func(mutator *Mutator) ([]string, []any)
}

// NewQueryBuilder creates a new QueryBuilder instance.
func NewQueryBuilder[Model any, Mutator any](
	db contract.DB,
	compiler contract.SQLCompiler,
	schema contract.TableMetadata[*Model],
	hydrate func(model *Model, columns []string) []any,
	dehydrate func(mutator *Mutator) ([]string, []any),
) *QueryBuilder[Model, Mutator] {
	colMetas := make([]columnMeta, len(schema.DefaultColumns))
	for i, col := range schema.DefaultColumns {
		colMetas[i] = col
	}

	return &QueryBuilder[Model, Mutator]{
		queryCore: queryCore{
			db:             db,
			compiler:       compiler,
			schemaName:     schema.SchemaName,
			tableName:      schema.TableName,
			defaultColDefs: colMetas,
		},
		hydrate:   hydrate,
		dehydrate: dehydrate,
	}
}

// Clone creates an independent copy of the QueryBuilder state.
func (qb *QueryBuilder[Model, Mutator]) Clone() *QueryBuilder[
	Model,
	Mutator,
] {
	return &QueryBuilder[Model, Mutator]{
		queryCore: qb.queryCore.cloneCore(),
		relations: slices.Clone(qb.relations),
		hydrate:   qb.hydrate,
		dehydrate: qb.dehydrate,
	}
}

// Select sets the specific columns to select from the table.
func (qb *QueryBuilder[Model, Mutator]) Select(
	columns ...contract.Column[*Model],
) *QueryBuilder[Model, Mutator] {
	qb.columns = make([]string, len(columns))
	for i, col := range columns {
		qb.columns[i] = col.ColumnName()
	}

	return qb
}

// OnConflictUpdate configures the query to perform DO UPDATE SET on conflict.
// Populated column names from updateMutator are used to construct assignments
// where values are set from EXCLUDED.<column>, excluding conflict targets.
func (qb *QueryBuilder[Model, Mutator]) OnConflictUpdate(
	conflictColumn contract.Column[*Model],
	updateMutator Mutator,
	extraConflictColumns ...contract.Column[*Model],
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
	conflictColumns ...contract.Column[*Model],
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
	w contract.ModelWhere[*Model],
) *QueryBuilder[Model, Mutator] {
	if w == nil || w.WhereClause() == nil {
		return qb
	}

	qb.wheres = append(qb.wheres, w.WhereClause())
	return qb
}

// OrderBy appends a Model-bound ORDER BY clause to the query.
func (qb *QueryBuilder[Model, Mutator]) OrderBy(
	o contract.ModelOrder[*Model],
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
	columns ...contract.Column[*Model],
) *QueryBuilder[Model, Mutator] {
	for _, col := range columns {
		qb.groups = append(qb.groups, col.ColumnName())
	}

	return qb
}

// Having appends a Model-bound HAVING predicate for grouped results.
func (qb *QueryBuilder[Model, Mutator]) Having(
	w contract.ModelWhere[*Model],
) *QueryBuilder[Model, Mutator] {
	if w == nil || w.WhereClause() == nil {
		return qb
	}

	qb.havings = append(qb.havings, w.WhereClause())
	return qb
}
