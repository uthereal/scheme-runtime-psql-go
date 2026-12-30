package orm

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.einride.tech/aip/pagination"
	freightv1 "go.einride.tech/aip/proto/gen/einride/example/freight/v1"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/grammar"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160/fields"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/order"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// dummyDecimalSubject is a dummy decimal subject for testing.
type dummyDecimalSubject struct{}

// Eq performs an equal comparison.
func (d dummyDecimalSubject) Eq(
	val pgtype.Numeric,
) contract.ModelWhere[*testModel] {
	return where.Bind[*testModel](where.BasicWhere{
		Column:   "price",
		Operator: contract.OpEqual,
		Value:    val,
	})
}

// Neq performs a not-equal comparison.
func (d dummyDecimalSubject) Neq(
	val pgtype.Numeric,
) contract.ModelWhere[*testModel] {
	return where.Bind[*testModel](where.BasicWhere{
		Column:   "price",
		Operator: contract.OpNotEqual,
		Value:    val,
	})
}

// Gt performs a greater-than comparison.
func (d dummyDecimalSubject) Gt(
	val pgtype.Numeric,
) contract.ModelWhere[*testModel] {
	return where.Bind[*testModel](where.BasicWhere{
		Column:   "price",
		Operator: contract.OpGreaterThan,
		Value:    val,
	})
}

// Gte performs a greater-than-or-equal comparison.
func (d dummyDecimalSubject) Gte(
	val pgtype.Numeric,
) contract.ModelWhere[*testModel] {
	return where.Bind[*testModel](where.BasicWhere{
		Column:   "price",
		Operator: contract.OpGreaterThanOrEqual,
		Value:    val,
	})
}

// Lt performs a less-than comparison.
func (d dummyDecimalSubject) Lt(
	val pgtype.Numeric,
) contract.ModelWhere[*testModel] {
	return where.Bind[*testModel](where.BasicWhere{
		Column:   "price",
		Operator: contract.OpLessThan,
		Value:    val,
	})
}

// Lte performs a less-than-or-equal comparison.
func (d dummyDecimalSubject) Lte(
	val pgtype.Numeric,
) contract.ModelWhere[*testModel] {
	return where.Bind[*testModel](where.BasicWhere{
		Column:   "price",
		Operator: contract.OpLessThanOrEqual,
		Value:    val,
	})
}

func Test_QueryBuilder_ColumnsAST(t *testing.T) {
	t.Parallel()

	// 1. Base Column Check
	eqCond := testSchema.Email.Eq(
		"test@example.com",
	).WhereClause().(where.BasicWhere)
	assert.Equal(t, "email", eqCond.Column)
	assert.Equal(t, contract.OpEqual, eqCond.Operator)
	assert.Equal(t, "test@example.com", eqCond.Value)

	inCond := testSchema.Email.In("a", "b").WhereClause().(where.InWhere)
	assert.Equal(t, "email", inCond.Column)
	require.Len(t, inCond.Values, 2)
	assert.Equal(t, "a", inCond.Values[0])
	assert.Equal(t, "b", inCond.Values[1])
	assert.False(t, inCond.Not)

	// 2. Nullable Pointer Checks (EqPtr / NeqPtr)
	someAge := 25
	ageCondVal := testSchema.Age.EqPtr(&someAge).WhereClause().(where.BasicWhere)
	assert.Equal(t, "age", ageCondVal.Column)
	assert.Equal(t, contract.OpEqual, ageCondVal.Operator)
	assert.Equal(t, 25, ageCondVal.Value)

	// 3. String wildcard methods
	containsCond := testSchema.Email.Contains(
		"example",
	).WhereClause().(where.BasicWhere)
	assert.Equal(t, contract.OpLike, containsCond.Operator)
	assert.Equal(t, "%example%", containsCond.Value)

	prefixCond := testSchema.Email.HasPrefix(
		"admin",
	).WhereClause().(where.BasicWhere)
	assert.Equal(t, contract.OpLike, prefixCond.Operator)
	assert.Equal(t, "admin%", prefixCond.Value)
}

func Test_QueryBuilder_TerminalExecutions(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// 1. Test Get & Dynamic Hydration via Reflection
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
			{int64(2), "bob@example.com"},
		},
	}
	db := &mockDb{queryRows: mRows}

	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)

	results, err := qb.Where(testSchema.ID.Gt(1)).Get(ctx)
	require.NoError(t, err)
	require.Len(t, results, 2)

	assert.Equal(t, int64(1), results[0].ID)
	assert.Equal(t, "alice@example.com", results[0].Email)
	assert.Equal(t, int64(2), results[1].ID)
	assert.Equal(t, "bob@example.com", results[1].Email)

	// 2. Test Count aggregate scan
	db.queryRowValue = &mockRow{value: int64(42)}
	count, err := qb.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(42), count)

	// 3. Test Exists Check
	exists, err := qb.Exists(ctx)
	require.NoError(t, err)
	assert.True(t, exists)

	// 4. Test Paginate checks
	mRowsPagination := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "p1@example.com"},
			{int64(11), "p2@example.com"},
			{int64(12), "p3@example.com"},
		},
	}
	db.queryRows = mRowsPagination
	paginated, err := qb.Paginate(ctx, 2, 0)
	require.NoError(t, err)
	assert.True(t, paginated.HasMore)
	require.Len(t, paginated.Items, 2)
}

func Test_QueryBuilder_TerminalExecutions_ErrorPaths(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// 1. Test Exists error path when Count fails
	db := &mockDb{
		queryRowValue: &mockRow{err: errors.New("mock count error")},
	}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	exists, err := qb.Exists(ctx)
	assert.Error(t, err)
	assert.False(t, exists)
	assert.Contains(t, err.Error(), "mock count error")

	// 2. Test Get error path when rows.Err() fails
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
		},
		errRows: errors.New("mock rows.Err error"),
	}
	dbFail := &mockDb{queryRows: mRows}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbFail.Get(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mock rows.Err error")

	// 3. Test PaginateAip158 error path when cloned.Get fails
	dbGetFail := &mockDb{errQuery: errors.New("mock query error")}
	qbGetFail := NewQueryBuilder[testModel, testMutator](
		dbGetFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	req := &freightv1.ListShippersRequest{PageSize: 5}
	_, err = qbGetFail.PaginateAip158(ctx, req, 10)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mock query error")

	// 4. Test Get scan error
	mRowsScanFail := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{"not-an-int", "alice@example.com"},
		},
	}
	dbGetScanFail := &mockDb{queryRows: mRowsScanFail}
	qbGetScanFail := NewQueryBuilder[testModel, testMutator](
		dbGetScanFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbGetScanFail.Get(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed scanning database row")

	// 5. Test PaginateAip158 token parsing error
	qbToken := NewQueryBuilder[testModel, testMutator](
		&mockDb{},
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	reqTokenFail := &freightv1.ListShippersRequest{
		PageSize:  2,
		PageToken: "invalid-token",
	}
	_, err = qbToken.PaginateAip158(ctx, reqTokenFail, 10)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse page token")
}

func Test_QueryBuilder_PaginateAip158(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	db := &mockDb{}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)

	// 1. First Page - mock DB has more records than PageSize
	mRows1 := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "p1@example.com"},
			{int64(11), "p2@example.com"},
			{int64(12), "p3@example.com"},
		},
	}
	db.queryRows = mRows1

	req1 := &freightv1.ListShippersRequest{
		PageSize:  2,
		PageToken: "",
	}

	res1, err := qb.PaginateAip158(ctx, req1, 10)
	require.NoError(t, err)
	require.Len(t, res1.Items, 2)
	assert.Equal(t, int64(10), res1.Items[0].ID)
	assert.Equal(t, int64(11), res1.Items[1].ID)
	assert.NotEmpty(t, res1.NextPageToken)

	// 2. Second Page - using the returned NextPageToken
	mRows2 := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(12), "p3@example.com"},
			{int64(13), "p4@example.com"},
		},
	}
	db.queryRows = mRows2

	req2 := &freightv1.ListShippersRequest{
		PageSize:  2,
		PageToken: res1.NextPageToken,
	}

	res2, err := qb.PaginateAip158(ctx, req2, 10)
	require.NoError(t, err)
	require.Len(t, res2.Items, 2)
	assert.Equal(t, int64(12), res2.Items[0].ID)
	assert.Equal(t, int64(13), res2.Items[1].ID)
	assert.Empty(t, res2.NextPageToken)

	// 3. Invalid Page Token
	reqInvalid := &freightv1.ListShippersRequest{
		PageSize:  2,
		PageToken: "invalid-token",
	}
	_, errInvalid := qb.PaginateAip158(ctx, reqInvalid, 10)
	require.Error(t, errInvalid)

	// 4. DB Query Error
	dbFail := &mockDb{errQuery: errors.New("aip158 get failed")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	req3 := &freightv1.ListShippersRequest{
		PageSize: 2,
	}
	_, errFailure := qbFail.PaginateAip158(ctx, req3, 10)
	require.Error(t, errFailure)

	// 5. Unspecified Page Size (defaults to defaultPageSize)
	mRowsDefaultSize := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "p1@example.com"},
		},
	}
	db.queryRows = mRowsDefaultSize
	reqDefaultSize := &freightv1.ListShippersRequest{
		PageSize:  0,
		PageToken: "",
	}
	resDefault, err := qb.PaginateAip158(ctx, reqDefaultSize, 10)
	require.NoError(t, err)
	require.Len(t, resDefault.Items, 1)
}

func Test_QueryBuilder_OrderByAip132(t *testing.T) {
	t.Parallel()

	g := grammar.NewPostgresGrammar()

	mapColumnNameToOrderFunc := map[string]OrderFunc[*testModel]{
		"id":    testSchema.ID.Order,
		"email": testSchema.Email.Order,
		"settings.profile.age": func(
			dir SortDirection,
		) contract.ModelOrder[*testModel] {
			return order.Bind[*testModel](order.RawOrder{
				Sql:       "(settings -> 'profile' ->> 'age')::INTEGER",
				Direction: dir,
			})
		},
	}

	successTests := []struct {
		name        string
		orderBy     string
		expectedSql string
	}{
		{
			name:        "Empty string",
			orderBy:     "",
			expectedSql: `SELECT "id", "email" FROM "public"."users"`,
		},
		{
			name:        "Whitespace string",
			orderBy:     "   ",
			expectedSql: `SELECT "id", "email" FROM "public"."users"`,
		},
		{
			name:        "Single column default/ascending",
			orderBy:     "id",
			expectedSql: `SELECT "id", "email" FROM "public"."users" ORDER BY "id" ASC`,
		},
		{
			name:        "Single column explicitly descending",
			orderBy:     "email desc",
			expectedSql: `SELECT "id", "email" FROM "public"."users" ORDER BY "email" DESC`,
		},
		{
			name:        "Multiple columns mixed",
			orderBy:     "email desc, id",
			expectedSql: `SELECT "id", "email" FROM "public"."users" ORDER BY "email" DESC, "id" ASC`,
		},
		{
			name:        "Nested JSON field path with raw cast",
			orderBy:     "settings.profile.age desc",
			expectedSql: `SELECT "id", "email" FROM "public"."users" ORDER BY (settings -> 'profile' ->> 'age')::INTEGER DESC`,
		},
	}

	errorTests := []struct {
		name          string
		orderBy       string
		expectedError string
	}{
		{
			name:          "Unsupported column",
			orderBy:       "password",
			expectedError: "sorting by field \"password\" is not supported",
		},
		{
			name:          "Syntax error",
			orderBy:       "id,,email",
			expectedError: "invalid order_by syntax",
		},
	}

	for _, tc := range successTests {
		t.Run(tc.name, func(t *testing.T) {
			qb := NewQueryBuilder[testModel, testMutator](
				&mockDb{},
				g,
				testTable,
				testModelHydrate,
				testMutatorDehydrate,
			)

			res, err := qb.OrderByAip132(tc.orderBy, mapColumnNameToOrderFunc)
			require.NoError(t, err)
			assert.NotNil(t, res)

			sql, _ := g.CompileSelect(qb)
			assert.Equal(t, tc.expectedSql, sql)
		})
	}

	for _, tc := range errorTests {
		t.Run(tc.name, func(t *testing.T) {
			qb := NewQueryBuilder[testModel, testMutator](
				&mockDb{},
				g,
				testTable,
				testModelHydrate,
				testMutatorDehydrate,
			)

			res, err := qb.OrderByAip132(tc.orderBy, mapColumnNameToOrderFunc)
			require.Error(t, err)
			assert.Nil(t, res)
			assert.Contains(t, err.Error(), tc.expectedError)
		})
	}
}

func Test_QueryBuilder_WhereAip160(t *testing.T) {
	t.Parallel()

	g := grammar.NewPostgresGrammar()

	globalFields := []Aip160Field[*testModel]{
		fields.NewStringField(testSchema.Name),
		fields.NewStringField(testSchema.Email),
	}

	singleGlobalField := []Aip160Field[*testModel]{
		fields.NewStringField(testSchema.Email),
	}

	type fieldMap = map[string]Aip160Field[*testModel]
	mapColumnNameToAip160Field := fieldMap{
		"id":    fields.NewIntegerField(testSchema.ID),
		"name":  fields.NewStringField(testSchema.Name),
		"email": fields.NewStringField(testSchema.Email),
		"price": fields.NewDecimalField(dummyDecimalSubject{}),
	}

	successTests := []struct {
		name             string
		filter           string
		globals          []Aip160Field[*testModel]
		expectedSql      string
		expectedBindings []any
	}{
		{
			name:        "Empty string",
			filter:      "",
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users"`,
		},
		{
			name:        "Whitespace string",
			filter:      "   ",
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users"`,
		},
		{
			name:             "Simple equality numeric",
			filter:           "id = 10",
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE "id" = $1`,
			expectedBindings: []any{int64(10)},
		},
		{
			name:             "Simple equality string",
			filter:           `email = "p1@example.com"`,
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE "email" = $1`,
			expectedBindings: []any{"p1@example.com"},
		},
		{
			name:             "String has operator",
			filter:           `email : "p1@example.com"`,
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE "email" ILIKE $1`,
			expectedBindings: []any{"%p1@example.com%"},
		},
		{
			name:             "String has operator with wildcard escaping",
			filter:           `email : "user_1%test"`,
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE "email" ILIKE $1`,
			expectedBindings: []any{`%user\_1\%test%`},
		},
		{
			name:             "Single global field search",
			filter:           `"alice@example.com"`,
			globals:          singleGlobalField,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE "email" ILIKE $1`,
			expectedBindings: []any{"%alice@example.com%"},
		},
		{
			name:             "Multiple global fields search with wildcard escaping",
			filter:           `"alice_1%example"`,
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE ("name" ILIKE $1 OR "email" ILIKE $2)`,
			expectedBindings: []any{`%alice\_1\%example%`, `%alice\_1\%example%`},
		},
		{
			name:             "Multiple global fields search",
			filter:           `"alice@example.com"`,
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE ("name" ILIKE $1 OR "email" ILIKE $2)`,
			expectedBindings: []any{"%alice@example.com%", "%alice@example.com%"},
		},
		{
			name:        "Field filter AND global search",
			filter:      `id = 10 AND "alice@example.com"`,
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE ("id" = $1 AND ("name" ILIKE $2 OR "email" ILIKE $3))`,
			expectedBindings: []any{
				int64(10),
				"%alice@example.com%",
				"%alice@example.com%",
			},
		},
		{
			name:             "Negated global search",
			filter:           `NOT "alice@example.com"`,
			globals:          globalFields,
			expectedSql:      `SELECT "id", "email" FROM "public"."users" WHERE NOT (("name" ILIKE $1 OR "email" ILIKE $2))`,
			expectedBindings: []any{"%alice@example.com%", "%alice@example.com%"},
		},
		{
			name:        "Compound AND",
			filter:      `id = 10 AND email = "p1@example.com"`,
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE ("id" = $1 AND "email" = $2)`,
		},
		{
			name:        "Compound OR",
			filter:      `id = 10 OR email = "p1@example.com"`,
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE ("id" = $1 OR "email" = $2)`,
		},
		{
			name:        "Negation",
			filter:      `NOT id = 10`,
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE NOT ("id" = $1)`,
		},
		{
			name:        "Complex nested logic",
			filter:      `(id = 10 OR email = "p1@example.com") AND id < 20`,
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE (("id" = $1 OR "email" = $2) AND "id" < $3)`,
		},
		{
			name:        "Exact decimal comparison Gt",
			filter:      "price > 99.99",
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE "price" > $1`,
		},
		{
			name:        "Exact decimal comparison Eq",
			filter:      "price = 10.5",
			globals:     globalFields,
			expectedSql: `SELECT "id", "email" FROM "public"."users" WHERE "price" = $1`,
		},
	}

	errorTests := []struct {
		name          string
		filter        string
		globals       []Aip160Field[*testModel]
		expectedError string
	}{
		{
			name:          "Unsupported column",
			filter:        "password = 123",
			globals:       globalFields,
			expectedError: "filter field \"password\" not supported",
		},
		{
			name:          "Unsupported operator for type",
			filter:        "id : 10",
			globals:       globalFields,
			expectedError: "does not support operator",
		},
		{
			name:          "Syntax error",
			filter:        "id == 10",
			globals:       globalFields,
			expectedError: "failed to parse filter",
		},
		{
			name:          "Unquoted global search error",
			filter:        "abc",
			globals:       globalFields,
			expectedError: "expected double-quoted string literal",
		},
		{
			name:          "Unquoted dotted global search error",
			filter:        `id = 10 AND alice@example.com`,
			globals:       globalFields,
			expectedError: "expected double-quoted string literal",
		},
		{
			name:          "Quoted global with field traversal error",
			filter:        `"example".com`,
			globals:       globalFields,
			expectedError: "field navigation not supported",
		},
		{
			name:          "Global search when globalFields is empty",
			filter:        `"alice@example.com"`,
			globals:       nil,
			expectedError: "global filter expressions are not supported",
		},
		{
			name:   "Global search with non-string field in globalFields",
			filter: `"alice@example.com"`,
			globals: []Aip160Field[*testModel]{
				fields.NewIntegerField(testSchema.ID),
			},
			expectedError: "failed to build global condition",
		},
		{
			name:   "Global search build condition error",
			filter: `"alice@example.com"`,
			globals: []Aip160Field[*testModel]{
				fields.NewRelatedField(
					fields.NewStringField(testSchema.Email),
					func(
						_ contract.ModelWhere[*testModel],
					) (contract.ModelWhere[*testModel], error) {
						return nil, errors.New("related mapper error")
					},
				),
			},
			expectedError: "failed to build global condition",
		},
		{
			name:          "Coercion error",
			filter:        `id = "abc"`,
			globals:       globalFields,
			expectedError: "failed to build condition",
		},
	}

	for _, tc := range successTests {
		t.Run(tc.name, func(t *testing.T) {
			qb := NewQueryBuilder[testModel, testMutator](
				&mockDb{},
				g,
				testTable,
				testModelHydrate,
				testMutatorDehydrate,
			)

			res, err := qb.WhereAip160(
				tc.filter,
				tc.globals,
				mapColumnNameToAip160Field,
			)
			require.NoError(t, err)
			assert.NotNil(t, res)

			sql, bindings := g.CompileSelect(qb)
			assert.Equal(t, tc.expectedSql, sql)
			if tc.expectedBindings != nil {
				assert.Equal(t, tc.expectedBindings, bindings)
			}
		})
	}

	for _, tc := range errorTests {
		t.Run(tc.name, func(t *testing.T) {
			qb := NewQueryBuilder[testModel, testMutator](
				&mockDb{},
				g,
				testTable,
				testModelHydrate,
				testMutatorDehydrate,
			)

			res, err := qb.WhereAip160(
				tc.filter,
				tc.globals,
				mapColumnNameToAip160Field,
			)
			require.Error(t, err)
			assert.Nil(t, res)
			assert.Contains(t, err.Error(), tc.expectedError)
		})
	}
}

func Test_QueryBuilder_Getters(t *testing.T) {
	t.Parallel()

	qb := NewQueryBuilder[testModel, testMutator](
		&mockDb{},
		grammar.NewPostgresGrammar(),
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)

	assert.Equal(t, "public", qb.GetSchemaName())
	assert.Equal(t, "users", qb.GetTableName())
	assert.Equal(t, []string{"id", "email"}, qb.GetSelectedColumns())
	assert.False(t, qb.IsDistinct())
	assert.Nil(t, qb.GetAggregate())
	assert.Empty(t, qb.GetWheres())
	assert.Empty(t, qb.GetOrders())
	assert.Empty(t, qb.GetGroups())
	assert.Empty(t, qb.GetHavings())

	lim, limOk := qb.GetLimit()
	assert.False(t, limOk)
	assert.Equal(t, uint64(0), lim)

	off, offOk := qb.GetOffset()
	assert.False(t, offOk)
	assert.Equal(t, uint64(0), off)

	qb.Limit(10)
	lim, limOk = qb.GetLimit()
	assert.True(t, limOk)
	assert.Equal(t, uint64(10), lim)

	qb.Offset(5)
	off, offOk = qb.GetOffset()
	assert.True(t, offOk)
	assert.Equal(t, uint64(5), off)
}

func Test_QueryBuilder_With(t *testing.T) {
	t.Parallel()

	qb := NewQueryBuilder[testModel, testMutator](
		&mockDb{},
		grammar.NewPostgresGrammar(),
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	rel := &mockRelation{}
	res := qb.With(rel)
	assert.NotNil(t, res)
	assert.Len(t, res.relations, 1)
}

func Test_QueryBuilder_Fluent(t *testing.T) {
	t.Parallel()

	qb := NewQueryBuilder[testModel, testMutator](
		&mockDb{},
		grammar.NewPostgresGrammar(),
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)

	qb2 := qb.Distinct()
	assert.True(t, qb2.IsDistinct())

	qb3 := qb.GroupBy(testSchema.Email, testSchema.ID)
	assert.Equal(t, []string{"email", "id"}, qb3.GetGroups())

	qb4 := qb.Having(testSchema.ID.Gt(10))
	assert.Len(t, qb4.GetHavings(), 1)
	qb.Having(nil)
	assert.Len(t, qb.GetHavings(), 1)
}

func Test_QueryBuilder_OrderBy(t *testing.T) {
	t.Parallel()

	qb := NewQueryBuilder[testModel, testMutator](
		&mockDb{},
		grammar.NewPostgresGrammar(),
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	o := order.Bind[*testModel](
		order.ColumnOrder{Column: "id", Direction: SortAsc},
	)
	qb.OrderBy(o)
	qb.OrderBy(nil)
	assert.Len(t, qb.GetOrders(), 1)
}

func Test_QueryBuilder_First(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Success
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(42), "first@example.com"},
		},
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	res, err := qb.First(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(42), res.ID)
	assert.Equal(t, "first@example.com", res.Email)

	// Case 2: No records found
	mRowsEmpty := &mockRows{
		cols:    []string{"id", "email"},
		records: [][]any{},
	}
	dbEmpty := &mockDb{queryRows: mRowsEmpty}
	qbEmpty := NewQueryBuilder[testModel, testMutator](
		dbEmpty,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbEmpty.First(ctx)
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows)

	// Case 3: DB error
	dbFail := &mockDb{errQuery: errors.New("db select error")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errDb := qbFail.First(ctx)
	require.Error(t, errDb)
	assert.Contains(t, errDb.Error(), "db select error")
}

func Test_QueryBuilder_MutatorToColumnValues(t *testing.T) {
	t.Parallel()

	qb := NewQueryBuilder[testModel, testMutator](
		&mockDb{},
		grammar.NewPostgresGrammar(),
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	emailStr := "test@email.com"
	mut := testMutator{
		Email: &emailStr,
	}
	vals := qb.mutatorToColumnValues(&mut)
	require.Len(t, vals, 1)
	assert.Equal(t, "email", vals[0].Column)
	assert.Equal(t, "test@email.com", vals[0].Value)
}

func Test_QueryBuilder_Insert(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Insert Success (1 row inserted)
	db := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 1")}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	idVal := int64(10)
	emailVal := "test@test.com"
	mut := testMutator{
		ID:    &idVal,
		Email: &emailVal,
	}
	inserted, err := qb.Insert(ctx, mut)
	require.NoError(t, err)
	assert.True(t, inserted)

	// Case 2: Insert Skipped (0 rows inserted, e.g. ON CONFLICT DO NOTHING)
	dbSkipped := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 0")}
	qbSkipped := NewQueryBuilder[testModel, testMutator](
		dbSkipped,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	inserted, err = qbSkipped.Insert(ctx, mut)
	require.NoError(t, err)
	assert.False(t, inserted)

	// Case 3: Insert Error
	dbFail := &mockDb{errExec: errors.New("exec fail")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	inserted, errFailure := qbFail.Insert(ctx, mut)
	require.Error(t, errFailure)
	assert.False(t, inserted)
	assert.Contains(t, errFailure.Error(), "exec fail")

	// Case 4: InsertMany Success
	dbMany := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 2")}
	qbMany := NewQueryBuilder[testModel, testMutator](
		dbMany,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	affected, err := qbMany.InsertMany(ctx, []testMutator{mut, mut})
	require.NoError(t, err)
	assert.Equal(t, int64(2), affected)

	// Case 5: InsertMany Empty
	affectedEmpty, err := qbMany.InsertMany(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), affectedEmpty)
}

func Test_QueryBuilder_OnConflict(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: OnConflictUpdate Success (single and multiple conflict columns)
	db := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 1")}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	idVal := int64(10)
	mut := testMutator{
		ID: &idVal,
	}
	emailVal := "updated@example.com"
	mutUpsert := testMutator{
		Email: &emailVal,
	}

	qbUpdate := qb.Clone().OnConflictUpdate(
		testSchema.ID,
		mutUpsert,
	)
	require.Equal(
		t,
		[]string{"id"},
		qbUpdate.GetOnConflict().ConflictColumns,
	)
	require.Equal(
		t,
		[]string{"email"},
		qbUpdate.GetOnConflict().UpdateColumns,
	)
	inserted, err := qbUpdate.Insert(ctx, mut)
	require.NoError(t, err)
	assert.True(t, inserted)

	qbMultiUpdate := qb.Clone().OnConflictUpdate(
		testSchema.ID,
		mutUpsert,
		testSchema.Email,
	)
	require.Equal(
		t,
		[]string{"id", "email"},
		qbMultiUpdate.GetOnConflict().ConflictColumns,
	)
	inserted, err = qbMultiUpdate.Insert(ctx, mut)
	require.NoError(t, err)
	assert.True(t, inserted)

	// Case 2: OnConflictDoNothing with single and multiple conflict columns
	qbDoNothing := qb.Clone().OnConflictDoNothing(
		testSchema.ID,
	)
	require.Equal(
		t,
		[]string{"id"},
		qbDoNothing.GetOnConflict().ConflictColumns,
	)
	inserted, err = qbDoNothing.Insert(ctx, mut)
	require.NoError(t, err)
	assert.True(t, inserted)

	qbMultiDoNothing := qb.Clone().OnConflictDoNothing(
		testSchema.ID,
		testSchema.Email,
	)
	require.Equal(
		t,
		[]string{"id", "email"},
		qbMultiDoNothing.GetOnConflict().ConflictColumns,
	)
	inserted, err = qbMultiDoNothing.Insert(ctx, mut)
	require.NoError(t, err)
	assert.True(t, inserted)

	// Targetless DO NOTHING
	qbTargetlessDoNothing := qb.Clone().OnConflictDoNothing()
	require.Empty(
		t,
		qbTargetlessDoNothing.GetOnConflict().ConflictColumns,
	)
	assert.Equal(
		t,
		contract.OnConflictDoNothing,
		qbTargetlessDoNothing.GetOnConflict().Action,
	)
	inserted, err = qbTargetlessDoNothing.Insert(ctx, mut)
	require.NoError(t, err)
	assert.True(t, inserted)

	// Case 3: OnConflictDoNothing skipped (0 rows inserted)
	dbDoNothingZero := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 0")}
	qbDoNothingZero := NewQueryBuilder[testModel, testMutator](
		dbDoNothingZero,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	).OnConflictDoNothing(testSchema.ID)
	inserted, err = qbDoNothingZero.Insert(ctx, mut)
	require.NoError(t, err)
	assert.False(t, inserted)

	// Case 4: Error during Insert with OnConflict
	dbFail := &mockDb{errExec: errors.New("exec conflict fail")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	inserted, err = qbFail.OnConflictDoNothing(testSchema.ID).Insert(ctx, mut)
	require.Error(t, err)
	assert.False(t, inserted)
	assert.Contains(t, err.Error(), "exec conflict fail")
}

func Test_QueryBuilder_UpdateAndDelete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// 1. Update Success (exactly 1 row)
	mTx := &mockTx{}
	db := &mockDb{
		execResult: pgconn.NewCommandTag("UPDATE 1"),
		mockTx:     mTx,
	}
	mTx.db = db
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	idVal := int64(20)
	emailVal := "update@test.com"
	mut := testMutator{
		ID:    &idVal,
		Email: &emailVal,
	}
	err := qb.Update(ctx, mut)
	require.NoError(t, err)
	assert.True(t, mTx.committed)

	// 2. Update Zero Rows -> returns pgx.ErrNoRows
	dbZero := &mockDb{execResult: pgconn.NewCommandTag("UPDATE 0")}
	qbZero := NewQueryBuilder[testModel, testMutator](
		dbZero,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbZero.Update(ctx, mut)
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows)

	// 3. Update Multiple Rows -> rolls back and returns error
	mTxMulti := &mockTx{}
	dbMulti := &mockDb{
		execResult: pgconn.NewCommandTag("UPDATE 2"),
		mockTx:     mTxMulti,
	}
	mTxMulti.db = dbMulti
	qbMulti := NewQueryBuilder[testModel, testMutator](
		dbMulti,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbMulti.Update(ctx, mut)
	require.Error(t, err)
	assert.ErrorIs(t, err, contract.ErrMultipleRowsAffected)
	assert.True(t, mTxMulti.rolledBack)

	// 4. Update Execution Error
	dbFail := &mockDb{errExec: errors.New("update failed")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbFail.Update(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update failed")

	// 5. Update Begin Error
	dbBeginFail := &mockDb{err: errors.New("tx begin fail")}
	qbBeginFail := NewQueryBuilder[testModel, testMutator](
		dbBeginFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbBeginFail.Update(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to begin update transaction")

	// 6. Update Commit Error
	mTxCommitFail := &mockTx{err: errors.New("tx commit fail")}
	dbCommitFail := &mockDb{
		execResult: pgconn.NewCommandTag("UPDATE 1"),
		mockTx:     mTxCommitFail,
	}
	mTxCommitFail.db = dbCommitFail
	qbCommitFail := NewQueryBuilder[testModel, testMutator](
		dbCommitFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbCommitFail.Update(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed committing update transaction")

	// 7. Update Empty Mutator Error (does not begin transaction)
	dbEmptyMut := &mockDb{err: errors.New("should not begin tx")}
	qbEmptyMut := NewQueryBuilder[testModel, testMutator](
		dbEmptyMut,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbEmptyMut.Update(ctx, testMutator{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update mutator has no fields set")

	// 8. UpdateMany Success
	err = qb.UpdateMany(ctx, mut)
	require.NoError(t, err)

	// 9. UpdateMany Error
	dbManyFail := &mockDb{errExec: errors.New("bulk update failed")}
	qbManyFail := NewQueryBuilder[testModel, testMutator](
		dbManyFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbManyFail.UpdateMany(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bulk update failed")

	// 10. Delete Success
	err = qb.Delete(ctx)
	require.NoError(t, err)

	// 11. Delete Error
	dbErrDel := &mockDb{errExec: errors.New("delete failed")}
	qbErrDel := NewQueryBuilder[testModel, testMutator](
		dbErrDel,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	err = qbErrDel.Delete(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete failed")
}

func Test_QueryBuilder_InsertReturning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Success
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "insert@test.com"},
		},
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	idVal := int64(10)
	mut := testMutator{ID: &idVal}
	res, err := qb.InsertReturning(ctx, mut)
	require.NoError(t, err)
	assert.Equal(t, int64(10), res.ID)
	assert.Equal(t, "insert@test.com", res.Email)

	// Case 2: Empty return
	mRowsEmpty := &mockRows{
		cols:    []string{"id", "email"},
		records: [][]any{},
	}
	dbEmpty := &mockDb{queryRows: mRowsEmpty}
	qbEmpty := NewQueryBuilder[testModel, testMutator](
		dbEmpty,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbEmpty.InsertReturning(ctx, mut)
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows)

	// Case 3: DB Query error
	dbFail := &mockDb{errQuery: errors.New("query error")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errQuery := qbFail.InsertReturning(ctx, mut)
	require.Error(t, errQuery)
	assert.Contains(t, errQuery.Error(), "query error")

	// Case 4: Scan error
	mRowsScanFail := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{"not-an-int", "test@test.com"},
		},
	}
	dbScanFail := &mockDb{queryRows: mRowsScanFail}
	qbScanFail := NewQueryBuilder[testModel, testMutator](
		dbScanFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errScan := qbScanFail.InsertReturning(ctx, mut)
	require.Error(t, errScan)
}

func Test_QueryBuilder_OnConflictReturning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Success
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "upsert@test.com"},
		},
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	idVal := int64(10)
	mut := testMutator{ID: &idVal}
	res, err := qb.OnConflictUpdate(
		testSchema.ID,
		mut,
	).InsertReturning(ctx, mut)
	require.NoError(t, err)
	assert.Equal(t, int64(10), res.ID)
	assert.Equal(t, "upsert@test.com", res.Email)

	// Case 2: Empty return
	mRowsEmpty := &mockRows{
		cols:    []string{"id", "email"},
		records: [][]any{},
	}
	dbEmpty := &mockDb{queryRows: mRowsEmpty}
	qbEmpty := NewQueryBuilder[testModel, testMutator](
		dbEmpty,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbEmpty.OnConflictDoNothing(
		testSchema.ID,
	).InsertReturning(ctx, mut)
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func Test_QueryBuilder_UpdateReturning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Success (exactly 1 row returned)
	mTx := &mockTx{}
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "update@test.com"},
		},
	}
	db := &mockDb{
		queryRows: mRows,
		mockTx:    mTx,
	}
	mTx.db = db
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	idVal := int64(10)
	mut := testMutator{ID: &idVal}
	res, err := qb.UpdateReturning(ctx, mut)
	require.NoError(t, err)
	assert.Equal(t, int64(10), res.ID)
	assert.Equal(t, "update@test.com", res.Email)
	assert.True(t, mTx.committed)

	// Case 2: Zero rows -> pgx.ErrNoRows
	mRowsEmpty := &mockRows{
		cols:    []string{"id", "email"},
		records: [][]any{},
	}
	dbEmpty := &mockDb{queryRows: mRowsEmpty}
	qbEmpty := NewQueryBuilder[testModel, testMutator](
		dbEmpty,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbEmpty.UpdateReturning(ctx, mut)
	require.Error(t, err)
	assert.ErrorIs(t, err, pgx.ErrNoRows)

	// Case 3: Multiple rows -> rolls back and returns error
	mTxMulti := &mockTx{}
	mRowsMulti := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "u1@test.com"},
			{int64(11), "u2@test.com"},
		},
	}
	dbMulti := &mockDb{
		queryRows: mRowsMulti,
		mockTx:    mTxMulti,
	}
	mTxMulti.db = dbMulti
	qbMulti := NewQueryBuilder[testModel, testMutator](
		dbMulti,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbMulti.UpdateReturning(ctx, mut)
	require.Error(t, err)
	assert.ErrorIs(t, err, contract.ErrMultipleRowsAffected)
	assert.True(t, mTxMulti.rolledBack)

	// Case 4: Begin error
	dbBeginFail := &mockDb{err: errors.New("begin fail")}
	qbBeginFail := NewQueryBuilder[testModel, testMutator](
		dbBeginFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbBeginFail.UpdateReturning(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to begin update transaction")

	// Case 5: Commit error
	mRowsCommit := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "update@test.com"},
		},
	}
	mTxCommitFail := &mockTx{err: errors.New("commit fail")}
	dbCommitFail := &mockDb{
		queryRows: mRowsCommit,
		mockTx:    mTxCommitFail,
	}
	mTxCommitFail.db = dbCommitFail
	qbCommitFail := NewQueryBuilder[testModel, testMutator](
		dbCommitFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbCommitFail.UpdateReturning(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed committing update transaction")

	// Case 6: UpdateManyReturning Success
	mRowsMany := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "update@test.com"},
		},
	}
	dbMany := &mockDb{queryRows: mRowsMany}
	qbMany := NewQueryBuilder[testModel, testMutator](
		dbMany,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	resMany, errMany := qbMany.UpdateManyReturning(ctx, mut)
	require.NoError(t, errMany)
	require.Len(t, resMany, 1)
	assert.Equal(t, int64(10), resMany[0].ID)

	// Case 7: DB Query error
	dbFail := &mockDb{errQuery: errors.New("update query error")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbFail.UpdateReturning(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update query error")

	// Case 8: Scan error
	mRowsScanFail := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{"not-an-int", "test@test.com"},
		},
	}
	dbScanFail := &mockDb{queryRows: mRowsScanFail}
	qbScanFail := NewQueryBuilder[testModel, testMutator](
		dbScanFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbScanFail.UpdateReturning(ctx, mut)
	require.Error(t, err)

	// Case 9: UpdateManyReturning Query error
	_, err = qbFail.UpdateManyReturning(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update query error")

	// Case 10: UpdateManyReturning Scan error
	mRowsManyScanFail := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{"not-an-int", "test@test.com"},
		},
	}
	dbManyScanFail := &mockDb{queryRows: mRowsManyScanFail}
	qbManyScanFail := NewQueryBuilder[testModel, testMutator](
		dbManyScanFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbManyScanFail.UpdateManyReturning(ctx, mut)
	require.Error(t, err)

	// Case 11: UpdateReturning Empty Mutator Error (does not begin transaction)
	dbEmptyMutRet := &mockDb{err: errors.New("should not begin tx")}
	qbEmptyMut := NewQueryBuilder[testModel, testMutator](
		dbEmptyMutRet,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err = qbEmptyMut.UpdateReturning(ctx, testMutator{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update mutator has no fields set")

	// Case 12: UpdateManyReturning Empty Mutator Error
	_, err = qbEmptyMut.UpdateManyReturning(ctx, testMutator{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update mutator has no fields set")
}

func Test_QueryBuilder_Clone_OnConflict(t *testing.T) {
	t.Parallel()

	db := &mockDb{}
	compiler := grammar.NewPostgresGrammar()
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	emailVal := "email@test.com"
	qb.OnConflictUpdate(testSchema.ID, testMutator{Email: &emailVal})
	cloned := qb.Clone()

	require.NotNil(t, cloned.GetOnConflict())
	assert.Equal(t, qb.GetOnConflict().Action, cloned.GetOnConflict().Action)
	assert.Equal(
		t,
		qb.GetOnConflict().ConflictColumns,
		cloned.GetOnConflict().ConflictColumns,
	)

	// Mutate clone and assert original is unaffected
	cloned.OnConflictDoNothing(testSchema.Email)
	assert.Equal(
		t,
		contract.OnConflictDoUpdate,
		qb.GetOnConflict().Action,
	)
	assert.Equal(
		t,
		contract.OnConflictDoNothing,
		cloned.GetOnConflict().Action,
	)
}

func Test_QueryBuilder_DeleteReturning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Success
	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(10), "delete@test.com"},
		},
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	res, err := qb.DeleteReturning(ctx)
	require.NoError(t, err)
	require.Len(t, res, 1)
	assert.Equal(t, int64(10), res[0].ID)
	assert.Equal(t, "delete@test.com", res[0].Email)

	// Case 2: DB Query error
	dbFail := &mockDb{errQuery: errors.New("delete query error")}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errQuery := qbFail.DeleteReturning(ctx)
	require.Error(t, errQuery)
	assert.Contains(t, errQuery.Error(), "delete query error")

	// Case 3: Scan error
	mRowsScanFail := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{"not-an-int", "test@test.com"},
		},
	}
	dbScanFail := &mockDb{queryRows: mRowsScanFail}
	qbScanFail := NewQueryBuilder[testModel, testMutator](
		dbScanFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errScan := qbScanFail.DeleteReturning(ctx)
	require.Error(t, errScan)
}

func Test_QueryBuilder_PaginateWithCount(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// Case 1: Success
	db := &mockDb{
		queryRowValue: &mockRow{value: 100},
		queryRows: &mockRows{
			cols: []string{"id", "email"},
			records: [][]any{
				{int64(10), "p1@example.com"},
			},
		},
	}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	res, err := qb.PaginateWithCount(ctx, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(100), res.TotalCount)
	require.Len(t, res.Items, 1)
	assert.Equal(t, int64(10), res.Items[0].ID)

	// Case 2: Count Query error
	dbErrCount := &mockDb{
		queryRowValue: &mockRow{err: errors.New("count query error")},
	}
	qbErrCount := NewQueryBuilder[testModel, testMutator](
		dbErrCount,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errCount := qbErrCount.PaginateWithCount(ctx, 10, 0)
	require.Error(t, errCount)
	assert.Contains(t, errCount.Error(), "count query error")

	// Case 3: Get Items Query error
	dbErrGet := &mockDb{
		queryRowValue: &mockRow{value: 100},
		errQuery:      errors.New("get query error"),
	}
	qbErrGet := NewQueryBuilder[testModel, testMutator](
		dbErrGet,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errGet := qbErrGet.PaginateWithCount(ctx, 10, 0)
	require.Error(t, errGet)
	assert.Contains(t, errGet.Error(), "get query error")
}

func Test_QueryBuilder_Aggregates(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	// 1. Min Success
	db := &mockDb{queryRowValue: &mockRow{value: int64(5)}}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	minVal, err := qb.Min(ctx, testSchema.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), minVal)

	// Min Error
	dbFail := &mockDb{queryRowValue: &mockRow{err: errors.New("min err")}}
	qbFail := NewQueryBuilder[testModel, testMutator](
		dbFail,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, errMin := qbFail.Min(ctx, testSchema.ID)
	require.Error(t, errMin)
	assert.Contains(t, errMin.Error(), "min err")

	// 2. Max Success
	dbMax := &mockDb{queryRowValue: &mockRow{value: int64(20)}}
	qbMax := NewQueryBuilder[testModel, testMutator](
		dbMax,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	maxVal, err := qbMax.Max(ctx, testSchema.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(20), maxVal)

	// Max Error
	_, errMax := qbFail.Max(ctx, testSchema.ID)
	require.Error(t, errMax)
	assert.Contains(t, errMax.Error(), "min err")

	// 3. Avg Success
	dbAvg := &mockDb{queryRowValue: &mockRow{value: int64(12)}}
	qbAvg := NewQueryBuilder[testModel, testMutator](
		dbAvg,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	avgVal, err := qbAvg.Avg(ctx, testSchema.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(12), avgVal)

	// Avg Error
	_, errAvg := qbFail.Avg(ctx, testSchema.ID)
	require.Error(t, errAvg)
	assert.Contains(t, errAvg.Error(), "min err")

	// 4. Sum Success
	dbSum := &mockDb{queryRowValue: &mockRow{value: int64(50)}}
	qbSum := NewQueryBuilder[testModel, testMutator](
		dbSum,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	sumVal, err := qbSum.Sum(ctx, testSchema.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(50), sumVal)

	// Sum Error
	_, errSum := qbFail.Sum(ctx, testSchema.ID)
	require.Error(t, errSum)
	assert.Contains(t, errSum.Error(), "min err")
}

func Test_QueryBuilder_Get_RowIterationError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
		},
		errRows: errors.New("iteration failed"),
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err := qb.Get(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "iteration failed")
}

func Test_QueryBuilder_InsertManyReturning_RowIterationError(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
		},
		errRows: errors.New("insert iter failed"),
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	muts := []testMutator{{Email: new("alice@example.com")}}
	_, err := qb.InsertManyReturning(ctx, muts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "insert iter failed")
}

func Test_QueryBuilder_UpdateManyReturning_RowIterationError(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
		},
		errRows: errors.New("update iter failed"),
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	emailVal := "test@test.com"
	mut := testMutator{Email: &emailVal}
	_, err := qb.UpdateManyReturning(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update iter failed")
}

func Test_QueryBuilder_UpdateReturning_RowIterationError(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
		},
		errRows: errors.New("update iter failed"),
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	emailVal := "test@test.com"
	mut := testMutator{Email: &emailVal}
	_, err := qb.UpdateReturning(ctx, mut)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update iter failed")
}

func Test_QueryBuilder_DeleteReturning_RowIterationError(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	mRows := &mockRows{
		cols: []string{"id", "email"},
		records: [][]any{
			{int64(1), "alice@example.com"},
		},
		errRows: errors.New("delete iter failed"),
	}
	db := &mockDb{queryRows: mRows}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err := qb.DeleteReturning(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delete iter failed")
}

func Test_QueryBuilder_Paginate_Error(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	db := &mockDb{errQuery: errors.New("paginate get failed")}
	qb := NewQueryBuilder[testModel, testMutator](
		db,
		compiler,
		testTable,
		testModelHydrate,
		testMutatorDehydrate,
	)
	_, err := qb.Paginate(ctx, 10, 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "paginate get failed")
}

func Test_Where_WithBoolean(t *testing.T) {
	t.Parallel()

	// 1. BasicWhere
	var w1 contract.Where = where.BasicWhere{Boolean: contract.BoolAnd}
	res1 := w1.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res1.(where.BasicWhere).Boolean)

	// 2. BetweenWhere
	var w2 contract.Where = where.BetweenWhere{Boolean: contract.BoolAnd}
	res2 := w2.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res2.(where.BetweenWhere).Boolean)

	// 3. ColumnWhere
	var w3 contract.Where = where.ColumnWhere{Boolean: contract.BoolAnd}
	res3 := w3.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res3.(where.ColumnWhere).Boolean)

	// 4. DateWhere
	var w4 contract.Where = where.DateWhere{Boolean: contract.BoolAnd}
	res4 := w4.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res4.(where.DateWhere).Boolean)

	// 5. ExistsWhere
	var w5 contract.Where = where.ExistsWhere{Boolean: contract.BoolAnd}
	res5 := w5.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res5.(where.ExistsWhere).Boolean)

	// 6. InWhere
	var w6 contract.Where = where.InWhere{Boolean: contract.BoolAnd}
	res6 := w6.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res6.(where.InWhere).Boolean)

	// 7. JsonWhere
	var w7 contract.Where = where.JsonWhere{Boolean: contract.BoolAnd}
	res7 := w7.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res7.(where.JsonWhere).Boolean)

	// 8. NestedWhere
	var w8 contract.Where = where.NestedWhere{Boolean: contract.BoolAnd}
	res8 := w8.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res8.(where.NestedWhere).Boolean)

	// 9. NullWhere
	var w9 contract.Where = where.NullWhere{Boolean: contract.BoolAnd}
	res9 := w9.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res9.(where.NullWhere).Boolean)

	// 10. RawWhere
	var w10 contract.Where = where.RawWhere{Boolean: contract.BoolAnd}
	res10 := w10.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res10.(where.RawWhere).Boolean)

	// 11. SubQueryWhere
	var w11 contract.Where = where.SubQueryWhere{Boolean: contract.BoolAnd}
	res11 := w11.WithBoolean(contract.BoolOr)
	assert.Equal(t, contract.BoolOr, res11.(where.SubQueryWhere).Boolean)
}

func Test_QueryBuilder_PaginateByKey(t *testing.T) {
	t.Parallel()

	compiler := grammar.NewPostgresGrammar()

	tests := []struct {
		name      string
		keyCols   []contract.Column[*testModel]
		dir       contract.SortDirection
		pageSize  uint64
		wheres    []contract.ModelWhere[*testModel]
		pages     []*mockRows
		stopAfter int
		wantIDs   []int64
		wantCalls int
		wantSQL2  string
		wantArgs2 []any
	}{
		{
			name:     "multi-page ascending single key",
			keyCols:  []contract.Column[*testModel]{testSchema.ID},
			dir:      contract.SortAsc,
			pageSize: 2,
			pages: []*mockRows{
				{
					cols: []string{"id", "email"},
					records: [][]any{
						{int64(1), "a@example.com"},
						{int64(2), "b@example.com"},
					},
				},
				{
					cols: []string{"id", "email"},
					records: [][]any{
						{int64(3), "c@example.com"},
					},
				},
			},
			wantIDs:   []int64{1, 2, 3},
			wantCalls: 2,
			wantSQL2:  `WHERE "id" > $1 ORDER BY "id" ASC LIMIT 2`,
			wantArgs2: []any{new(int64(2))},
		},
		{
			name:     "multi-page descending single key",
			keyCols:  []contract.Column[*testModel]{testSchema.ID},
			dir:      contract.SortDesc,
			pageSize: 2,
			pages: []*mockRows{
				{
					cols: []string{"id", "email"},
					records: [][]any{
						{int64(9), "z@example.com"},
						{int64(8), "y@example.com"},
					},
				},
				{
					cols:    []string{"id", "email"},
					records: [][]any{},
				},
			},
			wantIDs:   []int64{9, 8},
			wantCalls: 2,
			wantSQL2:  `WHERE "id" < $1 ORDER BY "id" DESC LIMIT 2`,
			wantArgs2: []any{new(int64(8))},
		},
		{
			name: "composite key lexicographic expansion",
			keyCols: []contract.Column[*testModel]{
				testSchema.Email, testSchema.ID,
			},
			dir:      contract.SortAsc,
			pageSize: 1,
			pages: []*mockRows{
				{
					cols:    []string{"id", "email"},
					records: [][]any{{int64(10), "a@example.com"}},
				},
				{
					cols:    []string{"id", "email"},
					records: [][]any{},
				},
			},
			wantIDs:   []int64{10},
			wantCalls: 2,
			wantSQL2:  `WHERE ("email" > $1 OR ("email" = $2 AND "id" > $3)) ORDER BY "email" ASC, "id" ASC LIMIT 1`,
			wantArgs2: []any{new("a@example.com"), new("a@example.com"), new(int64(10))},
		},
		{
			name:     "nests top-level OR wheres before keyset predicate",
			keyCols:  []contract.Column[*testModel]{testSchema.ID},
			dir:      contract.SortAsc,
			pageSize: 1,
			wheres: []contract.ModelWhere[*testModel]{
				testSchema.Email.Eq("a@example.com"),
				where.Bind[*testModel](
					testSchema.Email.Eq(
						"b@example.com",
					).WhereClause().WithBoolean(contract.BoolOr),
				),
			},
			pages: []*mockRows{
				{
					cols:    []string{"id", "email"},
					records: [][]any{{int64(5), "a@example.com"}},
				},
				{
					cols:    []string{"id", "email"},
					records: [][]any{},
				},
			},
			wantIDs:   []int64{5},
			wantCalls: 2,
			wantSQL2:  `WHERE ("email" = $1 OR "email" = $2) AND "id" > $3 ORDER BY "id" ASC LIMIT 1`,
			wantArgs2: []any{"a@example.com", "b@example.com", new(int64(5))},
		},
		{
			name:      "early break stops after first page",
			keyCols:   []contract.Column[*testModel]{testSchema.ID},
			dir:       contract.SortAsc,
			pageSize:  2,
			stopAfter: 1,
			pages: []*mockRows{
				{
					cols: []string{"id", "email"},
					records: [][]any{
						{int64(1), "a@example.com"},
						{int64(2), "b@example.com"},
					},
				},
			},
			wantIDs:   []int64{1},
			wantCalls: 1,
		},
		{
			name:     "empty result set yields zero items",
			keyCols:  []contract.Column[*testModel]{testSchema.ID},
			dir:      contract.SortAsc,
			pageSize: 2,
			pages: []*mockRows{
				{cols: []string{"id", "email"}, records: [][]any{}},
			},
			wantIDs:   nil,
			wantCalls: 1,
		},
	}

	errTests := []struct {
		name      string
		cancelCtx bool
		errQuery  error
		wantErr   error
	}{
		{
			name:      "canceled context yields context.Canceled",
			cancelCtx: true,
			wantErr:   context.Canceled,
		},
		{
			name:     "query error yields error",
			errQuery: errors.New("db failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &mockDb{queryQueue: tt.pages}
			qb := NewQueryBuilder[testModel, testMutator](
				db, compiler, testTable, testModelHydrate, testMutatorDehydrate,
			)
			for _, w := range tt.wheres {
				qb.Where(w)
			}
			origWheres := len(qb.GetWheres())

			var gotIDs []int64
			for row, err := range qb.PaginateByKey(
				context.Background(), tt.keyCols, tt.dir, tt.pageSize,
			) {
				require.NoError(t, err)
				gotIDs = append(gotIDs, row.ID)
				if tt.stopAfter > 0 && len(gotIDs) == tt.stopAfter {
					break
				}
			}

			assert.Equal(t, tt.wantIDs, gotIDs)
			assert.Len(t, db.recordedSQL, tt.wantCalls)
			assert.Len(t, qb.GetWheres(), origWheres)
			assert.Empty(t, qb.GetOrders())
			if tt.wantSQL2 != "" {
				require.GreaterOrEqual(t, len(db.recordedSQL), 2)
				assert.Contains(t, db.recordedSQL[1], tt.wantSQL2)
				assert.Equal(t, tt.wantArgs2, db.recordedArgs[1])
			}
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.cancelCtx {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			db := &mockDb{errQuery: tt.errQuery}
			qb := NewQueryBuilder[testModel, testMutator](
				db, compiler, testTable, testModelHydrate, testMutatorDehydrate,
			)

			var errGot error
			for _, err := range qb.PaginateByKey(
				ctx, []contract.Column[*testModel]{testSchema.ID},
				contract.SortAsc, 2,
			) {
				errGot = err
			}
			require.Error(t, errGot)
			if tt.wantErr != nil {
				require.ErrorIs(t, errGot, tt.wantErr)
			}
		})
	}
}

func Test_QueryBuilder_AdditionalCoverage(t *testing.T) {
	t.Parallel()

	g := grammar.NewPostgresGrammar()

	t.Run("Select and GetSelectedColumns", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		qb.Select(testSchema.Email)
		assert.Equal(t, []string{"email"}, qb.GetSelectedColumns())
	})

	t.Run("GetColumnCastAndTypedSlice known and unknown", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		cast, typed, isArr := qb.GetColumnCastAndTypedSlice(
			"id", []any{int64(1), int64(2)},
		)
		assert.Equal(t, "::bigint[]", cast)
		assert.Equal(t, []int64{1, 2}, typed)
		assert.False(t, isArr)

		cast, typed, isArr = qb.GetColumnCastAndTypedSlice(
			"unknown_col", []any{"a"},
		)
		assert.Equal(t, "::text[]", cast)
		assert.Equal(t, []any{"a"}, typed)
		assert.False(t, isArr)
	})

	t.Run("Get with eager load success and error", func(t *testing.T) {
		t.Parallel()

		rel := &mockRelation{}
		db := &mockDb{
			queryRows: &mockRows{
				records: [][]any{{int64(1), "a@b.com"}},
			},
		}
		qb := NewQueryBuilder[testModel, testMutator](
			db, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		res, err := qb.With(rel).Get(t.Context())
		require.NoError(t, err)
		require.Len(t, res, 1)
		assert.True(t, rel.called)
		assert.Equal(t, res, rel.parents)

		errRel := errors.New("eager load failed")
		dbFail := &mockDb{
			queryRows: &mockRows{
				records: [][]any{{int64(1), "a@b.com"}},
			},
		}
		qbFail := NewQueryBuilder[testModel, testMutator](
			dbFail, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		_, err = qbFail.With(&mockRelation{err: errRel}).Get(t.Context())
		assert.ErrorIs(t, err, errRel)
	})

	t.Run("UpdateMany empty mutator and InsertManyReturning empty", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		err := qb.UpdateMany(t.Context(), testMutator{})
		assert.Error(t, err)

		res, err := qb.InsertManyReturning(t.Context(), nil)
		assert.NoError(t, err)
		assert.Nil(t, res)

		_, err = qb.InsertMany(t.Context(), []testMutator{{}})
		assert.Error(t, err)

		_, err = qb.InsertManyReturning(t.Context(), []testMutator{{}})
		assert.Error(t, err)
	})

	t.Run("Paginate overflow and PaginateAip158 default page size", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		_, err := qb.Paginate(t.Context(), ^uint64(0), 0)
		assert.Error(t, err)

		reqZero := &freightv1.ListShipmentsRequest{PageSize: 0}
		_, err = qb.PaginateAip158(t.Context(), reqZero, 0)
		assert.Error(t, err)

		db := &mockDb{
			queryRows: &mockRows{
				records: [][]any{
					{int64(1), "a@b.com"},
					{int64(2), "b@b.com"},
					{int64(3), "c@b.com"},
				},
			},
		}
		qb2 := NewQueryBuilder[testModel, testMutator](
			db, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		res, err := qb2.PaginateAip158(t.Context(), reqZero, 2)
		require.NoError(t, err)
		assert.Len(t, res.Items, 2)
		assert.NotEmpty(t, res.NextPageToken)

		nextReq := &freightv1.ListShipmentsRequest{
			PageSize:  0,
			PageToken: res.NextPageToken,
		}
		tok, err := pagination.ParsePageToken(nextReq)
		require.NoError(t, err)
		assert.Equal(t, int64(2), tok.Offset)
	})

	t.Run("PaginateByKey validation guards", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		seqEmpty := qb.PaginateByKey(t.Context(), nil, contract.SortAsc, 10)
		for _, err := range seqEmpty {
			assert.Error(t, err)
		}
		cols := []contract.Column[*testModel]{testSchema.ID}
		seqZero := qb.PaginateByKey(t.Context(), cols, contract.SortAsc, 0)
		for _, err := range seqZero {
			assert.Error(t, err)
		}

		qbMissingKey := qb.Clone().Select(testSchema.Email)
		seqMissing := qbMissingKey.PaginateByKey(
			t.Context(), cols, contract.SortAsc, 10,
		)
		for _, err := range seqMissing {
			assert.Error(t, err)
		}
	})

	t.Run("Clone deep copies aggregate", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		qb.aggregate = &contract.AggregateState{
			Function: contract.AggCount,
			Column:   "*",
		}
		cloned := qb.Clone()
		cloned.aggregate.Column = "id"
		assert.Equal(t, "*", qb.aggregate.Column)
	})

	t.Run("GetDefaultColumns lazily caches and propagates across Clone", func(t *testing.T) {
		t.Parallel()

		qb := NewQueryBuilder[testModel, testMutator](
			&mockDb{}, g, testTable, testModelHydrate, testMutatorDehydrate,
		)
		assert.Nil(t, qb.defaultCols)

		cols1 := qb.GetDefaultColumns()
		assert.Equal(t, []string{"id", "email"}, cols1)
		assert.NotNil(t, qb.defaultCols)

		cloned := qb.Clone()
		assert.Equal(t, cols1, cloned.GetDefaultColumns())
	})
}

func Test_QueryBuilder_InsertMany_CopyFrom(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	compiler := grammar.NewPostgresGrammar()

	t.Run("uses CopyFrom across the board for 2+ homogeneous rows including custom enums", func(t *testing.T) {
		t.Parallel()

		db := &mockDb{}
		qb := NewQueryBuilder[testModel, testMutator](
			db, compiler, testTable, testModelHydrate,
			func(m *testMutator) ([]string, []any) {
				return []string{"id", "email"}, []any{*m.ID, testEnum(*m.Email)}
			},
		)

		id1 := int64(1)
		id2 := int64(2)
		email := "custom_enum_val"
		muts := []testMutator{
			{ID: &id1, Email: &email},
			{ID: &id2, Email: &email},
		}

		affected, err := qb.InsertMany(ctx, muts)
		require.NoError(t, err)
		assert.Equal(t, int64(2), affected)
		assert.Equal(t, 1, db.copyCalls)
		assert.Equal(t, pgx.Identifier{"public", "users"}, db.copyTable)
		assert.Equal(t, []string{"id", "email"}, db.copyColumns)
		assert.Len(t, db.copyRows, 2)
	})

	t.Run("keeps single-row Insert on single-round-trip Exec", func(t *testing.T) {
		t.Parallel()

		db := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 1")}
		qb := NewQueryBuilder[testModel, testMutator](
			db, compiler, testTable, testModelHydrate, testMutatorDehydrate,
		)

		id := int64(1)
		email := "u@example.com"
		inserted, err := qb.Insert(ctx, testMutator{ID: &id, Email: &email})
		require.NoError(t, err)
		assert.True(t, inserted)
		assert.Equal(t, 0, db.copyCalls)
	})

	t.Run("falls back to UNNEST when OnConflict is set", func(t *testing.T) {
		t.Parallel()

		db := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 2")}
		qb := NewQueryBuilder[testModel, testMutator](
			db, compiler, testTable, testModelHydrate, testMutatorDehydrate,
		).OnConflictDoNothing(testSchema.ID)

		id1 := int64(1)
		id2 := int64(2)
		email := "u@example.com"
		affected, err := qb.InsertMany(ctx, []testMutator{
			{ID: &id1, Email: &email},
			{ID: &id2, Email: &email},
		})
		require.NoError(t, err)
		assert.Equal(t, int64(2), affected)
		assert.Equal(t, 0, db.copyCalls)
	})

	t.Run("falls back to UNNEST when rows set heterogeneous columns", func(t *testing.T) {
		t.Parallel()

		db := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 2")}
		qb := NewQueryBuilder[testModel, testMutator](
			db, compiler, testTable, testModelHydrate, testMutatorDehydrate,
		)

		id1 := int64(1)
		id2 := int64(2)
		email := "u@example.com"
		affected, err := qb.InsertMany(ctx, []testMutator{
			{ID: &id1, Email: &email},
			{ID: &id2},
		})
		require.NoError(t, err)
		assert.Equal(t, int64(2), affected)
		assert.Equal(t, 0, db.copyCalls)
	})

	t.Run("falls back to UNNEST when table column is an array", func(t *testing.T) {
		t.Parallel()

		arrayTable := contract.TableMetadata[*testModel]{
			SchemaName: "public",
			TableName:  "users",
			DefaultColumns: []contract.Column[*testModel]{
				column.ArrayColumn[*testModel, string]{
					Column: column.Column[*testModel, []string]{Name: "tags"},
				},
			},
		}

		db := &mockDb{execResult: pgconn.NewCommandTag("INSERT 0 2")}
		qb := NewQueryBuilder[testModel, testMutator](
			db, compiler, arrayTable, testModelHydrate,
			func(_ *testMutator) ([]string, []any) {
				return []string{"tags"}, []any{[]string{"a", "b"}}
			},
		)

		affected, err := qb.InsertMany(ctx, make([]testMutator, 2))
		require.NoError(t, err)
		assert.Equal(t, int64(2), affected)
		assert.Equal(t, 0, db.copyCalls)
	})

	t.Run("propagates CopyFrom execution error", func(t *testing.T) {
		t.Parallel()

		db := &mockDb{errCopy: errors.New("copy stream broken")}
		qb := NewQueryBuilder[testModel, testMutator](
			db, compiler, testTable, testModelHydrate, testMutatorDehydrate,
		)

		id1 := int64(1)
		id2 := int64(2)
		email := "u@example.com"
		_, err := qb.InsertMany(ctx, []testMutator{
			{ID: &id1, Email: &email},
			{ID: &id2, Email: &email},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "copy stream broken")
	})
}
