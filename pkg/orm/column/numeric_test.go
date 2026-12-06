package column

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NumericColumn_Gt(t *testing.T) {
	t.Parallel()

	c := NumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.Gt(10))
}

func Test_NumericColumn_Gte(t *testing.T) {
	t.Parallel()

	c := NumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.Gte(10))
}

func Test_NumericColumn_Lt(t *testing.T) {
	t.Parallel()

	c := NumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.Lt(10))
}

func Test_NumericColumn_Lte(t *testing.T) {
	t.Parallel()

	c := NumericColumn[any, int]{
		Name: "n",
	}
	assert.NotNil(t, c.Lte(10))
}
