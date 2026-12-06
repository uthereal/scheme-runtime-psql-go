package column

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_TimestampColumn_Gt(t *testing.T) {
	t.Parallel()

	c := TimestampColumn[any, time.Time]{
		Name: "t",
	}
	assert.NotNil(t, c.Gt(time.Now()))
}

func Test_TimestampColumn_Gte(t *testing.T) {
	t.Parallel()

	c := TimestampColumn[any, time.Time]{
		Name: "t",
	}
	assert.NotNil(t, c.Gte(time.Now()))
}

func Test_TimestampColumn_Lt(t *testing.T) {
	t.Parallel()

	c := TimestampColumn[any, time.Time]{
		Name: "t",
	}
	assert.NotNil(t, c.Lt(time.Now()))
}

func Test_TimestampColumn_Lte(t *testing.T) {
	t.Parallel()

	c := TimestampColumn[any, time.Time]{
		Name: "t",
	}
	assert.NotNil(t, c.Lte(time.Now()))
}
