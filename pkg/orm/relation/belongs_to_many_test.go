package relation

import (
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_BelongsToMany_GetRelationQuery(t *testing.T) {
	t.Parallel()

	t.Run("nil factory", func(t *testing.T) {
		t.Parallel()

		r := BelongsToMany[relParent, relChild, relMutator]{}
		assert.Nil(t, r.GetRelationQuery())
	})

	t.Run("factory returns nil", func(t *testing.T) {
		t.Parallel()

		r := BelongsToMany[relParent, relChild, relMutator]{
			ChildQueryFactory: func(
				_ contract.DB,
			) *orm.QueryBuilder[relChild, relMutator] {
				return nil
			},
		}.Where(where.BasicWhere{Column: "name"})
		assert.Nil(t, r.GetRelationQuery())
	})

	t.Run("where and constrain clone without mutating original", func(t *testing.T) {
		t.Parallel()

		base := BelongsToMany[relParent, relChild, relMutator]{
			ChildQueryFactory: newChildQB,
		}
		constrained := base.
			Customise(nil).
			Where(where.BasicWhere{Column: "name", Operator: "=", Value: "a"}).
			Constrain(func(
				qb *orm.QueryBuilder[relChild, relMutator],
			) *orm.QueryBuilder[relChild, relMutator] {
				return qb.Limit(3)
			})

		assert.Empty(t, base.Customizers)
		q := constrained.GetRelationQuery()
		require.NotNil(t, q)
		assert.Len(t, q.GetWheres(), 1)
		lim, ok := q.GetLimit()
		assert.True(t, ok)
		assert.Equal(t, uint64(3), lim)
	})
}

func Test_BelongsToMany_EagerLoad(t *testing.T) {
	t.Parallel()

	childIDCol := column.NumericColumn[relChild, int64]{
		Column: column.Column[relChild, int64]{Name: "id"},
	}

	t.Run("empty parents", func(t *testing.T) {
		t.Parallel()

		r := BelongsToMany[relParent, relChild, relMutator]{}
		assert.NoError(t, r.EagerLoad(t.Context(), nil, nil))
	})

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()

		parents := []relParent{{ID: 1}}
		extractParentID := func(p *relParent) any { return p.ID }
		extractChildID := func(c *relChild) any { return c.ID }
		noopHydrate := func(_ *relParent, _ []relChild) {}

		errTests := []struct {
			name string
			rel  BelongsToMany[relParent, relChild, relMutator]
		}{
			{
				name: "missing LocalKeyExtractor",
				rel: BelongsToMany[relParent, relChild, relMutator]{
					ChildQueryFactory:     newChildQB,
					ChildForeignKeyColumn: childIDCol,
					ChildKeyExtractor:     extractChildID,
					Hydrator:              noopHydrate,
				},
			},
			{
				name: "missing ChildQueryFactory",
				rel: BelongsToMany[relParent, relChild, relMutator]{
					LocalKeyExtractor:     extractParentID,
					ChildForeignKeyColumn: childIDCol,
					ChildKeyExtractor:     extractChildID,
					Hydrator:              noopHydrate,
				},
			},
			{
				name: "missing ChildForeignKeyColumn",
				rel: BelongsToMany[relParent, relChild, relMutator]{
					LocalKeyExtractor: extractParentID,
					ChildQueryFactory: newChildQB,
					ChildKeyExtractor: extractChildID,
					Hydrator:          noopHydrate,
				},
			},
			{
				name: "missing ChildKeyExtractor",
				rel: BelongsToMany[relParent, relChild, relMutator]{
					LocalKeyExtractor:     extractParentID,
					ChildQueryFactory:     newChildQB,
					ChildForeignKeyColumn: childIDCol,
					Hydrator:              noopHydrate,
				},
			},
			{
				name: "missing Hydrator",
				rel: BelongsToMany[relParent, relChild, relMutator]{
					LocalKeyExtractor:     extractParentID,
					ChildQueryFactory:     newChildQB,
					ChildForeignKeyColumn: childIDCol,
					ChildKeyExtractor:     extractChildID,
				},
			},
		}

		for _, tt := range errTests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				err := tt.rel.EagerLoad(t.Context(), &relMockDB{}, parents)
				assert.Error(t, err)
			})
		}
	})

	t.Run("all nil local keys skips pivot query", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{}
		parents := []relParent{{ID: 1, Key: nil}}
		r := BelongsToMany[relParent, relChild, relMutator]{
			PivotSchema:             "public",
			PivotTable:              "parent_children",
			PivotForeignKeyToParent: "parent_id",
			PivotForeignKeyToChild:  "child_id",
			ChildForeignKeyColumn:   childIDCol,
			ChildQueryFactory:       newChildQB,
			LocalKeyExtractor:       func(p *relParent) any { return p.Key },
			ChildKeyExtractor:       func(c *relChild) any { return c.ID },
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}
		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		assert.Empty(t, db.queries)
		assert.Nil(t, parents[0].Children)
	})

	t.Run("happy path with quoted pivot and overlapping children", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{
			queue: []*relMockRows{
				{
					records: [][]any{
						{int64(1), int64(10)},
						{int64(1), int64(20)},
						{int64(2), int64(10)},
						{nil, int64(30)},
					},
				},
				{
					records: [][]any{
						{int64(10), int64(1), int64(1), "shared"},
						{int64(20), int64(1), int64(1), "only-p1"},
					},
				},
			},
		}
		parents := []relParent{{ID: 1}, {ID: 2}}
		r := BelongsToMany[relParent, relChild, relMutator]{
			PivotSchema:             "tenant",
			PivotTable:              "parent_children",
			PivotForeignKeyToParent: "parent_id",
			PivotForeignKeyToChild:  "child_id",
			ChildForeignKeyColumn:   childIDCol,
			ChildQueryFactory:       newChildQB,
			LocalKeyExtractor:       func(p *relParent) any { return p.ID },
			ChildKeyExtractor:       func(c *relChild) any { return c.ID },
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}.Where(where.BasicWhere{Column: "name", Operator: "!=", Value: "x"})

		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		require.Len(t, db.queries, 2)
		assert.Equal(
			t,
			`SELECT "parent_id", "child_id" FROM "tenant"."parent_children" WHERE "parent_id" = ANY($1)`,
			db.queries[0],
		)
		assert.Len(t, parents[0].Children, 2)
		assert.Len(t, parents[1].Children, 1)
		assert.Equal(t, "shared", parents[1].Children[0].Name)
	})

	t.Run("empty pivot result hydrates nil without child query", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{queue: []*relMockRows{{}}}
		parents := []relParent{{ID: 1}}
		r := BelongsToMany[relParent, relChild, relMutator]{
			PivotTable:              "public.parent_children",
			PivotForeignKeyToParent: "parent_id",
			PivotForeignKeyToChild:  "child_id",
			ChildForeignKeyColumn:   childIDCol,
			ChildQueryFactory:       newChildQB,
			LocalKeyExtractor:       func(p *relParent) any { return p.ID },
			ChildKeyExtractor:       func(c *relChild) any { return c.ID },
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}
		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		assert.Len(t, db.queries, 1)
		assert.Nil(t, parents[0].Children)
	})

	t.Run("pivot and child error paths", func(t *testing.T) {
		t.Parallel()

		errPivot := errors.New("pivot failed")
		errScan := errors.New("scan failed")
		errRows := errors.New("rows failed")
		errChild := errors.New("child failed")

		baseRel := BelongsToMany[relParent, relChild, relMutator]{
			PivotTable:              "parent_children",
			PivotForeignKeyToParent: "parent_id",
			PivotForeignKeyToChild:  "child_id",
			ChildForeignKeyColumn:   childIDCol,
			ChildQueryFactory:       newChildQB,
			LocalKeyExtractor:       func(p *relParent) any { return p.ID },
			ChildKeyExtractor:       func(c *relChild) any { return c.ID },
			Hydrator:                func(_ *relParent, _ []relChild) {},
		}

		dbPivotFail := &relMockDB{errAtCall: map[int]error{0: errPivot}}
		assert.ErrorIs(
			t,
			baseRel.EagerLoad(t.Context(), dbPivotFail, []relParent{{ID: 1}}),
			errPivot,
		)

		dbScanFail := &relMockDB{
			queue: []*relMockRows{
				{
					records: [][]any{{int64(1), int64(2)}},
					errScan: errScan,
				},
			},
		}
		assert.ErrorIs(
			t,
			baseRel.EagerLoad(t.Context(), dbScanFail, []relParent{{ID: 1}}),
			errScan,
		)

		dbRowsFail := &relMockDB{queue: []*relMockRows{{errRows: errRows}}}
		assert.ErrorIs(
			t,
			baseRel.EagerLoad(t.Context(), dbRowsFail, []relParent{{ID: 1}}),
			errRows,
		)

		dbChildFail := &relMockDB{
			queue: []*relMockRows{
				{records: [][]any{{int64(1), int64(10)}}},
			},
			errAtCall: map[int]error{1: errChild},
		}
		assert.ErrorIs(
			t,
			baseRel.EagerLoad(t.Context(), dbChildFail, []relParent{{ID: 1}}),
			errChild,
		)

		nilFactoryRel := baseRel
		nilFactoryRel.ChildQueryFactory = func(
			_ contract.DB,
		) *orm.QueryBuilder[relChild, relMutator] {
			return nil
		}
		dbNilQB := &relMockDB{
			queue: []*relMockRows{{records: [][]any{{int64(1), int64(10)}}}},
		}
		assert.Error(
			t,
			nilFactoryRel.EagerLoad(t.Context(), dbNilQB, []relParent{{ID: 1}}),
		)
	})
}

func Test_NormalizeKey(t *testing.T) {
	t.Parallel()

	u := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	tests := []struct {
		name string
		in   any
		want any
	}{
		{name: "nil", in: nil, want: nil},
		{name: "int", in: int(1), want: int64(1)},
		{name: "int32", in: int32(2), want: int64(2)},
		{name: "int16", in: int16(3), want: int64(3)},
		{name: "int8", in: int8(4), want: int64(4)},
		{name: "uint", in: uint(5), want: int64(5)},
		{name: "uint64 small", in: uint64(6), want: int64(6)},
		{name: "uint64 large", in: uint64(math.MaxUint64), want: uint64(math.MaxUint64)},
		{name: "uint32", in: uint32(7), want: int64(7)},
		{name: "uint16", in: uint16(8), want: int64(8)},
		{name: "uint8", in: uint8(9), want: int64(9)},
		{name: "raw uuid bytes", in: [16]byte(u), want: u.String()},
		{name: "uuid.UUID", in: u, want: u.String()},
		{name: "pgtype.UUID valid", in: pgtype.UUID{Bytes: u, Valid: true}, want: u.String()},
		{name: "pgtype.UUID invalid", in: pgtype.UUID{Valid: false}, want: nil},
		{name: "stringer preserves case", in: relStringer{s: "AbC"}, want: "AbC"},
		{name: "string preserves case", in: "AbC", want: "AbC"},
		{name: "passthrough bool", in: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, normalizeKey(tt.in))
		})
	}
}
