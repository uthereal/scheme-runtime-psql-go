package column

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
)

func Test_DecimalColumn_Gt(t *testing.T) {
	t.Parallel()

	c := DecimalColumn[any, pgtype.Numeric]{
		Name: "dec",
	}
	w := c.Gt(pgtype.Numeric{})
	assert.NotNil(t, w)
}

func Test_DecimalColumn_Gte(t *testing.T) {
	t.Parallel()

	c := DecimalColumn[any, pgtype.Numeric]{
		Name: "dec",
	}
	w := c.Gte(pgtype.Numeric{})
	assert.NotNil(t, w)
}

func Test_DecimalColumn_Lt(t *testing.T) {
	t.Parallel()

	c := DecimalColumn[any, pgtype.Numeric]{
		Name: "dec",
	}
	w := c.Lt(pgtype.Numeric{})
	assert.NotNil(t, w)
}

func Test_DecimalColumn_Lte(t *testing.T) {
	t.Parallel()

	c := DecimalColumn[any, pgtype.Numeric]{
		Name: "dec",
	}
	w := c.Lte(pgtype.Numeric{})
	assert.NotNil(t, w)
}
