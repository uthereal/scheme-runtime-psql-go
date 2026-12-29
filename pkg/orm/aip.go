package orm

import (
	"errors"
	"fmt"

	"go.chromium.org/luci/common/data/aip132"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	ormaip160 "github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160"
)

// Aip160Field aliases contract.Aip160Field for Model-bound AIP-160 filters.
type Aip160Field[Model any] = contract.Aip160Field[Model]

// OrderFunc builds a Model-bound ORDER BY clause for a given SortDirection.
type OrderFunc[Model any] = func(
	direction SortDirection,
) contract.ModelOrder[Model]

// WhereAip160 parses and appends an AIP-160 filter string to the query.
func (qb *QueryBuilder[Model, Mutator]) WhereAip160(
	filter string,
	globalFields []Aip160Field[Model],
	mapColumnNameToAip160Field map[string]Aip160Field[Model],
) (*QueryBuilder[Model, Mutator], error) {
	if filter == "" {
		return qb, nil
	}

	f, err := aip160.ParseFilter(filter)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse filter %q -> %w",
			filter,
			err,
		)
	}

	var stack []contract.Where

	err = ormaip160.IterativeWalk(f, func(node any) error {
		switch n := node.(type) {
		case *aip160.Restriction:
			if n.Comparator == "" {
				cond, err := qb.buildGlobalCondition(n.Comparable, globalFields)
				if err != nil {
					return err
				}
				stack = append(stack, cond)
				return nil
			}

			fieldName := n.Comparable.Member.Input()
			field, ok := mapColumnNameToAip160Field[fieldName]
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

			cond, err := field.BuildCondition(op, n.Arg)
			if err != nil {
				return fmt.Errorf(
					"failed to build condition for field %q -> %w",
					fieldName,
					err,
				)
			}
			stack = append(stack, cond.WhereClause())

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
					qb.nestWheres(
						[]contract.Where{item},
						contract.BoolAnd,
						true,
					),
				)
			}

		case *aip160.Factor:
			var err error
			stack, err = ormaip160.Combine(
				stack,
				len(n.Terms),
				func(parts ...contract.Where) (contract.Where, error) {
					return qb.nestWheres(parts, contract.BoolOr, false), nil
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
					return qb.nestWheres(parts, contract.BoolAnd, false), nil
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
					return qb.nestWheres(parts, contract.BoolAnd, false), nil
				},
			)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	qb.wheres = append(qb.wheres, stack...)
	return qb, nil
}

// buildGlobalCondition builds an OR-joined condition across all global fields.
func (qb *QueryBuilder[Model, Mutator]) buildGlobalCondition(
	cmp *aip160.Comparable,
	globalFields []Aip160Field[Model],
) (contract.Where, error) {
	if len(globalFields) == 0 {
		return nil, errors.New("global filter expressions are not supported")
	}

	arg := &aip160.Arg{Comparable: cmp}
	conds := make([]contract.Where, len(globalFields))
	for i, field := range globalFields {
		cond, err := field.BuildCondition(contract.OpHas, arg)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to build global condition for %q -> %w",
				cmp.Member.Input(),
				err,
			)
		}
		conds[i] = cond.WhereClause()
	}

	if len(conds) == 1 {
		return conds[0], nil
	}
	return qb.nestWheres(conds, contract.BoolOr, false), nil
}

// OrderByAip132 parses and appends an AIP-132 order string to the query.
func (qb *QueryBuilder[Model, Mutator]) OrderByAip132(
	orderBy string,
	mapColumnNameToOrderFunc map[string]OrderFunc[Model],
) (*QueryBuilder[Model, Mutator], error) {
	if orderBy == "" {
		return qb, nil
	}

	parsedOrders, err := aip132.ParseOrderBy(orderBy)
	if err != nil {
		return nil, fmt.Errorf("invalid order_by syntax -> %w", err)
	}

	for _, orderClause := range parsedOrders {
		fieldPath := orderClause.FieldPath.String()

		orderBuilderFunc, ok := mapColumnNameToOrderFunc[fieldPath]
		if !ok {
			return nil, fmt.Errorf(
				"sorting by field %q is not supported",
				fieldPath,
			)
		}

		direction := contract.SortAsc
		if orderClause.Descending {
			direction = contract.SortDesc
		}

		qb.OrderBy(orderBuilderFunc(direction))
	}

	return qb, nil
}
