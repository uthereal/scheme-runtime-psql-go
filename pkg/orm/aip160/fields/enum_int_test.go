package fields

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

type mockEnumIntSubject struct {
	EqFunc  func(int) string
	NeqFunc func(int) string
}

func (m mockEnumIntSubject) Eq(val int) contract.ModelWhere[string] {
	return wrapTagWhere(m.EqFunc(val))
}

func (m mockEnumIntSubject) Neq(val int) contract.ModelWhere[string] {
	return wrapTagWhere(m.NeqFunc(val))
}

func Test_EnumIntField_Type(t *testing.T) {
	t.Parallel()

	subject := mockEnumIntSubject{}
	f := NewIntegerEnumField(subject)
	assert.Equal(t, contract.TypeEnum, f.Type())
}

func Test_EnumIntField_ValidateArg(t *testing.T) {
	t.Parallel()

	subject := mockEnumIntSubject{}
	f := NewIntegerEnumField(subject)

	filter, err := aip160.ParseFilter("id = 5")
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	err = f.ValidateArg(arg)
	assert.NoError(t, err)
}

func Test_EnumIntField_BuildCondition(t *testing.T) {
	t.Parallel()

	subject := mockEnumIntSubject{
		EqFunc:  func(v int) string { return "eq" },
		NeqFunc: func(v int) string { return "neq" },
	}
	f := NewIntegerEnumField(subject)

	filter, err := aip160.ParseFilter("id = 5")
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	cond, err := f.BuildCondition(contract.OpEq, arg)
	assert.NoError(t, err)
	assert.Equal(t, "eq", unwrapTagWhere(cond))

	cond, err = f.BuildCondition(contract.OpNotEq, arg)
	assert.NoError(t, err)
	assert.Equal(t, "neq", unwrapTagWhere(cond))

	// Test unsupported operator
	_, err = f.BuildCondition(contract.OpGt, arg)
	assert.Error(t, err)

	// Test coercion error
	invalidFilter, err := aip160.ParseFilter("id = \"not-an-int\"")
	assert.NoError(t, err)
	invSeq := invalidFilter.Expression.Sequences[0]
	invalidArg := invSeq.Factors[0].Terms[0].Simple.Restriction.Arg
	_, err = f.BuildCondition(contract.OpEq, invalidArg)
	assert.Error(t, err)
}
