package orm

import (
	"fmt"

	"go.chromium.org/luci/common/data/aip132"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// Aip160Field aliases contract.Aip160Field for Model-bound AIP-160 filters.
type Aip160Field[Model any] = contract.Aip160Field[Model]

// OrderFunc builds a Model-bound ORDER BY clause for a given SortDirection.
type OrderFunc[Model any] = func(
	direction SortDirection,
) contract.ModelOrder[Model]

// aip160FieldAdapter erases the Model type parameter so applyAip160Core runs
// once without generic monomorphization.
type aip160FieldAdapter[Model any] struct {
	field contract.Aip160Field[Model]
}

// Type returns the wrapped field's AIP-160 type.
func (a aip160FieldAdapter[Model]) Type() contract.Aip160FieldType {
	return a.field.Type()
}

// BuildWhereClause delegates condition construction and unwraps the clause.
func (a aip160FieldAdapter[Model]) BuildWhereClause(
	op contract.Aip160Operator, arg *aip160.Arg,
) (contract.Where, error) {
	cond, err := a.field.BuildCondition(op, arg)
	if err != nil {
		return nil, err
	}

	return cond.WhereClause(), nil
}

// WhereAip160 parses and appends an AIP-160 filter string to the query.
func (qb *QueryBuilder[Model, Mutator]) WhereAip160(
	filter string,
	globalFields []Aip160Field[*Model],
	mapColumnNameToAip160Field map[string]Aip160Field[*Model],
) (*QueryBuilder[Model, Mutator], error) {
	if filter == "" {
		return qb, nil
	}

	globals := make([]aip160FieldMeta, len(globalFields))
	for i, field := range globalFields {
		globals[i] = aip160FieldAdapter[*Model]{field: field}
	}

	mapNameToField := make(
		map[string]aip160FieldMeta, len(mapColumnNameToAip160Field),
	)
	for name, field := range mapColumnNameToAip160Field {
		mapNameToField[name] = aip160FieldAdapter[*Model]{field: field}
	}

	err := qb.applyAip160Core(filter, globals, mapNameToField)
	if err != nil {
		return nil, err
	}

	return qb, nil
}

// OrderByAip132 parses and appends an AIP-132 order string to the query.
func (qb *QueryBuilder[Model, Mutator]) OrderByAip132(
	orderBy string,
	mapColumnNameToOrderFunc map[string]OrderFunc[*Model],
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
