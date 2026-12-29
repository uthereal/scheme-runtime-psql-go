package order_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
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

	raw := order.ColumnOrder{
		Column:    "created_at",
		Direction: contract.SortDesc,
	}

	bound := order.Bind[userModel](raw)
	bound.BindModel(userModel{})
	assert.Equal(t, raw, bound.OrderClause())

	typed, ok := bound.(order.Typed[userModel])
	assert.True(t, ok)
	assert.Equal(t, raw, typed.Clause)
	assert.Nil(t, order.Bind[userModel](nil).OrderClause())
}
