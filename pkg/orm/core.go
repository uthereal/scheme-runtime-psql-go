package orm

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// columnMeta captures the non-generic metadata methods of contract.Column.
type columnMeta interface {
	ColumnName() string
	PostgresCast() string
	ToTypedSlice(slice []any) any
	IsArray() bool
}

// aip160FieldMeta captures the non-generic evaluation methods of an AIP-160
// filter field so AST walking executes without per-model monomorphization.
type aip160FieldMeta interface {
	Type() contract.Aip160FieldType
	BuildWhereClause(
		op contract.Aip160Operator, arg *aip160.Arg,
	) (contract.Where, error)
}

// queryCore stores all model-independent SQL query state and implements
// contract.QueryStateProvider once without generic monomorphization.
type queryCore struct {
	db             contract.DB
	compiler       contract.SQLCompiler
	schemaName     string
	tableName      string
	defaultColDefs []columnMeta
	wheres         []contract.Where
	orders         []contract.Order
	limit          *uint64
	offset         *uint64
	distinct       bool
	groups         []string
	havings        []contract.Where
	aggregate      *contract.AggregateState
	columns        []string
	onConflict     *contract.OnConflictClause
	defaultCols    []string
}

// SetDB updates the database connection of the QueryBuilder.
func (c *queryCore) SetDB(db contract.DB) {
	c.db = db
}

// cloneCore creates an independent copy of the non-generic query state.
func (c *queryCore) cloneCore() queryCore {
	var conflictClone *contract.OnConflictClause
	if c.onConflict != nil {
		conflictClone = &contract.OnConflictClause{
			Action:          c.onConflict.Action,
			ConflictColumns: slices.Clone(c.onConflict.ConflictColumns),
			UpdateColumns:   slices.Clone(c.onConflict.UpdateColumns),
		}
	}

	var aggregateClone *contract.AggregateState
	if c.aggregate != nil {
		copied := *c.aggregate
		aggregateClone = &copied
	}

	return queryCore{
		db:             c.db,
		compiler:       c.compiler,
		schemaName:     c.schemaName,
		tableName:      c.tableName,
		defaultColDefs: c.defaultColDefs,
		wheres:         slices.Clone(c.wheres),
		orders:         slices.Clone(c.orders),
		limit:          c.limit,
		offset:         c.offset,
		distinct:       c.distinct,
		groups:         slices.Clone(c.groups),
		havings:        slices.Clone(c.havings),
		aggregate:      aggregateClone,
		columns:        slices.Clone(c.columns),
		onConflict:     conflictClone,
		defaultCols:    c.defaultCols,
	}
}

// GetSchemaName returns the schema name of the model.
func (c *queryCore) GetSchemaName() string {
	return c.schemaName
}

// GetTableName returns the table name of the model.
func (c *queryCore) GetTableName() string {
	return c.tableName
}

// GetDefaultColumns returns the default columns to select from the table.
func (c *queryCore) GetDefaultColumns() []string {
	if c.defaultCols == nil {
		cols := make([]string, len(c.defaultColDefs))
		for i, col := range c.defaultColDefs {
			cols[i] = col.ColumnName()
		}

		c.defaultCols = cols
	}

	return c.defaultCols
}

// GetColumnCastAndTypedSlice retrieves the SQL cast suffix, converts the
// untyped slice of values to its strongly-typed counterpart, and returns
// whether it is an array.
func (c *queryCore) GetColumnCastAndTypedSlice(
	colName string,
	slice []any,
) (cast string, typed any, isArray bool) {
	for _, col := range c.defaultColDefs {
		if col.ColumnName() != colName {
			continue
		}

		return col.PostgresCast(), col.ToTypedSlice(slice), col.IsArray()
	}

	return "::text[]", slice, false
}

// GetSelectedColumns returns the selected columns for the query.
func (c *queryCore) GetSelectedColumns() []string {
	if len(c.columns) > 0 {
		return c.columns
	}

	return c.GetDefaultColumns()
}

// IsDistinct returns whether the query selects unique records.
func (c *queryCore) IsDistinct() bool {
	return c.distinct
}

// GetAggregate returns the aggregate state of the query or nil if not set.
func (c *queryCore) GetAggregate() *contract.AggregateState {
	return c.aggregate
}

// GetWheres returns the slice of where clauses applied to the query.
func (c *queryCore) GetWheres() []contract.Where {
	return c.wheres
}

// GetOrders returns the slice of order clauses applied to the query.
func (c *queryCore) GetOrders() []contract.Order {
	return c.orders
}

// GetGroups returns the slice of group by columns.
func (c *queryCore) GetGroups() []string {
	return c.groups
}

// GetHavings returns the slice of having clauses applied to the query.
func (c *queryCore) GetHavings() []contract.Where {
	return c.havings
}

// GetLimit returns the limit and true if it is set.
func (c *queryCore) GetLimit() (uint64, bool) {
	if c.limit == nil {
		return 0, false
	}

	return *c.limit, true
}

// GetOffset returns the offset and true if it is set.
func (c *queryCore) GetOffset() (uint64, bool) {
	if c.offset == nil {
		return 0, false
	}

	return *c.offset, true
}

// GetOnConflict returns the conflict resolution clause if configured.
func (c *queryCore) GetOnConflict() *contract.OnConflictClause {
	return c.onConflict
}

// Delete deletes records matching the query conditions.
func (c *queryCore) Delete(ctx context.Context) error {
	sql, bindings := c.compiler.CompileDelete(c)
	_, err := c.db.Exec(ctx, sql, bindings...)
	if err != nil {
		return fmt.Errorf("failed executing delete -> %w", err)
	}

	return nil
}

// Count executes the query and returns the count of matching records.
func (c *queryCore) Count(ctx context.Context) (uint64, error) {
	return executeAggregateCore[uint64](
		ctx, c, contract.AggCount, "*", "count",
	)
}

// Exists checks whether any records match the query conditions.
func (c *queryCore) Exists(ctx context.Context) (bool, error) {
	count, err := c.Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// isCopySafeColumn reports whether colName is a non-array table column.
func (c *queryCore) isCopySafeColumn(colName string) bool {
	for _, col := range c.defaultColDefs {
		if col.ColumnName() != colName {
			continue
		}

		return !col.IsArray()
	}

	return false
}

// executeAggregateCore compiles and scans a single aggregate query without
// monomorphizing over Model or Mutator.
func executeAggregateCore[T any](
	ctx context.Context,
	c *queryCore,
	fn contract.AggregateFunction,
	colName string,
	label string,
) (T, error) {
	cloned := c.cloneCore()
	cloned.orders = nil
	cloned.limit = nil
	cloned.offset = nil
	cloned.aggregate = &contract.AggregateState{
		Function: fn,
		Column:   colName,
	}

	sql, bindings := c.compiler.CompileSelect(&cloned)
	var res T
	row := c.db.QueryRow(ctx, sql, bindings...)
	err := row.Scan(&res)
	if err != nil {
		return res, fmt.Errorf("failed executing %s scan -> %w", label, err)
	}

	return res, nil
}

// nestWheresCore groups where conditions into a nested where clause joined by
// the specified boolean without generic monomorphization.
func nestWheresCore(
	parts []contract.Where,
	boolean contract.BooleanOperator,
	not bool,
) contract.Where {
	for i := 1; i < len(parts); i++ {
		parts[i] = parts[i].WithBoolean(boolean)
	}

	return where.NestedWhere{
		Query:   &queryCore{wheres: parts},
		Not:     not,
		Boolean: contract.BoolAnd,
	}
}

// buildKeysetWhereCore constructs the single or composite keyset cursor
// predicate without generic monomorphization.
func buildKeysetWhereCore(
	colNames []string,
	lastKeys []any,
	op contract.ComparisonOperator,
) contract.Where {
	if len(colNames) == 1 {
		return where.BasicWhere{
			Column:   colNames[0],
			Operator: op,
			Value:    lastKeys[0],
			Boolean:  contract.BoolAnd,
		}
	}

	branches := make([]contract.Where, len(colNames))
	for i := range colNames {
		parts := make([]contract.Where, i+1)
		for j := range i {
			parts[j] = where.BasicWhere{
				Column:   colNames[j],
				Operator: contract.OpEqual,
				Value:    lastKeys[j],
				Boolean:  contract.BoolAnd,
			}
		}

		parts[i] = where.BasicWhere{
			Column:   colNames[i],
			Operator: op,
			Value:    lastKeys[i],
			Boolean:  contract.BoolAnd,
		}

		if len(parts) == 1 {
			branches[i] = parts[0]
		} else {
			branches[i] = nestWheresCore(parts, contract.BoolAnd, false)
		}
	}

	return nestWheresCore(branches, contract.BoolOr, false)
}

// applyAip160Core parses and appends an AIP-160 filter expression onto c
// without monomorphizing the AST walker per model.
func (c *queryCore) applyAip160Core(
	filter string,
	globalFields []aip160FieldMeta,
	mapColumnNameToField map[string]aip160FieldMeta,
) error {
	if filter == "" {
		return nil
	}

	f, err := aip160.ParseFilter(filter)
	if err != nil {
		return fmt.Errorf("failed to parse filter %q -> %w", filter, err)
	}

	var stack []contract.Where
	err = ormaip160.IterativeWalk(f, func(node any) error {
		switch n := node.(type) {
		case *aip160.Restriction:
			if n.Comparator == "" {
				cond, err := buildGlobalConditionCore(
					n.Comparable, globalFields,
				)
				if err != nil {
					return err
				}

				stack = append(stack, cond)
				return nil
			}

			fieldName := n.Comparable.Member.Input()
			field, ok := mapColumnNameToField[fieldName]
			if !ok {
				return fmt.Errorf("filter field %q not supported", fieldName)
			}

			op := contract.Aip160Operator(n.Comparator)
			if !ormaip160.HasOperator(field.Type(), op) {
				return fmt.Errorf(
					"filter field %q with type %q does not support operator %q",
					fieldName,
					field.Type(),
					op,
				)
			}

			clause, err := field.BuildWhereClause(op, n.Arg)
			if err != nil {
				return fmt.Errorf(
					"failed to build condition for field %q -> %w",
					fieldName,
					err,
				)
			}

			stack = append(stack, clause)

		case *aip160.Term:
			if n.Negated {
				var item contract.Where
				var err error
				item, stack, err = ormaip160.Pop(stack)
				if err != nil {
					return err
				}

				stack = append(
					stack,
					nestWheresCore(
						[]contract.Where{item}, contract.BoolAnd, true,
					),
				)
			}

		case *aip160.Factor:
			var err error
			stack, err = ormaip160.Combine(
				stack,
				len(n.Terms),
				func(parts ...contract.Where) (contract.Where, error) {
					return nestWheresCore(parts, contract.BoolOr, false), nil
				},
			)
			if err != nil {
				return err
			}

		case *aip160.Sequence:
			var err error
			stack, err = ormaip160.Combine(
				stack,
				len(n.Factors),
				func(parts ...contract.Where) (contract.Where, error) {
					return nestWheresCore(parts, contract.BoolAnd, false), nil
				},
			)
			if err != nil {
				return err
			}

		case *aip160.Expression:
			var err error
			stack, err = ormaip160.Combine(
				stack,
				len(n.Sequences),
				func(parts ...contract.Where) (contract.Where, error) {
					return nestWheresCore(parts, contract.BoolAnd, false), nil
				},
			)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.wheres = append(c.wheres, stack...)
	return nil
}

// buildGlobalConditionCore builds an OR-joined condition across globalFields.
func buildGlobalConditionCore(
	cmp *aip160.Comparable,
	globalFields []aip160FieldMeta,
) (contract.Where, error) {
	if len(globalFields) == 0 {
		return nil, errors.New("global filter expressions are not supported")
	}

	arg := &aip160.Arg{Comparable: cmp}
	conds := make([]contract.Where, len(globalFields))
	for i, field := range globalFields {
		clause, err := field.BuildWhereClause(contract.OpHas, arg)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to build global condition for %q -> %w",
				cmp.Member.Input(),
				err,
			)
		}

		conds[i] = clause
	}

	if len(conds) == 1 {
		return conds[0], nil
	}

	return nestWheresCore(conds, contract.BoolOr, false), nil
}
