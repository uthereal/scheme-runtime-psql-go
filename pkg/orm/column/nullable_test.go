package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NullableColumn_IsNull(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	assert.NotNil(t, c.IsNull())
}

func Test_NullableColumn_IsNotNull(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	assert.NotNil(t, c.IsNotNull())
}

func Test_NullableColumn_EqPtr(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	val := "foo"
	assert.NotNil(t, c.EqPtr(&val))
}

func Test_NullableColumn_NeqPtr(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	val := "foo"
	assert.NotNil(t, c.NeqPtr(&val))
}

func Test_NullableColumn_AscNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	assert.NotNil(t, c.AscNullsFirst())
}

func Test_NullableColumn_AscNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	assert.NotNil(t, c.AscNullsLast())
}

func Test_NullableColumn_DescNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	assert.NotNil(t, c.DescNullsFirst())
}

func Test_NullableColumn_DescNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableColumn[any, string]{
		Name: "c",
	}
	assert.NotNil(t, c.DescNullsLast())
}
