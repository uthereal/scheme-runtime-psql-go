package orm

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// Insert inserts a single mutator record into the database.
// It returns true if the row was inserted, or false if it was skipped
// (e.g. ON CONFLICT DO NOTHING).
func (qb *QueryBuilder[Model, Mutator]) Insert(
	ctx context.Context,
	mutator Mutator,
) (bool, error) {
	affected, err := qb.InsertMany(ctx, []Mutator{mutator})
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// InsertMany inserts multiple mutator records into the database.
// It returns the number of rows affected (inserted).
func (qb *QueryBuilder[Model, Mutator]) InsertMany(
	ctx context.Context,
	mutators []Mutator,
) (int64, error) {
	switch {
	case len(mutators) == 0:
		return 0, nil
	case qb.onConflict == nil && len(mutators) > 1:
		affected, copied, err := qb.copyInsertMany(ctx, mutators)
		if err != nil {
			return 0, err
		}

		if copied {
			return affected, nil
		}

		return qb.unnestInsertMany(ctx, mutators)
	default:
		return qb.unnestInsertMany(ctx, mutators)
	}
}

// Update updates a single record matching query conditions within a
// transaction. If more than 1 row is affected, the transaction rolls back
// and an error is returned. If 0 rows match, pgx.ErrNoRows is returned.
func (qb *QueryBuilder[Model, Mutator]) Update(
	ctx context.Context,
	mutator Mutator,
) error {
	values := qb.mutatorToColumnValues(&mutator)
	if len(values) == 0 {
		return errors.New("update mutator has no fields set")
	}
	tx, err := qb.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin update transaction -> %w", err)
	}
	defer func() {
		_ = tx.Rollback(context.WithoutCancel(ctx))
	}()

	sql, bindings := qb.compiler.CompileUpdate(qb, values)
	tag, err := tx.Exec(ctx, sql, bindings...)
	if err != nil {
		return fmt.Errorf("failed executing update -> %w", err)
	}
	rowsAffected := tag.RowsAffected()
	if rowsAffected == 0 {
		return pgx.ErrNoRows
	}
	if rowsAffected > 1 {
		return fmt.Errorf(
			"update affected %d rows -> expected at most 1 -> %w",
			rowsAffected,
			contract.ErrMultipleRowsAffected,
		)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed committing update transaction -> %w", err)
	}
	return nil
}

// UpdateMany updates records matching the query conditions without returning.
func (qb *QueryBuilder[Model, Mutator]) UpdateMany(
	ctx context.Context,
	mutator Mutator,
) error {
	values := qb.mutatorToColumnValues(&mutator)
	if len(values) == 0 {
		return errors.New("update mutator has no fields set")
	}
	sql, bindings := qb.compiler.CompileUpdate(qb, values)
	_, err := qb.db.Exec(ctx, sql, bindings...)
	if err != nil {
		return fmt.Errorf("failed executing bulk update -> %w", err)
	}
	return nil
}

// Delete deletes records matching the query conditions.
func (qb *QueryBuilder[Model, Mutator]) Delete(ctx context.Context) error {
	sql, bindings := qb.compiler.CompileDelete(qb)
	_, err := qb.db.Exec(ctx, sql, bindings...)
	if err != nil {
		return fmt.Errorf("failed executing delete -> %w", err)
	}
	return nil
}

// InsertReturning inserts a single record and returns the hydrated model.
func (qb *QueryBuilder[Model, Mutator]) InsertReturning(
	ctx context.Context,
	mutator Mutator,
) (*Model, error) {
	results, err := qb.InsertManyReturning(ctx, []Mutator{mutator})
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, pgx.ErrNoRows
	}
	return results[0], nil
}

// InsertManyReturning inserts multiple records and returns hydrated models.
func (qb *QueryBuilder[Model, Mutator]) InsertManyReturning(
	ctx context.Context,
	mutators []Mutator,
) ([]*Model, error) {
	if len(mutators) == 0 {
		return nil, nil
	}
	values := qb.mutatorsToColumnValues(mutators)
	cols := qb.GetDefaultColumns()
	sql, bindings := qb.compiler.CompileInsertReturning(qb, values, cols)
	if sql == "" {
		return nil, errors.New("insert mutators have no fields set")
	}
	rows, err := qb.db.Query(ctx, sql, bindings...)
	if err != nil {
		return nil, fmt.Errorf("failed executing insert returning -> %w", err)
	}
	defer rows.Close()

	return qb.scanRowsPtrs(rows, cols, len(mutators))
}

// UpdateReturning updates a single record and returns the hydrated model
// within a transaction. If more than 1 row is modified, the transaction
// rolls back and an error is returned. If 0 rows match, pgx.ErrNoRows is
// returned.
func (qb *QueryBuilder[Model, Mutator]) UpdateReturning(
	ctx context.Context,
	mutator Mutator,
) (*Model, error) {
	values := qb.mutatorToColumnValues(&mutator)
	if len(values) == 0 {
		return nil, errors.New("update mutator has no fields set")
	}
	tx, err := qb.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin update transaction -> %w", err)
	}
	defer func() {
		_ = tx.Rollback(context.WithoutCancel(ctx))
	}()

	txQb := qb.Clone()
	txQb.SetDB(tx)
	results, err := txQb.UpdateManyReturning(ctx, mutator)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, pgx.ErrNoRows
	}
	if len(results) > 1 {
		return nil, fmt.Errorf(
			"update affected %d rows -> expected at most 1 -> %w",
			len(results),
			contract.ErrMultipleRowsAffected,
		)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"failed committing update transaction -> %w",
			err,
		)
	}
	return results[0], nil
}

// UpdateManyReturning updates records and returns the hydrated models.
func (qb *QueryBuilder[Model, Mutator]) UpdateManyReturning(
	ctx context.Context,
	mutator Mutator,
) ([]*Model, error) {
	values := qb.mutatorToColumnValues(&mutator)
	if len(values) == 0 {
		return nil, errors.New("update mutator has no fields set")
	}
	cols := qb.GetDefaultColumns()
	sql, bindings := qb.compiler.CompileUpdateReturning(qb, values, cols)
	rows, err := qb.db.Query(ctx, sql, bindings...)
	if err != nil {
		return nil, fmt.Errorf("failed executing update returning -> %w", err)
	}
	defer rows.Close()

	return qb.scanRowsPtrs(rows, cols, 0)
}

// DeleteReturning deletes records and returns the hydrated models.
func (qb *QueryBuilder[Model, Mutator]) DeleteReturning(
	ctx context.Context,
) ([]*Model, error) {
	cols := qb.GetDefaultColumns()
	sql, bindings := qb.compiler.CompileDeleteReturning(qb, cols)
	rows, err := qb.db.Query(ctx, sql, bindings...)
	if err != nil {
		return nil, fmt.Errorf("failed executing delete returning -> %w", err)
	}
	defer rows.Close()

	return qb.scanRowsPtrs(rows, cols, 0)
}

// mutatorToColumnValues converts a mutator into column-value pairs.
func (qb *QueryBuilder[Model, Mutator]) mutatorToColumnValues(
	m *Mutator,
) []contract.ColumnValue {
	cols, vals := qb.dehydrate(m)
	res := make([]contract.ColumnValue, len(cols))
	for i := range cols {
		res[i] = contract.ColumnValue{
			Column: cols[i],
			Value:  vals[i],
		}
	}
	return res
}

// unnestInsertMany compiles and executes a multi-row SQL UNNEST insert.
func (qb *QueryBuilder[Model, Mutator]) unnestInsertMany(
	ctx context.Context, mutators []Mutator,
) (int64, error) {
	values := qb.mutatorsToColumnValues(mutators)
	sql, bindings := qb.compiler.CompileInsert(qb, values)
	if sql == "" {
		return 0, errors.New("insert mutators have no fields set")
	}

	tag, err := qb.db.Exec(ctx, sql, bindings...)
	if err != nil {
		return 0, fmt.Errorf("failed executing bulk insert -> %w", err)
	}

	return tag.RowsAffected(), nil
}

// mutatorsToColumnValues flattens all row ColumnValues into one backing slice.
func (qb *QueryBuilder[Model, Mutator]) mutatorsToColumnValues(
	mutators []Mutator,
) [][]contract.ColumnValue {
	firstCols, firstVals := qb.dehydrate(&mutators[0])
	backing := make([]contract.ColumnValue, 0, len(mutators)*len(firstCols))
	values := make([][]contract.ColumnValue, len(mutators))

	appendRow := func(idx int, cols []string, vals []any) {
		start := len(backing)
		for i := range cols {
			backing = append(backing, contract.ColumnValue{
				Column: cols[i],
				Value:  vals[i],
			})
		}

		values[idx] = backing[start:len(backing):len(backing)]
	}

	appendRow(0, firstCols, firstVals)
	for i := range mutators[1:] {
		cols, vals := qb.dehydrate(&mutators[i+1])
		appendRow(i+1, cols, vals)
	}

	return values
}

// copyInsertMany streams mutators via PostgreSQL COPY when every mutator sets
// the same non-array columns.
func (qb *QueryBuilder[Model, Mutator]) copyInsertMany(
	ctx context.Context, mutators []Mutator,
) (affected int64, copied bool, err error) {
	firstCols, firstVals := qb.dehydrate(&mutators[0])
	if len(firstCols) == 0 {
		return 0, false, nil
	}

	for _, colName := range firstCols {
		if !qb.isCopySafeColumn(colName) {
			return 0, false, nil
		}
	}

	rows := make([][]any, len(mutators))
	rows[0] = firstVals
	for i := range mutators[1:] {
		cols, vals := qb.dehydrate(&mutators[i+1])
		if !slices.Equal(cols, firstCols) {
			return 0, false, nil
		}

		rows[i+1] = vals
	}

	tableID := pgx.Identifier{qb.schema.TableName}
	if qb.schema.SchemaName != "" {
		tableID = pgx.Identifier{qb.schema.SchemaName, qb.schema.TableName}
	}

	n, err := qb.db.CopyFrom(ctx, tableID, firstCols, pgx.CopyFromRows(rows))
	if err != nil {
		return 0, true, fmt.Errorf("failed executing copy insert -> %w", err)
	}

	return n, true, nil
}

// isCopySafeColumn reports whether colName is a non-array table column.
func (qb *QueryBuilder[Model, Mutator]) isCopySafeColumn(colName string) bool {
	for _, col := range qb.schema.DefaultColumns {
		if col.ColumnName() != colName {
			continue
		}

		return !col.IsArray()
	}

	return false
}

// scanRowsPtrs scans all rows from rows into hydrated *Model pointers.
func (qb *QueryBuilder[Model, Mutator]) scanRowsPtrs(
	rows pgx.Rows,
	cols []string,
	capHint int,
) ([]*Model, error) {
	results := make([]*Model, 0, capHint)
	for rows.Next() {
		var m Model
		pointers := qb.hydrate(&m, cols)
		err := rows.Scan(pointers...)
		if err != nil {
			return nil, fmt.Errorf("failed scanning database row -> %w", err)
		}
		results = append(results, &m)
	}
	err := rows.Err()
	if err != nil {
		return nil, fmt.Errorf("row iteration error -> %w", err)
	}
	return results, nil
}
