package column

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_UUIDColumn_PostgresCast(t *testing.T) {
	t.Parallel()

	c := UUIDColumn[any]{
		Column: Column[any, uuid.UUID]{Name: "id"},
	}
	assert.Equal(t, "::uuid[]", c.PostgresCast())
}

func Test_UUIDColumn_ToTypedSlice(t *testing.T) {
	t.Parallel()

	c := UUIDColumn[any]{
		Column: Column[any, uuid.UUID]{Name: "id"},
	}

	u1 := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	u2 := uuid.MustParse("123e4567-e89b-12d3-a456-426614174001")
	s1 := u1.String()
	var nilStr *string
	var nilUUID *uuid.UUID
	var nilStringer *stringerVal
	strObj := stringerVal{text: u2.String()}

	assert.Equal(t, []uuid.UUID{}, c.ToTypedSlice([]any{}))
	assert.Equal(
		t,
		[]uuid.UUID{u1, u2, u1, u2, uuid.Nil, uuid.Nil},
		c.ToTypedSlice([]any{u1, &u2, s1, &strObj, nilStr, "bad"}),
	)

	gotPtrs, ok := c.ToTypedSlice([]any{
		&u1, u2, s1, &s1, nilStr, nilUUID, nilStringer, &strObj, nil, "bad", 42,
	}).([]*uuid.UUID)
	require.True(t, ok)
	require.Len(t, gotPtrs, 11)
	assert.Equal(t, &u1, gotPtrs[0])
	assert.Equal(t, &u2, gotPtrs[1])
	assert.Equal(t, &u1, gotPtrs[2])
	assert.Equal(t, &u1, gotPtrs[3])
	assert.Nil(t, gotPtrs[4])
	assert.Nil(t, gotPtrs[5])
	assert.Nil(t, gotPtrs[6])
	assert.Equal(t, &u2, gotPtrs[7])
	assert.Nil(t, gotPtrs[8])
	assert.Nil(t, gotPtrs[9])
	assert.Nil(t, gotPtrs[10])
}

func Test_UUIDColumn_Comparisons(t *testing.T) {
	t.Parallel()

	c := UUIDColumn[any]{
		Column: Column[any, uuid.UUID]{Name: "id"},
	}
	u := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	tests := []struct {
		name   string
		cond   contract.ModelWhere[any]
		wantOp contract.ComparisonOperator
	}{
		{name: "Gt", cond: c.Gt(u), wantOp: contract.OpGreaterThan},
		{name: "Gte", cond: c.Gte(u), wantOp: contract.OpGreaterThanOrEqual},
		{name: "Lt", cond: c.Lt(u), wantOp: contract.OpLessThan},
		{name: "Lte", cond: c.Lte(u), wantOp: contract.OpLessThanOrEqual},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			bw, ok := tt.cond.WhereClause().(where.BasicWhere)
			require.True(t, ok)
			assert.Equal(t, "id", bw.Column)
			assert.Equal(t, tt.wantOp, bw.Operator)
			assert.Equal(t, u, bw.Value)
			assert.Equal(t, contract.BoolAnd, bw.Boolean)
		})
	}
}
