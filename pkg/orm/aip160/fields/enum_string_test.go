package fields

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

type mockEnumStringSubject struct {
	EqFunc  func(string) string
	NeqFunc func(string) string
}

func (m mockEnumStringSubject) Eq(val string) contract.ModelWhere[string] {
	return wrapTagWhere(m.EqFunc(val))
}

func (m mockEnumStringSubject) Neq(val string) contract.ModelWhere[string] {
	return wrapTagWhere(m.NeqFunc(val))
}

func Test_EnumStringField_Type(t *testing.T) {
	t.Parallel()

	f := NewStringEnumField(mockEnumStringSubject{})
	assert.Equal(t, contract.TypeEnum, f.Type())
}

func Test_EnumStringField_ValidateArg(t *testing.T) {
	t.Parallel()

	f := NewStringEnumField(mockEnumStringSubject{})
	filter, err := aip160.ParseFilter(`id = "foo"`)
	require.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	assert.NoError(t, f.ValidateArg(arg))
}

func Test_EnumStringField_BuildCondition(t *testing.T) {
	t.Parallel()

	subject := mockEnumStringSubject{
		EqFunc:  func(v string) string { return "eq:" + v },
		NeqFunc: func(v string) string { return "neq:" + v },
	}
	f := NewStringEnumField(subject)

	filter, err := aip160.ParseFilter(`id = "foo"`)
	require.NoError(t, err)
	seq := filter.Expression.Sequences[0]
	arg := seq.Factors[0].Terms[0].Simple.Restriction.Arg

	cond, err := f.BuildCondition(contract.OpEq, arg)
	require.NoError(t, err)
	assert.Equal(t, "eq:foo", unwrapTagWhere(cond))

	cond, err = f.BuildCondition(contract.OpNotEq, arg)
	require.NoError(t, err)
	assert.Equal(t, "neq:foo", unwrapTagWhere(cond))

	_, err = f.BuildCondition(contract.OpGt, arg)
	assert.Error(t, err)

	_, err = f.BuildCondition(contract.OpEq, &aip160.Arg{})
	assert.Error(t, err)
}

func Test_NewMappedStringEnumField(t *testing.T) {
	t.Parallel()

	subject := mockEnumStringSubject{
		EqFunc:  func(v string) string { return "eq:" + v },
		NeqFunc: func(v string) string { return "neq:" + v },
	}
	mapInputToValue := map[string]string{
		"ITEM_TYPE_WEAPON": "weapon",
		"weapon":           "weapon",
	}
	f := NewMappedStringEnumField(subject, mapInputToValue)
	mapInputToValue["mutated"] = "mutated"

	parseArg := func(t *testing.T, expr string) *aip160.Arg {
		t.Helper()
		filter, err := aip160.ParseFilter(expr)
		require.NoError(t, err)
		seq := filter.Expression.Sequences[0]
		return seq.Factors[0].Terms[0].Simple.Restriction.Arg
	}

	assert.Equal(t, contract.TypeEnum, f.Type())

	tests := []struct {
		name string
		expr string
		op   contract.Aip160Operator
		want string
	}{
		{
			name: "proto name eq",
			expr: `type = "ITEM_TYPE_WEAPON"`,
			op:   contract.OpEq,
			want: "eq:weapon",
		},
		{
			name: "db name eq",
			expr: `type = "weapon"`,
			op:   contract.OpEq,
			want: "eq:weapon",
		},
		{
			name: "proto name neq",
			expr: `type != "ITEM_TYPE_WEAPON"`,
			op:   contract.OpNotEq,
			want: "neq:weapon",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			arg := parseArg(t, tt.expr)
			assert.NoError(t, f.ValidateArg(arg))
			got, err := f.BuildCondition(tt.op, arg)
			require.NoError(t, err)
			assert.Equal(t, tt.want, unwrapTagWhere(got))
		})
	}

	errTests := []struct {
		name string
		expr string
		op   contract.Aip160Operator
	}{
		{name: "unknown enum value", expr: `type = "bogus"`, op: contract.OpEq},
		{name: "mutated map ignored", expr: `type = "mutated"`, op: contract.OpEq},
		{name: "unsupported operator", expr: `type = "weapon"`, op: contract.OpGt},
	}
	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			arg := parseArg(t, tt.expr)
			_, err := f.BuildCondition(tt.op, arg)
			assert.Error(t, err)
		})
	}
	assert.Error(t, f.ValidateArg(parseArg(t, `type = "bogus"`)))

	nilMapped := NewMappedStringEnumField(
		subject, (map[string]string)(nil),
	)
	assert.Error(t, nilMapped.ValidateArg(parseArg(t, `type = "weapon"`)))
}
