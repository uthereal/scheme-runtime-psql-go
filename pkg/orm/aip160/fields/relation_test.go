package fields

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

type dummyField struct {
	typeVal    contract.Aip160FieldType
	validate   error
	buildCond  string
	buildError error
}

type mockFilterableRelation struct {
	prefix string
}

func (d *dummyField) Type() contract.Aip160FieldType {
	return d.typeVal
}

func (d *dummyField) ValidateArg(_ *aip160.Arg) error {
	return d.validate
}

func (d *dummyField) BuildCondition(
	_ contract.Aip160Operator,
	_ *aip160.Arg,
) (contract.ModelWhere[string], error) {
	if d.buildError != nil {
		return nil, d.buildError
	}
	return wrapTagWhere(d.buildCond), nil
}

func (m mockFilterableRelation) WhereChildExists(
	w contract.ModelWhere[string],
) contract.ModelWhere[int] {
	return where.Bind[int](
		where.RawWhere{Sql: m.prefix + unwrapTagWhere(w)},
	)
}

func Test_RelatedField_Type(t *testing.T) {
	t.Parallel()

	base := &dummyField{typeVal: contract.TypeString}
	f := NewRelatedField[string, string](base, nil)
	assert.Equal(t, contract.TypeString, f.Type())
}

func Test_RelatedField_ValidateArg(t *testing.T) {
	t.Parallel()

	base := &dummyField{validate: nil}
	f := NewRelatedField[string, string](base, nil)
	assert.NoError(t, f.ValidateArg(&aip160.Arg{}))

	errInvalid := errors.New("invalid arg")
	errField := NewRelatedField[string, string](
		&dummyField{validate: errInvalid},
		nil,
	)
	assert.ErrorIs(t, errField.ValidateArg(&aip160.Arg{}), errInvalid)
}

func Test_RelatedField_BuildCondition(t *testing.T) {
	t.Parallel()

	base := &dummyField{buildCond: "child"}
	mapper := func(
		child contract.ModelWhere[string],
	) (contract.ModelWhere[string], error) {
		return wrapTagWhere("mapped:" + unwrapTagWhere(child)), nil
	}
	f := NewRelatedField(base, mapper)

	cond, err := f.BuildCondition(contract.OpEq, &aip160.Arg{})
	require.NoError(t, err)
	assert.Equal(t, "mapped:child", unwrapTagWhere(cond))

	errBase := errors.New("base error")
	failingBase := NewRelatedField(
		&dummyField{buildError: errBase},
		mapper,
	)
	_, err = failingBase.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.ErrorIs(t, err, errBase)

	errMap := errors.New("map error")
	failingMapper := NewRelatedField(
		base,
		func(
			_ contract.ModelWhere[string],
		) (contract.ModelWhere[string], error) {
			return nil, errMap
		},
	)
	_, err = failingMapper.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.ErrorIs(t, err, errMap)
}

func Test_NewRelationField(t *testing.T) {
	t.Parallel()

	rel := mockFilterableRelation{prefix: "exists:"}
	child := &dummyField{typeVal: contract.TypeUUID, buildCond: "socket=1"}
	f := NewRelationField(rel, child)

	assert.Equal(t, contract.TypeUUID, f.Type())
	assert.NoError(t, f.ValidateArg(&aip160.Arg{}))

	cond, err := f.BuildCondition(contract.OpEq, &aip160.Arg{})
	require.NoError(t, err)
	raw, ok := cond.WhereClause().(contract.RawWhere)
	require.True(t, ok)
	assert.Equal(t, "exists:socket=1", raw.GetSql())

	errChild := errors.New("child build failed")
	errField := NewRelationField(
		rel,
		&dummyField{buildError: errChild},
	)
	_, err = errField.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.ErrorIs(t, err, errChild)
}
