package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_ArrayColumn_Predicates(t *testing.T) {
	t.Parallel()

	c := ArrayColumn[any, string]{
		Column: Column[any, []string]{Name: "arr"},
	}
	vals := []string{"foo"}

	tests := []struct {
		name   string
		got    contract.ModelWhere[any]
		wantOp contract.ComparisonOperator
	}{
		{name: "Contains", got: c.Contains(vals), wantOp: contract.OpArrayContains},
		{name: "Overlaps", got: c.Overlaps(vals), wantOp: contract.OpArrayOverlap},
		{
			name:   "ContainedBy",
			got:    c.ContainedBy(vals),
			wantOp: contract.OpArrayContainedBy,
		},
		{name: "Concat", got: c.Concat(vals), wantOp: contract.OpArrayConcat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			bw, ok := tt.got.WhereClause().(where.BasicWhere)
			require.True(t, ok)
			assert.Equal(t, "arr", bw.Column)
			assert.Equal(t, tt.wantOp, bw.Operator)
			assert.Equal(t, vals, bw.Value)
			assert.Equal(t, contract.BoolAnd, bw.Boolean)
		})
	}
}

func Test_ArrayColumn_MetadataAndToTypedSlice(t *testing.T) {
	t.Parallel()

	strCol := ArrayColumn[any, string]{
		Column: Column[any, []string]{Name: "tags"},
	}
	intCol := ArrayColumn[any, int64]{
		Column: Column[any, []int64]{Name: "ids"},
	}

	assert.True(t, strCol.IsArray())
	assert.Equal(t, "::text[]", strCol.PostgresCast())
	assert.Equal(t, "::bigint[]", intCol.PostgresCast())

	assert.Equal(
		t,
		[]string{`{"a<b","c&d"}`, "{}"},
		strCol.ToTypedSlice([]any{[]string{"a<b", "c&d"}, []string{}}),
	)
	assert.Equal(
		t,
		[]string{"{\"a\nb\",\"c\td\",\"e\\\"f\\\\g\"}"},
		strCol.ToTypedSlice([]any{[]string{"a\nb", "c\td", `e"f\g`}}),
	)

	ptrVal := []string{"x"}
	var nilPtr *[]string
	assert.Equal(
		t,
		[]string{`{"x"}`, "{}", "{}"},
		strCol.ToTypedSlice([]any{&ptrVal, nil, nilPtr}),
	)

	nullCol := NullableArrayColumn[any, string]{ArrayColumn: strCol}
	gotPtrs, ok := nullCol.ToTypedSlice([]any{&ptrVal, nil, nilPtr}).([]*string)
	require.True(t, ok)
	require.Len(t, gotPtrs, 3)
	require.NotNil(t, gotPtrs[0])
	assert.Equal(t, `{"x"}`, *gotPtrs[0])
	assert.Nil(t, gotPtrs[1])
	assert.Nil(t, gotPtrs[2])
}
