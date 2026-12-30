package relation

import (
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/grammar"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160/fields"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_NestedQueryState(t *testing.T) {
	t.Parallel()

	w := []contract.Where{where.BasicWhere{Column: "a"}}
	n := nestedQueryState{wheres: w}

	assert.Empty(t, n.GetSchemaName())
	assert.Empty(t, n.GetTableName())
	assert.Nil(t, n.GetDefaultColumns())
	assert.Nil(t, n.GetSelectedColumns())
	assert.False(t, n.IsDistinct())
	assert.Nil(t, n.GetAggregate())
	assert.Equal(t, w, n.GetWheres())
	assert.Nil(t, n.GetOrders())
	assert.Nil(t, n.GetGroups())
	assert.Nil(t, n.GetHavings())
	lim, ok := n.GetLimit()
	assert.Zero(t, lim)
	assert.False(t, ok)
	off, ok := n.GetOffset()
	assert.Zero(t, off)
	assert.False(t, ok)
	cast, typed, isArr := n.GetColumnCastAndTypedSlice("a", []any{1})
	assert.Empty(t, cast)
	assert.Equal(t, []any{1}, typed)
	assert.False(t, isArr)
	assert.Nil(t, n.GetOnConflict())
}

func Test_Relation_GetRelationQuery(t *testing.T) {
	t.Parallel()

	t.Run("nil when no factory or builder", func(t *testing.T) {
		t.Parallel()

		r := Relation[relParent, relChild, relMutator]{}
		assert.Nil(t, r.GetRelationQuery())
	})

	t.Run("nil when factory returns nil", func(t *testing.T) {
		t.Parallel()

		r := Relation[relParent, relChild, relMutator]{
			ChildQueryFactory: func(
				_ contract.DB,
			) *orm.QueryBuilder[relChild, relMutator] {
				return nil
			},
		}
		assert.Nil(t, r.GetRelationQuery())
	})

	t.Run("from factory with customizer and nil customizer ignored", func(t *testing.T) {
		t.Parallel()

		r := Relation[relParent, relChild, relMutator]{
			ChildQueryFactory: newChildQB,
		}
		r = r.Customise(nil).Customise(func(
			qb *orm.QueryBuilder[relChild, relMutator],
		) *orm.QueryBuilder[relChild, relMutator] {
			return qb.Where(
				where.Bind[*relChild](
					where.BasicWhere{Column: "name", Operator: "=", Value: "a"},
				),
			)
		})
		q := r.GetRelationQuery()
		require.NotNil(t, q)
		assert.Len(t, q.GetWheres(), 1)
	})

	t.Run("from QueryBuilder clone", func(t *testing.T) {
		t.Parallel()

		base := newChildQB(nil)
		r := Relation[relParent, relChild, relMutator]{
			QueryBuilder: base,
		}.Customise(func(
			qb *orm.QueryBuilder[relChild, relMutator],
		) *orm.QueryBuilder[relChild, relMutator] {
			return qb.Limit(5)
		})
		q := r.GetRelationQuery()
		require.NotNil(t, q)
		lim, ok := q.GetLimit()
		assert.True(t, ok)
		assert.Equal(t, uint64(5), lim)
		_, baseHasLim := base.GetLimit()
		assert.False(t, baseHasLim)
	})
}

func Test_Relation_EagerLoad(t *testing.T) {
	t.Parallel()

	parentFK := column.NumericColumn[*relChild, int64]{
		Column: column.Column[*relChild, int64]{Name: "parent_id"},
	}
	tenantFK := column.NumericColumn[*relChild, int64]{
		Column: column.Column[*relChild, int64]{Name: "tenant_id"},
	}

	t.Run("empty parents returns nil", func(t *testing.T) {
		t.Parallel()

		r := Relation[relParent, relChild, relMutator]{}
		assert.NoError(t, r.EagerLoad(t.Context(), nil, nil))
	})

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()

		parents := []relParent{{ID: 1}}
		extractLocal := func(p *relParent) any { return p.ID }
		extractFK := func(c *relChild) any { return c.ParentID }
		noopHydrate := func(_ *relParent, _ []relChild) {}

		errTests := []struct {
			name string
			rel  Relation[relParent, relChild, relMutator]
		}{
			{
				name: "missing LocalKeyExtractor",
				rel: Relation[relParent, relChild, relMutator]{
					ForeignKeyExtractor: extractFK,
					Hydrator:            noopHydrate,
					ForeignKeyColumns:   []contract.Column[*relChild]{parentFK},
					ChildQueryFactory:   newChildQB,
				},
			},
			{
				name: "missing ForeignKeyExtractor",
				rel: Relation[relParent, relChild, relMutator]{
					LocalKeyExtractor: extractLocal,
					Hydrator:          noopHydrate,
					ForeignKeyColumns: []contract.Column[*relChild]{parentFK},
					ChildQueryFactory: newChildQB,
				},
			},
			{
				name: "missing Hydrator",
				rel: Relation[relParent, relChild, relMutator]{
					LocalKeyExtractor:   extractLocal,
					ForeignKeyExtractor: extractFK,
					ForeignKeyColumns:   []contract.Column[*relChild]{parentFK},
					ChildQueryFactory:   newChildQB,
				},
			},
			{
				name: "missing ForeignKeyColumns",
				rel: Relation[relParent, relChild, relMutator]{
					LocalKeyExtractor:   extractLocal,
					ForeignKeyExtractor: extractFK,
					Hydrator:            noopHydrate,
					ChildQueryFactory:   newChildQB,
				},
			},
			{
				name: "missing query builder and factory",
				rel: Relation[relParent, relChild, relMutator]{
					LocalKeyExtractor:   extractLocal,
					ForeignKeyExtractor: extractFK,
					Hydrator:            noopHydrate,
					ForeignKeyColumns:   []contract.Column[*relChild]{parentFK},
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

	t.Run("all nil keys skip db query", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{}
		parents := []relParent{{ID: 1, Key: nil}}
		r := Relation[relParent, relChild, relMutator]{
			QueryBuilder:        newChildQB(nil),
			ForeignKeyColumns:   []contract.Column[*relChild]{parentFK},
			LocalKeyExtractor:   func(p *relParent) any { return p.Key },
			ForeignKeyExtractor: func(c *relChild) any { return c.ParentID },
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}
		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		assert.Empty(t, db.queries)
		assert.Nil(t, parents[0].Children)
	})

	t.Run("single FK happy path and nil-key isolation", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{
			queue: []*relMockRows{
				{
					records: [][]any{
						{int64(10), int64(1), int64(1), "c1"},
						{int64(11), int64(1), int64(1), "c2"},
					},
				},
			},
		}
		parents := []relParent{
			{ID: 1, Key: int64(1)},
			{ID: 2, Key: nil},
		}
		r := Relation[relParent, relChild, relMutator]{
			QueryBuilder:        newChildQB(nil),
			ForeignKeyColumns:   []contract.Column[*relChild]{parentFK},
			LocalKeyExtractor:   func(p *relParent) any { return p.Key },
			ForeignKeyExtractor: func(c *relChild) any { return c.ParentID },
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}
		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		assert.Len(t, parents[0].Children, 2)
		assert.Nil(t, parents[1].Children)
	})

	t.Run("composite FK happy path and malformed key skip", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{
			queue: []*relMockRows{
				{
					records: [][]any{
						{int64(20), int64(1), int64(100), "c1"},
					},
				},
			},
		}
		parents := []relParent{
			{ID: 1, TenantID: 100, Key: []any{int64(1), int64(100)}},
			{ID: 2, TenantID: 100, Key: []any{int64(2)}},
		}
		r := Relation[relParent, relChild, relMutator]{
			ChildQueryFactory: newChildQB,
			ForeignKeyColumns: []contract.Column[*relChild]{parentFK, tenantFK},
			LocalKeyExtractor: func(p *relParent) any { return p.Key },
			ForeignKeyExtractor: func(c *relChild) any {
				return []any{c.ParentID, c.TenantID}
			},
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}
		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		assert.Len(t, parents[0].Children, 1)
		assert.Empty(t, parents[1].Children)
	})

	t.Run("composite FK all invalid keys skips db query", func(t *testing.T) {
		t.Parallel()

		db := &relMockDB{}
		parents := []relParent{{ID: 1, Key: "not-a-slice"}}
		r := Relation[relParent, relChild, relMutator]{
			ChildQueryFactory: newChildQB,
			ForeignKeyColumns: []contract.Column[*relChild]{parentFK, tenantFK},
			LocalKeyExtractor: func(p *relParent) any { return p.Key },
			ForeignKeyExtractor: func(c *relChild) any {
				return []any{c.ParentID, c.TenantID}
			},
			Hydrator: func(p *relParent, cs []relChild) {
				p.Children = cs
			},
		}
		require.NoError(t, r.EagerLoad(t.Context(), db, parents))
		assert.Empty(t, db.queries)
	})

	t.Run("child query error wrapped", func(t *testing.T) {
		t.Parallel()

		errDB := errors.New("query failed")
		db := &relMockDB{errAtCall: map[int]error{0: errDB}}
		parents := []relParent{{ID: 1, Key: int64(1)}}
		r := Relation[relParent, relChild, relMutator]{
			ChildQueryFactory:   newChildQB,
			ForeignKeyColumns:   []contract.Column[*relChild]{parentFK},
			LocalKeyExtractor:   func(p *relParent) any { return p.Key },
			ForeignKeyExtractor: func(c *relChild) any { return c.ParentID },
			Hydrator:            func(_ *relParent, _ []relChild) {},
		}
		err := r.EagerLoad(t.Context(), db, parents)
		assert.ErrorIs(t, err, errDB)
	})
}

func Test_ToComparableKey_And_DerefValue(t *testing.T) {
	t.Parallel()

	u := uuid.New()
	pgU := pgtype.UUID{Bytes: u, Valid: true}
	now := time.Now().UTC()
	ip := netip.MustParseAddr("127.0.0.1")
	pfx := netip.MustParsePrefix("10.0.0.0/8")

	var nilInt *int
	var nilI64 *int64
	var nilI32 *int32
	var nilI16 *int16
	var nilI8 *int8
	var nilUint *uint
	var nilU64 *uint64
	var nilU32 *uint32
	var nilU16 *uint16
	var nilU8 *uint8
	var nilStr *string
	var nilBool *bool
	var nilF64 *float64
	var nilF32 *float32
	var nilIP *netip.Addr
	var nilPfx *netip.Prefix
	var nilUUID *uuid.UUID
	var nilPGUUID *pgtype.UUID
	var nilTime *time.Time

	tests := []struct {
		name string
		in   any
		want any
	}{
		{name: "nil", in: nil, want: nil},
		{name: "int ptr", in: new(1), want: 1},
		{name: "int nil", in: nilInt, want: nil},
		{name: "int64 ptr", in: new(int64(2)), want: int64(2)},
		{name: "int64 nil", in: nilI64, want: nil},
		{name: "int32 ptr", in: new(int32(3)), want: int32(3)},
		{name: "int32 nil", in: nilI32, want: nil},
		{name: "int16 ptr", in: new(int16(4)), want: int16(4)},
		{name: "int16 nil", in: nilI16, want: nil},
		{name: "int8 ptr", in: new(int8(5)), want: int8(5)},
		{name: "int8 nil", in: nilI8, want: nil},
		{name: "uint ptr", in: new(uint(6)), want: uint(6)},
		{name: "uint nil", in: nilUint, want: nil},
		{name: "uint64 ptr", in: new(uint64(7)), want: uint64(7)},
		{name: "uint64 nil", in: nilU64, want: nil},
		{name: "uint32 ptr", in: new(uint32(8)), want: uint32(8)},
		{name: "uint32 nil", in: nilU32, want: nil},
		{name: "uint16 ptr", in: new(uint16(9)), want: uint16(9)},
		{name: "uint16 nil", in: nilU16, want: nil},
		{name: "uint8 ptr", in: new(uint8(10)), want: uint8(10)},
		{name: "uint8 nil", in: nilU8, want: nil},
		{name: "string ptr", in: new("abc"), want: "abc"},
		{name: "string nil", in: nilStr, want: nil},
		{name: "bool ptr", in: new(true), want: true},
		{name: "bool nil", in: nilBool, want: nil},
		{name: "float64 ptr", in: new(1.5), want: 1.5},
		{name: "float64 nil", in: nilF64, want: nil},
		{name: "float32 ptr", in: new(float32(2.5)), want: float32(2.5)},
		{name: "float32 nil", in: nilF32, want: nil},
		{name: "netip.Addr ptr", in: &ip, want: ip},
		{name: "netip.Addr nil", in: nilIP, want: nil},
		{name: "netip.Prefix ptr", in: &pfx, want: pfx},
		{name: "netip.Prefix nil", in: nilPfx, want: nil},
		{name: "uuid ptr", in: &u, want: u},
		{name: "uuid nil", in: nilUUID, want: nil},
		{name: "pgtype.UUID ptr", in: &pgU, want: pgU},
		{name: "pgtype.UUID nil", in: nilPGUUID, want: nil},
		{name: "pgtype.UUID invalid value", in: pgtype.UUID{Valid: false}, want: nil},
		{
			name: "pgtype.UUID invalid ptr",
			in:   &pgtype.UUID{Valid: false},
			want: nil,
		},
		{name: "time ptr", in: &now, want: now},
		{name: "time nil", in: nilTime, want: nil},
		{name: "composite with nil", in: []any{1, nil}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, toComparableKey(tt.in))
		})
	}

	assert.NotEqual(
		t,
		toComparableKey([]any{"a b", "c"}),
		toComparableKey([]any{"a", "b c"}),
	)
}

func Test_Relation_ExistsNotExistsAndOrder(t *testing.T) {
	t.Parallel()

	g := grammar.NewPostgresGrammar()

	parentIDCol := column.NumericColumn[*relParent, int64]{
		Schema: "public",
		Table:  "parents",
		Name:   "id",
	}
	parentTenantCol := column.NumericColumn[*relParent, int64]{
		Schema: "public",
		Table:  "parents",
		Name:   "tenant_id",
	}
	parentMeta := contract.TableMetadata[*relParent]{
		SchemaName:     "public",
		TableName:      "parents",
		DefaultColumns: []contract.Column[*relParent]{parentIDCol},
	}
	newParentQB := func() *orm.QueryBuilder[relParent, relMutator] {
		return orm.NewQueryBuilder[relParent, relMutator](
			nil, g, parentMeta, nil, nil,
		)
	}

	childParentCol := column.NumericColumn[*relChild, int64]{
		Schema: "public",
		Table:  "children",
		Name:   "parent_id",
	}
	childTenantCol := column.NumericColumn[*relChild, int64]{
		Schema: "public",
		Table:  "children",
		Name:   "tenant_id",
	}
	childNameCol := column.StringColumn[*relChild, string]{
		Schema: "public",
		Table:  "children",
		Name:   "name",
	}

	rel := Relation[relParent, relChild, relMutator]{
		LocalKeyColumns:   []contract.Column[*relParent]{parentIDCol},
		ForeignKeyColumns: []contract.Column[*relChild]{childParentCol},
		ChildQueryFactory: newChildQB,
	}

	t.Run("Exists and NotExists compile correlated SQL", func(t *testing.T) {
		t.Parallel()

		sqlExists, args := g.CompileSelect(newParentQB().Where(rel.Exists()))
		assert.Equal(
			t,
			`SELECT "id" FROM "public"."parents" `+
				`WHERE EXISTS (SELECT * FROM "public"."children" `+
				`WHERE "public"."children"."parent_id" = "public"."parents"."id")`,
			sqlExists,
		)
		assert.Empty(t, args)

		sqlNotExists, _ := g.CompileSelect(newParentQB().Where(rel.NotExists()))
		assert.Equal(
			t,
			`SELECT "id" FROM "public"."parents" `+
				`WHERE NOT EXISTS (SELECT * FROM "public"."children" `+
				`WHERE "public"."children"."parent_id" = "public"."parents"."id")`,
			sqlNotExists,
		)
	})

	t.Run("NestedWhere precedence guard wraps multi-clause OR customizers", func(t *testing.T) {
		t.Parallel()

		withOr := rel.Customise(func(
			qb *orm.QueryBuilder[relChild, relMutator],
		) *orm.QueryBuilder[relChild, relMutator] {
			return qb.
				Where(childNameCol.Eq("alpha")).
				Where(where.Bind[*relChild](
					childNameCol.Eq("beta").WhereClause().WithBoolean(
						contract.BoolOr,
					),
				))
		})

		gotSQL, gotArgs := g.CompileSelect(newParentQB().Where(withOr.Exists()))
		assert.Equal(
			t,
			`SELECT "id" FROM "public"."parents" `+
				`WHERE EXISTS (SELECT * FROM "public"."children" `+
				`WHERE ("name" = $1 OR "name" = $2) `+
				`AND "public"."children"."parent_id" = "public"."parents"."id")`,
			gotSQL,
		)
		assert.Equal(t, []any{"alpha", "beta"}, gotArgs)
	})

	t.Run("Composite keys and AIP-160 NewRelationField", func(t *testing.T) {
		t.Parallel()

		compRel := Relation[relParent, relChild, relMutator]{
			LocalKeyColumns: []contract.Column[*relParent]{
				parentIDCol, parentTenantCol,
			},
			ForeignKeyColumns: []contract.Column[*relChild]{
				childParentCol, childTenantCol,
			},
			ChildQueryFactory: newChildQB,
		}

		fieldMap := map[string]orm.Aip160Field[*relParent]{
			"child_name": fields.NewRelationField(
				compRel, fields.NewStringField(childNameCol),
			),
		}
		qb, err := newParentQB().WhereAip160(
			`child_name = "alpha"`, nil, fieldMap,
		)
		require.NoError(t, err)

		gotSQL, gotArgs := g.CompileSelect(qb)
		assert.Equal(
			t,
			`SELECT "id" FROM "public"."parents" `+
				`WHERE EXISTS (SELECT * FROM "public"."children" `+
				`WHERE "name" = $1 `+
				`AND "public"."children"."parent_id" = "public"."parents"."id" `+
				`AND "public"."children"."tenant_id" = "public"."parents"."tenant_id")`,
			gotSQL,
		)
		assert.Equal(t, []any{"alpha"}, gotArgs)
	})

	t.Run("Order and OrderFunc with OrderByAip132", func(t *testing.T) {
		t.Parallel()

		qb, err := newParentQB().OrderByAip132(
			"child_name desc",
			map[string]orm.OrderFunc[*relParent]{
				"child_name": rel.Where(childTenantCol.Eq(7)).OrderFunc(
					childNameCol,
				),
			},
		)
		require.NoError(t, err)

		gotSQL, gotArgs := g.CompileSelect(qb)
		assert.Equal(
			t,
			`SELECT "id" FROM "public"."parents" `+
				`ORDER BY (SELECT "public"."children"."name" `+
				`FROM "public"."children" `+
				`WHERE "tenant_id" = $1 `+
				`AND "public"."children"."parent_id" = "public"."parents"."id" `+
				`LIMIT 1) DESC`,
			gotSQL,
		)
		assert.Equal(t, []any{int64(7)}, gotArgs)
	})

	t.Run("Self-referential relation aliases inner table as __scheme_rel", func(t *testing.T) {
		t.Parallel()

		selfIDCol := column.NumericColumn[*relChild, int64]{
			Schema: "public",
			Table:  "children",
			Name:   "id",
		}
		selfRel := Relation[relChild, relChild, relMutator]{
			LocalKeyColumns:   []contract.Column[*relChild]{selfIDCol},
			ForeignKeyColumns: []contract.Column[*relChild]{childParentCol},
			ChildQueryFactory: newChildQB,
		}

		outerQB := newChildQB(nil).
			Where(selfRel.WhereChildExists(childNameCol.Eq("leaf"))).
			OrderBy(selfRel.Order(childNameCol, orm.SortAsc))

		gotSQL, gotArgs := g.CompileSelect(outerQB)
		assert.Equal(
			t,
			`SELECT "id", "parent_id", "tenant_id", "name" `+
				`FROM "public"."children" `+
				`WHERE EXISTS (SELECT * FROM "public"."children" AS "__scheme_rel" `+
				`WHERE "name" = $1 `+
				`AND "__scheme_rel"."parent_id" = "public"."children"."id") `+
				`ORDER BY (SELECT "__scheme_rel"."name" `+
				`FROM "public"."children" AS "__scheme_rel" `+
				`WHERE "__scheme_rel"."parent_id" = "public"."children"."id" `+
				`LIMIT 1) ASC`,
			gotSQL,
		)
		assert.Equal(t, []any{"leaf"}, gotArgs)
	})

	t.Run("CorrelatedQueryState passthrough methods and incomplete relation", func(t *testing.T) {
		t.Parallel()

		emptyRel := Relation[relParent, relChild, relMutator]{}
		assert.Nil(
			t,
			emptyRel.Exists().WhereClause().(where.ExistsWhere).GetQuery(),
		)

		state := rel.buildCorrelatedState(
			[]relationCol{childNameCol}, true, false,
		)
		require.NotNil(t, state)
		assert.Equal(
			t,
			[]string{"id", "parent_id", "tenant_id", "name"},
			state.GetDefaultColumns(),
		)
		assert.Nil(t, state.GetOnConflict())
		cast, _, isArr := state.GetColumnCastAndTypedSlice("id", []any{int64(1)})
		assert.Equal(t, "::bigint[]", cast)
		assert.False(t, isArr)
	})
}
