package fields

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.chromium.org/luci/common/data/aip160"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// wrapTagWhere wraps a test tag string in a ModelWhere[string] node.
func wrapTagWhere(tag string) contract.ModelWhere[string] {
	return where.Bind[string](where.RawWhere{Sql: tag})
}

// unwrapTagWhere extracts the test tag string from a ModelWhere[string] node.
func unwrapTagWhere(w contract.ModelWhere[string]) string {
	raw, ok := w.WhereClause().(contract.RawWhere)
	if !ok {
		return ""
	}
	return raw.GetSql()
}

func Test_ParseTypedInt_Bounds(t *testing.T) {
	t.Parallel()

	parseArg := func(t *testing.T, expr string) *aip160.Arg {
		t.Helper()
		f, err := aip160.ParseFilter(expr)
		require.NoError(t, err)
		seq := f.Expression.Sequences[0]
		return seq.Factors[0].Terms[0].Simple.Restriction.Arg
	}

	gotInt8, err := parseTypedInt[int8](parseArg(t, "x = 127"))
	require.NoError(t, err)
	assert.Equal(t, int8(127), gotInt8)

	_, err = parseTypedInt[int8](parseArg(t, "x = 200"))
	assert.Error(t, err)

	negArg := &aip160.Arg{
		Comparable: &aip160.Comparable{
			Member: &aip160.Member{
				Value: &aip160.Value{Value: "-1"},
			},
		},
	}
	_, err = parseTypedInt[uint8](negArg)
	assert.Error(t, err)

	_, err = parseTypedInt[uint8](parseArg(t, "x = 256"))
	assert.Error(t, err)
}

func Test_ParseTypedFloat_Bounds(t *testing.T) {
	t.Parallel()

	parseArg := func(t *testing.T, expr string) *aip160.Arg {
		t.Helper()
		f, err := aip160.ParseFilter(expr)
		require.NoError(t, err)
		seq := f.Expression.Sequences[0]
		return seq.Factors[0].Terms[0].Simple.Restriction.Arg
	}

	gotF32, err := parseTypedFloat[float32](parseArg(t, "x = 1.5"))
	require.NoError(t, err)
	assert.Equal(t, float32(1.5), gotF32)

	_, err = parseTypedFloat[float32](parseArg(t, "x = 1e39"))
	assert.Error(t, err)
}
