package where_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func TestBind(t *testing.T) {
	t.Parallel()

	type userModel struct {
		ID int64
	}

	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	assert.NoError(t, ctxTimeout.Err())

	raw := where.BasicWhere{
		Column:   "id",
		Operator: contract.OpEqual,
		Value:    int64(7),
		Boolean:  contract.BoolAnd,
	}

	bound := where.Bind[userModel](raw)
	bound.BindModel(userModel{})
	assert.Equal(t, raw, bound.WhereClause())

	typed, ok := bound.(where.Typed[userModel])
	assert.True(t, ok)
	assert.Equal(t, raw, typed.Clause)
	assert.Nil(t, where.Bind[userModel](nil).WhereClause())
}
