package fields

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

type dummyField struct {
	typeVal    contract.Aip160FieldType
	validate   error
	buildCond  string
	buildError error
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
) (string, error) {
	return d.buildCond, d.buildError
}

func Test_RelatedField_Type(t *testing.T) {
	t.Parallel()

	base := &dummyField{typeVal: contract.TypeString}
	f := NewRelatedField[string](base, nil)
	assert.Equal(t, contract.TypeString, f.Type())
}

func Test_RelatedField_ValidateArg(t *testing.T) {
	t.Parallel()

	base := &dummyField{validate: nil}
	f := NewRelatedField[string](base, nil)
	assert.NoError(t, f.ValidateArg(&aip160.Arg{}))

	errInvalid := errors.New("invalid arg")
	errField := NewRelatedField[string](&dummyField{validate: errInvalid}, nil)
	assert.ErrorIs(t, errField.ValidateArg(&aip160.Arg{}), errInvalid)
}

func Test_RelatedField_BuildCondition(t *testing.T) {
	t.Parallel()

	base := &dummyField{buildCond: "child"}
	mapper := func(child string) (string, error) {
		return "mapped:" + child, nil
	}
	f := NewRelatedField[string](base, mapper)

	cond, err := f.BuildCondition(contract.OpEq, &aip160.Arg{})
	require.NoError(t, err)
	assert.Equal(t, "mapped:child", cond)

	errBase := errors.New("base error")
	failingBase := NewRelatedField[string](
		&dummyField{buildError: errBase},
		mapper,
	)
	_, err = failingBase.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.ErrorIs(t, err, errBase)

	errMap := errors.New("map error")
	failingMapper := NewRelatedField[string](
		base,
		func(_ string) (string, error) { return "", errMap },
	)
	_, err = failingMapper.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.ErrorIs(t, err, errMap)
}
