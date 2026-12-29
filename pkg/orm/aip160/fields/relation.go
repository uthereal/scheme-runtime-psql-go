package fields

import (
	"fmt"

	luciaip160 "go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

// relatedField represents a filter field for relation columns.
type relatedField[ChildModel any, ParentModel any] struct {
	baseField contract.Aip160Field[ChildModel]
	mapper    func(
		childCond contract.ModelWhere[ChildModel],
	) (contract.ModelWhere[ParentModel], error)
}

// NewRelationField creates an AIP-160 filter field on ParentModel that
// evaluates restrictions with childField and lifts them through rel's
// correlated EXISTS predicate.
func NewRelationField[ParentModel any, ChildModel any](
	rel contract.FilterableRelation[ParentModel, ChildModel],
	childField contract.Aip160Field[ChildModel],
) contract.Aip160Field[ParentModel] {
	return &relatedField[ChildModel, ParentModel]{
		baseField: childField,
		mapper: func(
			childCond contract.ModelWhere[ChildModel],
		) (contract.ModelWhere[ParentModel], error) {
			return rel.WhereChildExists(childCond), nil
		},
	}
}

// NewRelatedField creates a new field that delegates operator evaluation
// to a base field and lifts the result via a mapper function.
func NewRelatedField[ChildModel any, ParentModel any](
	baseField contract.Aip160Field[ChildModel],
	mapper func(
		childCond contract.ModelWhere[ChildModel],
	) (contract.ModelWhere[ParentModel], error),
) contract.Aip160Field[ParentModel] {
	return &relatedField[ChildModel, ParentModel]{
		baseField: baseField,
		mapper:    mapper,
	}
}

// Type returns the field type.
func (f *relatedField[ChildModel, ParentModel]) Type() (
	fieldType contract.Aip160FieldType,
) {
	return f.baseField.Type()
}

// ValidateArg validates that the provided argument is valid for the base
// field.
func (f *relatedField[ChildModel, ParentModel]) ValidateArg(
	arg *luciaip160.Arg,
) error {
	return f.baseField.ValidateArg(arg)
}

// BuildCondition builds an AIP-160 filter condition by delegating to the
// base field and mapping the result.
func (f *relatedField[ChildModel, ParentModel]) BuildCondition(
	op contract.Aip160Operator,
	arg *luciaip160.Arg,
) (contract.ModelWhere[ParentModel], error) {
	childCond, err := f.baseField.BuildCondition(op, arg)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to build child condition -> %w",
			err,
		)
	}

	mapped, err := f.mapper(childCond)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to map child condition -> %w",
			err,
		)
	}

	return mapped, nil
}
