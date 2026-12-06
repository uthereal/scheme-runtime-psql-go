package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NullableNumericColumn_IsNull(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.IsNull())
}

func Test_NullableNumericColumn_IsNotNull(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.IsNotNull())
}

func Test_NullableNumericColumn_EqPtr(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	val := 10
	assert.NotNil(t, c.EqPtr(&val))
}

func Test_NullableNumericColumn_NeqPtr(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	val := 10
	assert.NotNil(t, c.NeqPtr(&val))
}

func Test_NullableNumericColumn_AscNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.AscNullsFirst())
}

func Test_NullableNumericColumn_AscNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.AscNullsLast())
}

func Test_NullableNumericColumn_DescNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.DescNullsFirst())
}

func Test_NullableNumericColumn_DescNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.DescNullsLast())
}

func Test_NullableNumericColumn_BindType(t *testing.T) {
	t.Parallel()

	c := NullableNumericColumn[any, int]{
		Name: "n",
	}
	assert.Equal(t, 0, c.BindType())
}
