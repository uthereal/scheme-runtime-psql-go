package orm

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// Get executes the query and returns all matching records.
func (qb *QueryBuilder[Model, Mutator]) Get(
	ctx context.Context,
) ([]Model, error) {
	sql, bindings := qb.compiler.CompileSelect(qb)
	rows, err := qb.db.Query(ctx, sql, bindings...)
	if err != nil {
		return nil, fmt.Errorf("failed executing query -> %w", err)
	}
	defer rows.Close()

	cols := qb.GetSelectedColumns()
	var results []Model
	var zero Model
	for rows.Next() {
		results = append(results, zero)
		pointers := qb.hydrate(&results[len(results)-1], cols)
		err = rows.Scan(pointers...)
		if err != nil {
			return nil, fmt.Errorf("failed scanning database row -> %w", err)
		}
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("row iteration error -> %w", err)
	}

	if len(results) > 0 && len(qb.relations) > 0 {
		for _, rel := range qb.relations {
			err = rel.EagerLoad(ctx, qb.db, results)
			if err != nil {
				return nil, fmt.Errorf(
					"failed to eager load relation -> %w",
					err,
				)
			}
		}
	}

	return results, nil
}

// First executes the query and returns the first matching record.
func (qb *QueryBuilder[Model, Mutator]) First(
	ctx context.Context,
) (*Model, error) {
	cloned := qb.Clone()
	cloned.Limit(1)
	results, err := cloned.Get(ctx)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, pgx.ErrNoRows
	}

	return &results[0], nil
}

// Min calculates the minimum value of a column.
func (qb *QueryBuilder[Model, Mutator]) Min[T any](
	ctx context.Context,
	column interface {
		contract.Column[*Model]
		BindType() T
	},
) (T, error) {
	return executeAggregateCore[T](
		ctx,
		&qb.queryCore,
		contract.AggMin,
		column.ColumnName(),
		"min aggregate",
	)
}

// Max calculates the maximum value of a column.
func (qb *QueryBuilder[Model, Mutator]) Max[T any](
	ctx context.Context,
	column interface {
		contract.Column[*Model]
		BindType() T
	},
) (T, error) {
	return executeAggregateCore[T](
		ctx,
		&qb.queryCore,
		contract.AggMax,
		column.ColumnName(),
		"max aggregate",
	)
}

// Avg calculates the average value of a column.
func (qb *QueryBuilder[Model, Mutator]) Avg[T any](
	ctx context.Context,
	column interface {
		contract.Column[*Model]
		BindType() T
	},
) (T, error) {
	return executeAggregateCore[T](
		ctx,
		&qb.queryCore,
		contract.AggAvg,
		column.ColumnName(),
		"avg aggregate",
	)
}

// Sum calculates the sum value of a column.
func (qb *QueryBuilder[Model, Mutator]) Sum[T any](
	ctx context.Context,
	column interface {
		contract.Column[*Model]
		BindType() T
	},
) (T, error) {
	return executeAggregateCore[T](
		ctx,
		&qb.queryCore,
		contract.AggSum,
		column.ColumnName(),
		"sum aggregate",
	)
}
