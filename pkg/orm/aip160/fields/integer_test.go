package fields

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

type mockIntSubject struct {
	EqFunc  func(int64) string
	NeqFunc func(int64) string
	GtFunc  func(int64) string
	GteFunc func(int64) string
	LtFunc  func(int64) string
	LteFunc func(int64) string
}

func (m mockIntSubject) Eq(val int64) contract.ModelWhere[string] {
	return wrapTagWhere(m.EqFunc(val))
}
func (m mockIntSubject) Neq(val int64) contract.ModelWhere[string] {
	return wrapTagWhere(m.NeqFunc(val))
}
func (m mockIntSubject) Gt(val int64) contract.ModelWhere[string] {
	return wrapTagWhere(m.GtFunc(val))
}
func (m mockIntSubject) Gte(val int64) contract.ModelWhere[string] {
	return wrapTagWhere(m.GteFunc(val))
}
func (m mockIntSubject) Lt(val int64) contract.ModelWhere[string] {
	return wrapTagWhere(m.LtFunc(val))
}
func (m mockIntSubject) Lte(val int64) contract.ModelWhere[string] {
	return wrapTagWhere(m.LteFunc(val))
}

func Test_IntegerField_Type(t *testing.T) {
	t.Parallel()

	subject := mockIntSubject{}
	f := NewIntegerField(subject)
	assert.Equal(t, contract.TypeInt, f.Type())
}

func Test_IntegerField_ValidateArg(t *testing.T) {
	t.Parallel()

	subject := mockIntSubject{}
	f := NewIntegerField(subject)

	filter, err := aip160.ParseFilter("id = 1234")
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	err = f.ValidateArg(arg)
	assert.NoError(t, err)
}

func Test_IntegerField_BuildCondition(t *testing.T) {
	t.Parallel()

	subject := mockIntSubject{
		EqFunc:  func(v int64) string { return "eq" },
		NeqFunc: func(v int64) string { return "neq" },
		GtFunc:  func(v int64) string { return "gt" },
		GteFunc: func(v int64) string { return "gte" },
		LtFunc:  func(v int64) string { return "lt" },
		LteFunc: func(v int64) string { return "lte" },
	}
	f := NewIntegerField(subject)

	filter, err := aip160.ParseFilter("id = 1234")
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	for _, op := range []contract.Aip160Operator{
		contract.OpEq, contract.OpNotEq, contract.OpGt,
		contract.OpGtEq, contract.OpLt, contract.OpLtEq,
	} {
		cond, err := f.BuildCondition(op, arg)
		assert.NoError(t, err)
		assert.NotEmpty(t, unwrapTagWhere(cond))
	}

	// Test unsupported operator
	_, err = f.BuildCondition(contract.OpHas, arg)
	assert.Error(t, err)

	// Test coercion error
	invalidFilter, err := aip160.ParseFilter("id = \"not-an-int\"")
	assert.NoError(t, err)
	invSeq := invalidFilter.Expression.Sequences[0]
	invalidArg := invSeq.Factors[0].Terms[0].Simple.Restriction.Arg
	_, err = f.BuildCondition(contract.OpEq, invalidArg)
	assert.Error(t, err)
}
