package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_JSONColumn_Predicates(t *testing.T) {
	t.Parallel()

	c := JSONColumn[any, map[string]any]{
		Column: Column[any, map[string]any]{Name: "j"},
	}

	contains, ok := c.Contains("foo").WhereClause().(where.BasicWhere)
	require.True(t, ok)
	assert.Equal(t, "j", contains.Column)
	assert.Equal(t, contract.OpJsonContains, contains.Operator)
	assert.Equal(t, "foo", contains.Value)

	hasKey, ok := c.HasKey("foo").WhereClause().(where.BasicWhere)
	require.True(t, ok)
	assert.Equal(t, "j", hasKey.Column)
	assert.Equal(t, contract.OpJsonKeyExist, hasKey.Operator)
	assert.Equal(t, "foo", hasKey.Value)

	keyEq, ok := c.KeyEq("foo", "bar").WhereClause().(where.JsonWhere)
	require.True(t, ok)
	assert.Equal(t, "j", keyEq.Column)
	assert.Equal(t, "foo", keyEq.Key)
	assert.Equal(t, contract.OpEqual, keyEq.Operator)
	assert.Equal(t, "bar", keyEq.Value)
}

func Test_JSONColumn_MetadataAndToTypedSlice(t *testing.T) {
	t.Parallel()

	c := JSONColumn[any, map[string]any]{
		Column: Column[any, map[string]any]{Name: "meta"},
	}

	assert.False(t, c.IsArray())
	assert.Equal(t, "::jsonb[]", c.PostgresCast())

	assert.Equal(
		t,
		[]string{`{"a":1}`, `{"raw":true}`},
		c.ToTypedSlice([]any{map[string]int{"a": 1}, []byte(`{"raw":true}`)}),
	)

	var nilPtr *map[string]any
	assert.Equal(
		t,
		[]string{`{"k":2}`, "null", "null"},
		c.ToTypedSlice([]any{map[string]int{"k": 2}, nil, nilPtr}),
	)

	nullCol := NullableJSONColumn[any, map[string]any]{JSONColumn: c}
	gotPtrs, ok := nullCol.ToTypedSlice(
		[]any{map[string]int{"k": 2}, nil, nilPtr},
	).([]*string)
	require.True(t, ok)
	require.Len(t, gotPtrs, 3)
	require.NotNil(t, gotPtrs[0])
	assert.Equal(t, `{"k":2}`, *gotPtrs[0])
	assert.Nil(t, gotPtrs[1])
	assert.Nil(t, gotPtrs[2])
}
