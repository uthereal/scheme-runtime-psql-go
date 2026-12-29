package column

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_Column_Methods(t *testing.T) {
	t.Parallel()

	c := Column[any, string]{Name: "id"}
	assert.Equal(t, "id", c.ColumnName())
	assert.False(t, c.IsArray())
	assert.Equal(t, "", c.BindType())

	asc, ok := c.Asc().OrderClause().(order.ColumnOrder)
	require.True(t, ok)
	assert.Equal(t, "id", asc.Column)
	assert.Equal(t, contract.SortAsc, asc.Direction)

	desc, ok := c.Desc().OrderClause().(order.ColumnOrder)
	require.True(t, ok)
	assert.Equal(t, "id", desc.Column)
	assert.Equal(t, contract.SortDesc, desc.Direction)

	eq, ok := c.Eq("foo").WhereClause().(where.BasicWhere)
	require.True(t, ok)
	assert.Equal(t, contract.OpEqual, eq.Operator)
	assert.Equal(t, "foo", eq.Value)

	neq, ok := c.Neq("foo").WhereClause().(where.BasicWhere)
	require.True(t, ok)
	assert.Equal(t, contract.OpNotEqual, neq.Operator)
	assert.Equal(t, "foo", neq.Value)

	inW, ok := c.In("foo", "bar").WhereClause().(where.InWhere)
	require.True(t, ok)
	assert.False(t, inW.Not)
	assert.Equal(t, []any{"foo", "bar"}, inW.Values)

	notInW, ok := c.NotIn("foo", "bar").WhereClause().(where.InWhere)
	require.True(t, ok)
	assert.True(t, notInW.Not)
	assert.Equal(t, []any{"foo", "bar"}, notInW.Values)

	q := mockQueryStateProvider[string]{}
	inQ, ok := c.InQuery(q).WhereClause().(where.SubQueryWhere)
	require.True(t, ok)
	assert.Equal(t, contract.OpIn, inQ.Operator)
	assert.Equal(t, q, inQ.Query)

	notInQ, ok := c.NotInQuery(q).WhereClause().(where.SubQueryWhere)
	require.True(t, ok)
	assert.Equal(t, contract.OpNotIn, notInQ.Operator)
	assert.Equal(t, q, notInQ.Query)

	between, ok := c.Between("a", "z").WhereClause().(where.BetweenWhere)
	require.True(t, ok)
	assert.False(t, between.Not)
	assert.Equal(t, "a", between.Min)
	assert.Equal(t, "z", between.Max)

	notBetween, ok := c.NotBetween("a", "z").WhereClause().(where.BetweenWhere)
	require.True(t, ok)
	assert.True(t, notBetween.Not)
	assert.Equal(t, "a", notBetween.Min)
	assert.Equal(t, "z", notBetween.Max)
}

func Test_Column_PostgresCast(t *testing.T) {
	t.Parallel()

	type customType struct{}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "string", got: Column[any, string]{}.PostgresCast(), want: "::text[]"},
		{name: "int", got: Column[any, int]{}.PostgresCast(), want: "::integer[]"},
		{name: "int32", got: Column[any, int32]{}.PostgresCast(), want: "::integer[]"},
		{name: "int64", got: Column[any, int64]{}.PostgresCast(), want: "::bigint[]"},
		{name: "int16", got: Column[any, int16]{}.PostgresCast(), want: "::smallint[]"},
		{name: "int8", got: Column[any, int8]{}.PostgresCast(), want: "::smallint[]"},
		{name: "uint", got: Column[any, uint]{}.PostgresCast(), want: "::bigint[]"},
		{name: "uint64", got: Column[any, uint64]{}.PostgresCast(), want: "::bigint[]"},
		{name: "uint32", got: Column[any, uint32]{}.PostgresCast(), want: "::integer[]"},
		{name: "uint16", got: Column[any, uint16]{}.PostgresCast(), want: "::smallint[]"},
		{name: "uint8", got: Column[any, uint8]{}.PostgresCast(), want: "::smallint[]"},
		{name: "bool", got: Column[any, bool]{}.PostgresCast(), want: "::boolean[]"},
		{name: "float32", got: Column[any, float32]{}.PostgresCast(), want: "::real[]"},
		{
			name: "float64",
			got:  Column[any, float64]{}.PostgresCast(),
			want: "::double precision[]",
		},
		{
			name: "time",
			got:  Column[any, time.Time]{}.PostgresCast(),
			want: "::timestamp with time zone[]",
		},
		{
			name: "duration",
			got:  Column[any, time.Duration]{}.PostgresCast(),
			want: "::interval[]",
		},
		{
			name: "interval",
			got:  Column[any, pgtype.Interval]{}.PostgresCast(),
			want: "::interval[]",
		},
		{
			name: "interval ptr",
			got:  Column[any, *pgtype.Interval]{}.PostgresCast(),
			want: "::interval[]",
		},
		{
			name: "numeric",
			got:  Column[any, pgtype.Numeric]{}.PostgresCast(),
			want: "::numeric[]",
		},
		{
			name: "point",
			got:  Column[any, pgtype.Point]{}.PostgresCast(),
			want: "::point[]",
		},
		{
			name: "bits",
			got:  Column[any, pgtype.Bits]{}.PostgresCast(),
			want: "::varbit[]",
		},
		{
			name: "bytea",
			got:  Column[any, []byte]{}.PostgresCast(),
			want: "::bytea[]",
		},
		{
			name: "inet",
			got:  Column[any, netip.Addr]{}.PostgresCast(),
			want: "::inet[]",
		},
		{
			name: "inet ptr",
			got:  Column[any, *netip.Addr]{}.PostgresCast(),
			want: "::inet[]",
		},
		{
			name: "cidr",
			got:  Column[any, netip.Prefix]{}.PostgresCast(),
			want: "::cidr[]",
		},
		{
			name: "cidr ptr",
			got:  Column[any, *netip.Prefix]{}.PostgresCast(),
			want: "::cidr[]",
		},
		{
			name: "macaddr",
			got:  Column[any, net.HardwareAddr]{}.PostgresCast(),
			want: "::macaddr[]",
		},
		{
			name: "macaddr ptr",
			got:  Column[any, *net.HardwareAddr]{}.PostgresCast(),
			want: "::macaddr[]",
		},
		{
			name: "uuid",
			got:  Column[any, uuid.UUID]{}.PostgresCast(),
			want: "::uuid[]",
		},
		{
			name: "default fallback",
			got:  Column[any, customType]{}.PostgresCast(),
			want: "::text[]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.got)
		})
	}
}

func Test_Column_ToTypedSlice(t *testing.T) {
	t.Parallel()

	c := Column[any, netip.Addr]{Name: "ip"}
	ip1 := netip.MustParseAddr("192.168.1.1")
	ip2 := netip.MustParseAddr("10.0.0.1")
	var nilIP *netip.Addr

	assert.Equal(t, []netip.Addr{ip1, ip2}, c.ToTypedSlice([]any{ip1, ip2}))
	assert.Equal(
		t,
		[]*netip.Addr{&ip1, &ip2, nil},
		c.ToTypedSlice([]any{&ip1, ip2, nil}),
	)
	assert.Equal(
		t,
		[]netip.Addr{ip1, {}, ip2, {}},
		c.ToTypedSlice([]any{ip1, nil, &ip2, nilIP}),
	)
	assert.Equal(t, []netip.Addr{}, c.ToTypedSlice([]any{}))
}

func Test_Column_QualifiedAndComparisons(t *testing.T) {
	t.Parallel()

	left := UUIDColumn[any]{
		Column: Column[any, uuid.UUID]{
			Schema: "gateway_global",
			Table:  "translations",
			Name:   "id",
		},
	}
	right := NullableUUIDColumn[any]{
		UUIDColumn: UUIDColumn[any]{
			Column: Column[any, uuid.UUID]{
				Schema: "gateway_global",
				Table:  "items",
				Name:   "name_translation_id",
			},
		},
	}

	assert.Equal(
		t, "gateway_global.translations.id", left.QualifiedColumnName(),
	)
	assert.Equal(
		t, "gateway_global.items.name_translation_id",
		right.QualifiedColumnName(),
	)
	assert.Equal(
		t,
		"items.id",
		Column[any, int64]{Table: "items", Name: "id"}.QualifiedColumnName(),
	)
	assert.Equal(
		t,
		"id",
		Column[any, int64]{Name: "id"}.QualifiedColumnName(),
	)

	tests := []struct {
		name string
		got  contract.ModelWhere[any]
		op   contract.ComparisonOperator
	}{
		{name: "EqColumn", got: left.EqColumn(right), op: contract.OpEqual},
		{name: "NeqColumn", got: left.NeqColumn(right), op: contract.OpNotEqual},
		{name: "GtColumn", got: left.GtColumn(right), op: contract.OpGreaterThan},
		{
			name: "GteColumn",
			got:  left.GteColumn(right),
			op:   contract.OpGreaterThanOrEqual,
		},
		{name: "LtColumn", got: left.LtColumn(right), op: contract.OpLessThan},
		{
			name: "LteColumn",
			got:  left.LteColumn(right),
			op:   contract.OpLessThanOrEqual,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cw, ok := tt.got.WhereClause().(where.ColumnWhere)
			assert.True(t, ok)
			assert.Equal(t, "gateway_global.translations.id", cw.First)
			assert.Equal(t, tt.op, cw.Operator)
			assert.Equal(t, "gateway_global.items.name_translation_id", cw.Second)
			assert.Equal(t, contract.BoolAnd, cw.Boolean)
		})
	}

	assert.Equal(
		t,
		order.ColumnOrder{Column: "id", Direction: contract.SortAsc},
		left.Order(contract.SortAsc).OrderClause(),
	)
	assert.Equal(
		t,
		order.ColumnOrder{
			Column:    "name_translation_id",
			Direction: contract.SortDesc,
		},
		right.Order(contract.SortDesc).OrderClause(),
	)
}
