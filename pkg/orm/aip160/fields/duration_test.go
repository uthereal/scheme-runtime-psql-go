package fields

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

type mockDurationSubject struct {
	EqFunc  func(time.Duration) string
	NeqFunc func(time.Duration) string
	GtFunc  func(time.Duration) string
	GteFunc func(time.Duration) string
	LtFunc  func(time.Duration) string
	LteFunc func(time.Duration) string
}

func (m mockDurationSubject) Eq(
	val time.Duration,
) contract.ModelWhere[string] {
	return wrapTagWhere(m.EqFunc(val))
}

func (m mockDurationSubject) Neq(
	val time.Duration,
) contract.ModelWhere[string] {
	return wrapTagWhere(m.NeqFunc(val))
}

func (m mockDurationSubject) Gt(
	val time.Duration,
) contract.ModelWhere[string] {
	return wrapTagWhere(m.GtFunc(val))
}

func (m mockDurationSubject) Gte(
	val time.Duration,
) contract.ModelWhere[string] {
	return wrapTagWhere(m.GteFunc(val))
}

func (m mockDurationSubject) Lt(
	val time.Duration,
) contract.ModelWhere[string] {
	return wrapTagWhere(m.LtFunc(val))
}

func (m mockDurationSubject) Lte(
	val time.Duration,
) contract.ModelWhere[string] {
	return wrapTagWhere(m.LteFunc(val))
}

func Test_DurationField_Type(t *testing.T) {
	t.Parallel()

	subject := mockDurationSubject{}
	f := NewDurationField(subject)
	assert.Equal(t, contract.TypeDuration, f.Type())
}

func Test_DurationField_ValidateArg(t *testing.T) {
	t.Parallel()

	subject := mockDurationSubject{}
	f := NewDurationField(subject)

	filter, err := aip160.ParseFilter("id = \"10s\"")
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	err = f.ValidateArg(arg)
	assert.NoError(t, err)
}

func Test_DurationField_BuildCondition(t *testing.T) {
	t.Parallel()

	subject := mockDurationSubject{
		EqFunc:  func(v time.Duration) string { return "eq" },
		NeqFunc: func(v time.Duration) string { return "neq" },
		GtFunc:  func(v time.Duration) string { return "gt" },
		GteFunc: func(v time.Duration) string { return "gte" },
		LtFunc:  func(v time.Duration) string { return "lt" },
		LteFunc: func(v time.Duration) string { return "lte" },
	}
	f := NewDurationField(subject)

	filter, err := aip160.ParseFilter("id = \"10s\"")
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
	invalidFilter, err := aip160.ParseFilter("id = \"not-a-duration\"")
	assert.NoError(t, err)
	invSeq := invalidFilter.Expression.Sequences[0]
	invalidArg := invSeq.Factors[0].Terms[0].Simple.Restriction.Arg
	_, err = f.BuildCondition(contract.OpEq, invalidArg)
	assert.Error(t, err)
}
