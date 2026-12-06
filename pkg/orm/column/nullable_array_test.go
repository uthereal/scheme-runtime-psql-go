package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NullableArrayColumn_IsNull(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	assert.NotNil(t, c.IsNull())
}

func Test_NullableArrayColumn_IsNotNull(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	assert.NotNil(t, c.IsNotNull())
}

func Test_NullableArrayColumn_EqPtr(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	val := []string{"foo"}
	assert.NotNil(t, c.EqPtr(&val))
}

func Test_NullableArrayColumn_NeqPtr(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	val := []string{"foo"}
	assert.NotNil(t, c.NeqPtr(&val))
}

func Test_NullableArrayColumn_AscNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	assert.NotNil(t, c.AscNullsFirst())
}

func Test_NullableArrayColumn_AscNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	assert.NotNil(t, c.AscNullsLast())
}

func Test_NullableArrayColumn_DescNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	assert.NotNil(t, c.DescNullsFirst())
}

func Test_NullableArrayColumn_DescNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableArrayColumn[any, string]{
		Name: "a",
	}
	assert.NotNil(t, c.DescNullsLast())
}
