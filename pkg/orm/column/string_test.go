package column

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
)

func Test_StringColumn_Contains(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	w1 := c.Contains("foo").WhereClause().(contract.BasicWhere)
	assert.Equal(t, "%foo%", w1.GetValue())

	w2 := c.Contains(`foo_bar%baz\qux`).WhereClause().(contract.BasicWhere)
	assert.Equal(t, `%foo\_bar\%baz\\qux%`, w2.GetValue())
}

func Test_StringColumn_ContainsFold(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	w1 := c.ContainsFold("foo").WhereClause().(contract.BasicWhere)
	assert.Equal(t, "%foo%", w1.GetValue())

	w2 := c.ContainsFold(`foo_bar%baz\qux`).WhereClause().(contract.BasicWhere)
	assert.Equal(t, `%foo\_bar\%baz\\qux%`, w2.GetValue())
}

func Test_StringColumn_HasPrefix(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	w1 := c.HasPrefix("foo").WhereClause().(contract.BasicWhere)
	assert.Equal(t, "foo%", w1.GetValue())

	w2 := c.HasPrefix(`foo_bar%baz\qux`).WhereClause().(contract.BasicWhere)
	assert.Equal(t, `foo\_bar\%baz\\qux%`, w2.GetValue())
}

func Test_StringColumn_HasSuffix(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	w1 := c.HasSuffix("foo").WhereClause().(contract.BasicWhere)
	assert.Equal(t, "%foo", w1.GetValue())

	w2 := c.HasSuffix(`foo_bar%baz\qux`).WhereClause().(contract.BasicWhere)
	assert.Equal(t, `%foo\_bar\%baz\\qux`, w2.GetValue())
}

func Test_StringColumn_Like(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	w := c.Like(`raw_%pattern\`).WhereClause().(contract.BasicWhere)
	assert.Equal(t, `raw_%pattern\`, w.GetValue())
}

func Test_StringColumn_ILike(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	w := c.ILike(`raw_%pattern\`).WhereClause().(contract.BasicWhere)
	assert.Equal(t, `raw_%pattern\`, w.GetValue())
}

func Test_StringColumn_TextSearchMatch(t *testing.T) {
	t.Parallel()

	c := StringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.TextSearchMatch("foo"))
}
