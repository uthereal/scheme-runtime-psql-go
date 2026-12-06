package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_GeoColumn_Overlaps(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.Overlaps("foo"))
}

func Test_GeoColumn_Contains(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.Contains("foo"))
}

func Test_GeoColumn_ContainedBy(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.ContainedBy("foo"))
}

func Test_GeoColumn_StrictLeft(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.StrictLeft("foo"))
}

func Test_GeoColumn_StrictRight(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.StrictRight("foo"))
}

func Test_GeoColumn_Below(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.Below("foo"))
}

func Test_GeoColumn_Above(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.Above("foo"))
}

func Test_GeoColumn_Distance(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.Distance("foo"))
}

func Test_GeoColumn_ClosestProx(t *testing.T) {
	t.Parallel()

	c := GeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.ClosestProx("foo"))
}

func Test_NullableGeoColumn_IsNull(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.IsNull())
}

func Test_NullableGeoColumn_IsNotNull(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.IsNotNull())
}

func Test_NullableGeoColumn_EqPtr(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	val := "foo"
	assert.NotNil(t, c.EqPtr(&val))
}

func Test_NullableGeoColumn_NeqPtr(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	val := "foo"
	assert.NotNil(t, c.NeqPtr(&val))
}

func Test_NullableGeoColumn_AscNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.AscNullsFirst())
}

func Test_NullableGeoColumn_AscNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.AscNullsLast())
}

func Test_NullableGeoColumn_DescNullsFirst(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.DescNullsFirst())
}

func Test_NullableGeoColumn_DescNullsLast(t *testing.T) {
	t.Parallel()

	c := NullableGeoColumn[any, string]{
		Name: "g",
	}
	assert.NotNil(t, c.DescNullsLast())
}
