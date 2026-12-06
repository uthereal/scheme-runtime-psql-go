package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NullableStringColumn_IsNull(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.IsNull())
}

func Test_NullableStringColumn_IsNotNull(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.IsNotNull())
}

func Test_NullableStringColumn_EqPtr(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	val := "foo"
	assert.NotNil(t, c.EqPtr(&val))
}

func Test_NullableStringColumn_NeqPtr(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	val := "foo"
	assert.NotNil(t, c.NeqPtr(&val))
}

func Test_NullableStringColumn_AscNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.AscNullsFirst())
}

func Test_NullableStringColumn_AscNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.AscNullsLast())
}

func Test_NullableStringColumn_DescNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.DescNullsFirst())
}

func Test_NullableStringColumn_DescNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableStringColumn[any, string]{
		Name: "s",
	}
	assert.NotNil(t, c.DescNullsLast())
}
