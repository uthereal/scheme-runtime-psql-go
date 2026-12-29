package fields

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

type mockDecimalSubject struct {
	EqFunc  func(pgtype.Numeric) string
	NeqFunc func(pgtype.Numeric) string
	GtFunc  func(pgtype.Numeric) string
	GteFunc func(pgtype.Numeric) string
	LtFunc  func(pgtype.Numeric) string
	LteFunc func(pgtype.Numeric) string
}

func (m mockDecimalSubject) Eq(val pgtype.Numeric) contract.ModelWhere[string] {
	return wrapTagWhere(m.EqFunc(val))
}

func (m mockDecimalSubject) Neq(val pgtype.Numeric) contract.ModelWhere[string] {
	return wrapTagWhere(m.NeqFunc(val))
}

func (m mockDecimalSubject) Gt(val pgtype.Numeric) contract.ModelWhere[string] {
	return wrapTagWhere(m.GtFunc(val))
}

func (m mockDecimalSubject) Gte(val pgtype.Numeric) contract.ModelWhere[string] {
	return wrapTagWhere(m.GteFunc(val))
}

func (m mockDecimalSubject) Lt(val pgtype.Numeric) contract.ModelWhere[string] {
	return wrapTagWhere(m.LtFunc(val))
}

func (m mockDecimalSubject) Lte(val pgtype.Numeric) contract.ModelWhere[string] {
	return wrapTagWhere(m.LteFunc(val))
}

func Test_DecimalField_Type(t *testing.T) {
	t.Parallel()

	subject := mockDecimalSubject{}
	f := NewDecimalField(subject)
	assert.Equal(t, contract.TypeDecimal, f.Type())
}

func Test_DecimalField_ValidateArg(t *testing.T) {
	t.Parallel()

	subject := mockDecimalSubject{}
	f := NewDecimalField(subject)

	filter, err := aip160.ParseFilter("id = 12.34")
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	err = f.ValidateArg(arg)
	assert.NoError(t, err)
}

func Test_DecimalField_BuildCondition(t *testing.T) {
	t.Parallel()

	subject := mockDecimalSubject{
		EqFunc:  func(v pgtype.Numeric) string { return "eq" },
		NeqFunc: func(v pgtype.Numeric) string { return "neq" },
		GtFunc:  func(v pgtype.Numeric) string { return "gt" },
		GteFunc: func(v pgtype.Numeric) string { return "gte" },
		LtFunc:  func(v pgtype.Numeric) string { return "lt" },
		LteFunc: func(v pgtype.Numeric) string { return "lte" },
	}
	f := NewDecimalField(subject)

	filter, err := aip160.ParseFilter("id = 12.34")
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
	invalidFilter, err := aip160.ParseFilter("id = \"not-a-decimal\"")
	assert.NoError(t, err)
	invSeq := invalidFilter.Expression.Sequences[0]
	invalidArg := invSeq.Factors[0].Terms[0].Simple.Restriction.Arg
	_, err = f.BuildCondition(contract.OpEq, invalidArg)
	assert.Error(t, err)
}
