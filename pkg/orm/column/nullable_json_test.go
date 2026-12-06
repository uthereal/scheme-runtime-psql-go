package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NullableJSONColumn_IsNull(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	assert.NotNil(t, c.IsNull())
}

func Test_NullableJSONColumn_IsNotNull(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	assert.NotNil(t, c.IsNotNull())
}

func Test_NullableJSONColumn_EqPtr(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	mapKeyToValue := map[string]any{"foo": "bar"}
	assert.NotNil(t, c.EqPtr(&mapKeyToValue))
}

func Test_NullableJSONColumn_NeqPtr(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	mapKeyToValue := map[string]any{"foo": "bar"}
	assert.NotNil(t, c.NeqPtr(&mapKeyToValue))
}

func Test_NullableJSONColumn_AscNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	assert.NotNil(t, c.AscNullsFirst())
}

func Test_NullableJSONColumn_AscNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	assert.NotNil(t, c.AscNullsLast())
}

func Test_NullableJSONColumn_DescNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	assert.NotNil(t, c.DescNullsFirst())
}

func Test_NullableJSONColumn_DescNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableJSONColumn[any, map[string]any]{
		Name: "j",
	}
	assert.NotNil(t, c.DescNullsLast())
}
