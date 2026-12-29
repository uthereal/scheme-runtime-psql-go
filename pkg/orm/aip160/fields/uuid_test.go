package fields

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
)

type mockUUIDSubject struct {
	EqFunc  func(uuid.UUID) string
	NeqFunc func(uuid.UUID) string
}

func (m mockUUIDSubject) Eq(val uuid.UUID) contract.ModelWhere[string] {
	return wrapTagWhere(m.EqFunc(val))
}
func (m mockUUIDSubject) Neq(val uuid.UUID) contract.ModelWhere[string] {
	return wrapTagWhere(m.NeqFunc(val))
}

func Test_UUIDField_Type(t *testing.T) {
	t.Parallel()

	subject := mockUUIDSubject{}
	f := NewUUIDField(subject)
	assert.Equal(t, contract.TypeUUID, f.Type())
}

func Test_UUIDField_ValidateArg(t *testing.T) {
	t.Parallel()

	subject := mockUUIDSubject{}
	f := NewUUIDField(subject)

	filter, err := aip160.ParseFilter(
		"id = \"550e8400-e29b-41d4-a716-446655440000\"",
	)
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	err = f.ValidateArg(arg)
	assert.NoError(t, err)

	// Test coercion error
	err = f.ValidateArg(&aip160.Arg{})
	assert.Error(t, err)
}

func Test_UUIDField_BuildCondition(t *testing.T) {
	t.Parallel()

	subject := mockUUIDSubject{
		EqFunc:  func(v uuid.UUID) string { return "eq" },
		NeqFunc: func(v uuid.UUID) string { return "neq" },
	}
	f := NewUUIDField(subject)

	filter, err := aip160.ParseFilter(
		"id = \"550e8400-e29b-41d4-a716-446655440000\"",
	)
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

	// Test parse UUID error
	invalidFilter, err := aip160.ParseFilter("id = \"not-a-uuid\"")
	assert.NoError(t, err)
	invSeq := invalidFilter.Expression.Sequences[0]
	invalidArg := invSeq.Factors[0].Terms[0].Simple.Restriction.Arg
	_, err = f.BuildCondition(contract.OpEq, invalidArg)
	assert.Error(t, err)

	// Test coercion error
	_, err = f.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.Error(t, err)
}

func Test_UUIDField_WithUUIDColumn(t *testing.T) {
	t.Parallel()

	col := column.UUIDColumn[any]{
		Column: column.Column[any, uuid.UUID]{Name: "id"},
	}
	f := NewUUIDField(col)
	assert.Equal(t, contract.TypeUUID, f.Type())

	filter, err := aip160.ParseFilter(
		"id = \"550e8400-e29b-41d4-a716-446655440000\"",
	)
	assert.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	cond, err := f.BuildCondition(contract.OpEq, arg)
	assert.NoError(t, err)
	assert.NotNil(t, cond)

	basicCond, ok := cond.WhereClause().(contract.BasicWhere)
	assert.True(t, ok)
	expectedUUID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	assert.Equal(t, expectedUUID, basicCond.GetValue())
}
