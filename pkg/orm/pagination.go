package orm

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"

	"go.einride.tech/aip/pagination"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// Paginate retrieves a slice of models within the limit and offset.
func (qb *QueryBuilder[Model, Mutator]) Paginate(
	ctx context.Context,
	limit uint64,
	offset uint64,
) (contract.PaginateResult[Model], error) {
	if limit == math.MaxUint64 {
		return contract.PaginateResult[Model]{}, errors.New(
			"pagination limit overflows uint64",
		)
	}

	cloned := qb.Clone()
	cloned.Limit(limit + 1).Offset(offset)
	items, err := cloned.Get(ctx)
	if err != nil {
		return contract.PaginateResult[Model]{}, err
	}

	hasMore := false
	if uint64(len(items)) > limit {
		hasMore = true
		items = items[:limit]
	}
	return contract.PaginateResult[Model]{
		Items:   items,
		HasMore: hasMore,
	}, nil
}

// PaginateAip158 implements AIP-158 pagination for the query.
func (qb *QueryBuilder[Model, Mutator]) PaginateAip158(
	ctx context.Context,
	req pagination.Request,
	defaultPageSize int32,
) (contract.PaginateAip158Result[Model], error) {
	pageToken, err := pagination.ParsePageToken(req)
	if err != nil {
		return contract.PaginateAip158Result[Model]{}, fmt.Errorf(
			"failed to parse page token -> %w",
			err,
		)
	}
	if pageToken.Offset < 0 {
		return contract.PaginateAip158Result[Model]{}, errors.New(
			"page token offset must be non-negative",
		)
	}

	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize <= 0 {
		return contract.PaginateAip158Result[Model]{}, errors.New(
			"page size must be positive",
		)
	}

	cloned := qb.Clone()
	cloned.Limit(uint64(pageSize) + 1).Offset(uint64(pageToken.Offset))
	items, err := cloned.Get(ctx)
	if err != nil {
		return contract.PaginateAip158Result[Model]{}, err
	}

	var nextPageToken string
	if len(items) > int(pageSize) {
		if pageToken.Offset > math.MaxInt64-int64(pageSize) {
			return contract.PaginateAip158Result[Model]{}, errors.New(
				"pagination offset overflows int64",
			)
		}
		items = items[:pageSize]
		nextToken := pageToken
		nextToken.Offset += int64(pageSize)
		nextPageToken = nextToken.String()
	}

	return contract.PaginateAip158Result[Model]{
		Items:         items,
		NextPageToken: nextPageToken,
	}, nil
}

// PaginateWithCount retrieves a slice of models and total count.
func (qb *QueryBuilder[Model, Mutator]) PaginateWithCount(
	ctx context.Context,
	limit uint64,
	offset uint64,
) (contract.PaginateCountResult[Model], error) {
	total, err := qb.Count(ctx)
	if err != nil {
		return contract.PaginateCountResult[Model]{}, err
	}

	cloned := qb.Clone()
	cloned.Limit(limit).Offset(offset)
	items, err := cloned.Get(ctx)
	if err != nil {
		return contract.PaginateCountResult[Model]{}, err
	}

	return contract.PaginateCountResult[Model]{
		Items:      items,
		TotalCount: int64(total),
	}, nil
}

// PaginateByKey streams matching models one-by-one in dir order over keyCols
// using stateless keyset pagination (LIMIT pageSize per round-trip).
//
// Each page executes an independent SQL query without holding a transaction
// open between pages, making it safe against concurrent row deletions or
// filter-set mutations. keyCols must form a unique, non-null, ordered key
// (e.g. a primary key UUIDv7, bigint ID, or composite [created_at, id]).
func (qb *QueryBuilder[Model, Mutator]) PaginateByKey(
	ctx context.Context,
	keyCols []contract.Column[Model],
	dir contract.SortDirection,
	pageSize uint64,
) iter.Seq2[Model, error] {
	return func(yield func(Model, error) bool) {
		var zero Model
		if len(keyCols) == 0 {
			yield(
				zero,
				errors.New("keyset pagination requires at least one key column"),
			)
			return
		}
		if pageSize == 0 {
			yield(zero, errors.New("keyset pagination page size must be positive"))
			return
		}

		colNames := make([]string, len(keyCols))
		orders := make([]contract.Order, len(keyCols))
		for i, col := range keyCols {
			colNames[i] = col.ColumnName()
			orders[i] = order.ColumnOrder{
				Column:    colNames[i],
				Direction: dir,
			}
		}

		op := contract.OpGreaterThan
		if dir == contract.SortDesc {
			op = contract.OpLessThan
		}

		// Clone base query, reset caller limit/offset/orders, and nest
		// existing wheres so AND (keyset) cannot be broken by top-level OR.
		base := qb.Clone()
		if len(base.columns) > 0 {
			for _, keyCol := range colNames {
				if !slices.Contains(base.columns, keyCol) {
					yield(zero, fmt.Errorf(
						"keyset column %q must be included in Select",
						keyCol,
					))
					return
				}
			}
		}
		base.limit = nil
		base.offset = nil
		base.orders = orders
		if len(base.wheres) > 1 {
			nested := NewQueryBuilder[Model, Mutator](
				nil, nil, contract.TableMetadata[Model]{}, nil, nil,
			)
			nested.wheres = base.wheres
			base.wheres = []contract.Where{
				where.NestedWhere{
					Query:   nested,
					Boolean: contract.BoolAnd,
				},
			}
		}

		var lastKeys []any

		for {
			pageQB := base.Clone().Limit(pageSize)
			if len(lastKeys) > 0 {
				pageQB.wheres = append(
					pageQB.wheres,
					qb.buildKeysetWhere(colNames, lastKeys, op),
				)
			}

			rows, err := pageQB.Get(ctx)
			if err != nil {
				yield(zero, err)
				return
			}
			if len(rows) == 0 {
				return
			}

			for i := range rows {
				if !yield(rows[i], nil) {
					return
				}
			}
			if uint64(len(rows)) < pageSize {
				return
			}

			lastRow := rows[len(rows)-1]
			lastKeys = qb.hydrate(&lastRow, colNames)
		}
	}
}

// buildKeysetWhere constructs the single or composite keyset cursor predicate.
func (qb *QueryBuilder[Model, Mutator]) buildKeysetWhere(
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
			branches[i] = qb.nestWheres(parts, contract.BoolAnd, false)
		}
	}
	return qb.nestWheres(branches, contract.BoolOr, false)
}
