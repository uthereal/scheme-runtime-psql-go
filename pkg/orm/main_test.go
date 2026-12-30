package orm

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
)

// mockDb is a mock database implementation for ORM testing.
type mockDb struct {
	// execResult is the result returned by Exec.
	execResult pgconn.CommandTag
	// errExec is the error returned by Exec.
	errExec error
	// queryRows is the mock rows returned by Query.
	queryRows *mockRows
	// queryQueue serves sequential mockRows across multi-page Query calls.
	queryQueue []*mockRows
	// recordedSQL captures compiled SQL for each Query call.
	recordedSQL []string
	// recordedArgs captures bound arguments for each Query call.
	recordedArgs [][]any
	// errQuery is the error returned by Query.
	errQuery error
	// queryRowValue is the mock row returned by QueryRow.
	queryRowValue *mockRow
	// err is the error returned by Begin.
	err error
	// mockTx is the mock transaction returned by Begin.
	mockTx *mockTx
	// copyCalls records how many times CopyFrom was invoked.
	copyCalls int
	// copyTable records the target table passed to CopyFrom.
	copyTable pgx.Identifier
	// copyColumns records the column names passed to CopyFrom.
	copyColumns []string
	// copyRows records the row slices drained by CopyFrom.
	copyRows [][]any
	// errCopy is the error returned by CopyFrom.
	errCopy error
}

// testEnum models a custom PostgreSQL string enum type for CopyFrom tests.
type testEnum string

// mockTx is a mock transaction implementation for testing.
type mockTx struct {
	pgx.Tx
	db         *mockDb
	err        error
	committed  bool
	rolledBack bool
}

// mockRow is a mock row for database scanning.
type mockRow struct {
	// value is the single mocked int64 value.
	value int64
	// err is the mocked scan error.
	err error
}

// mockRows is a mock of pgx.Rows for testing database queries.
type mockRows struct {
	// cols is the names of the mock columns.
	cols []string
	// records contains the mocked query result rows.
	records [][]any
	// cursor is the current row index.
	cursor int
	// closed indicates if the rows were closed.
	closed bool
	// errRows is the error returned by Err.
	errRows error
}

// mockRelation is a stub contract.Relation for testing Get eager loading.
type mockRelation struct {
	called  bool
	parents []testModel
	err     error
}

// testModel is a simple model structure for testing ORM capabilities.
type testModel struct {
	// ID is the unique identifier of the test model.
	ID int64 `db:"id"`
	// Email is the email address of the test model.
	Email string `db:"email"`
}

// testMutator is a mutator structure for the test model.
type testMutator struct {
	// ID is the unique identifier pointer.
	ID *int64 `db:"id"`
	// Email is the email address pointer.
	Email *string `db:"email"`
}

// testSchema defines columns for the test model.
var testSchema = struct {
	ID    column.NumericColumn[*testModel, int64]
	Name  column.StringColumn[*testModel, string]
	Email column.StringColumn[*testModel, string]
	Age   column.NullableNumericColumn[*testModel, int]
}{
	ID: column.NumericColumn[*testModel, int64]{
		Name: "id",
	},
	Name: column.StringColumn[*testModel, string]{
		Name: "name",
	},
	Email: column.StringColumn[*testModel, string]{
		Name: "email",
	},
	Age: column.NullableNumericColumn[*testModel, int]{
		Name: "age",
	},
}

// testTable specifies the database table metadata for testModel.
var testTable = contract.TableMetadata[*testModel]{
	SchemaName: "public",
	TableName:  "users",
	DefaultColumns: []contract.Column[*testModel]{
		testSchema.ID,
		testSchema.Email,
	},
}

// Exec executes a SQL command against the mock database.
func (m *mockDb) Exec(
	_ context.Context,
	_ string,
	_ ...any,
) (pgconn.CommandTag, error) {
	return m.execResult, m.errExec
}

// Query runs a query and returns mock rows.
func (m *mockDb) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}
	m.recordedSQL = append(m.recordedSQL, sql)
	m.recordedArgs = append(m.recordedArgs, args)
	if m.errQuery != nil {
		return nil, m.errQuery
	}
	if len(m.queryQueue) > 0 {
		next := m.queryQueue[0]
		m.queryQueue = m.queryQueue[1:]
		return next, nil
	}
	return m.queryRows, nil
}

// QueryRow runs a query expecting a single row return.
func (m *mockDb) QueryRow(
	_ context.Context,
	_ string,
	_ ...any,
) pgx.Row {
	return m.queryRowValue
}

// Begin starts a mock transaction.
func (m *mockDb) Begin(
	_ context.Context,
) (pgx.Tx, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.mockTx != nil {
		return m.mockTx, nil
	}
	return &mockTx{db: m}, nil
}

// BeginTx starts a mock transaction with options.
func (m *mockDb) BeginTx(
	_ context.Context,
	_ pgx.TxOptions,
) (pgx.Tx, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.mockTx != nil {
		return m.mockTx, nil
	}
	return &mockTx{db: m}, nil
}

// CopyFrom drains rowSrc and records the COPY invocation on m.
func (m *mockDb) CopyFrom(
	_ context.Context,
	tableName pgx.Identifier,
	columnNames []string,
	rowSrc pgx.CopyFromSource,
) (int64, error) {
	m.copyCalls++
	m.copyTable = tableName
	m.copyColumns = columnNames
	if m.errCopy != nil {
		return 0, m.errCopy
	}

	var copied int64
	for rowSrc.Next() {
		vals, err := rowSrc.Values()
		if err != nil {
			return 0, err
		}

		m.copyRows = append(m.copyRows, vals)
		copied++
	}

	return copied, rowSrc.Err()
}

// Exec delegates to mockDb.
func (m *mockTx) Exec(
	ctx context.Context,
	sql string,
	arguments ...any,
) (pgconn.CommandTag, error) {
	return m.db.Exec(ctx, sql, arguments...)
}

// Query delegates to mockDb.
func (m *mockTx) Query(
	ctx context.Context,
	sql string,
	arguments ...any,
) (pgx.Rows, error) {
	return m.db.Query(ctx, sql, arguments...)
}

// QueryRow delegates to mockDb.
func (m *mockTx) QueryRow(
	ctx context.Context,
	sql string,
	arguments ...any,
) pgx.Row {
	return m.db.QueryRow(ctx, sql, arguments...)
}

// Begin simulates starting a nested transaction.
func (m *mockTx) Begin(_ context.Context) (pgx.Tx, error) {
	return m, nil
}

// CopyFrom delegates to mockDb.
func (m *mockTx) CopyFrom(
	ctx context.Context,
	tableName pgx.Identifier,
	columnNames []string,
	rowSrc pgx.CopyFromSource,
) (int64, error) {
	return m.db.CopyFrom(ctx, tableName, columnNames, rowSrc)
}

// Commit simulates committing a transaction.
func (m *mockTx) Commit(_ context.Context) error {
	m.committed = true
	return m.err
}

// Rollback simulates rolling back a transaction.
func (m *mockTx) Rollback(_ context.Context) error {
	m.rolledBack = true
	return m.err
}

// Scan scans mock database columns into destination variables.
func (r *mockRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) == 0 {
		return nil
	}
	switch d := dest[0].(type) {
	case *int64:
		*d = r.value
	case *uint64:
		*d = uint64(r.value)
	case *float64:
		*d = float64(r.value)
	case *any:
		*d = r.value
	}
	return nil
}

// Close closes the mock rows cursor.
func (m *mockRows) Close() {
	m.closed = true
}

// CommandTag returns the command tag for the query.
func (m *mockRows) CommandTag() pgconn.CommandTag {
	return pgconn.CommandTag{}
}

// Conn returns the underlying connection.
func (m *mockRows) Conn() *pgx.Conn {
	return nil
}

// RawValues returns raw values for the row.
func (m *mockRows) RawValues() [][]byte {
	return nil
}

// Err returns any query error.
func (m *mockRows) Err() error {
	return m.errRows
}

// Next advances the cursor to the next record.
func (m *mockRows) Next() bool {
	if m.cursor < len(m.records) {
		m.cursor++
		return true
	}
	return false
}

// Scan scans columns of the current row into destination values.
func (m *mockRows) Scan(dest ...any) error {
	if m.cursor <= 0 || m.cursor-1 >= len(m.records) {
		return errors.New("out of bounds scan")
	}
	row := m.records[m.cursor-1]
	for i, val := range row {
		if i >= len(dest) {
			break
		}
		reflectValue := reflectHydrate(dest[i], val)
		if !reflectValue {
			return errors.New("failed scanning type")
		}
	}
	return nil
}

// Values returns the values of the current row.
func (m *mockRows) Values() ([]any, error) {
	return nil, nil
}

// FieldDescriptions returns mock field descriptions.
func (m *mockRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

// TypeMap returns the type map for the rows.
func (m *mockRows) TypeMap() *pgtype.Map {
	return nil
}

// reflectHydrate populates destination pointer with source value.
func reflectHydrate(
	dest any,
	src any,
) bool {
	switch d := dest.(type) {
	case *int64:
		s, ok := src.(int64)
		if ok {
			*d = s
			return true
		}
	case *string:
		s, ok := src.(string)
		if ok {
			*d = s
			return true
		}
	case *any:
		*d = src
		return true
	}
	return false
}

// testModelHydrate hydrates a testModel with the specified columns.
func testModelHydrate(
	model *testModel,
	columns []string,
) []any {
	pointers := make([]any, len(columns))
	for i, col := range columns {
		switch col {
		case "id":
			pointers[i] = &model.ID
		case "email":
			pointers[i] = &model.Email
		default:
			var discard any
			pointers[i] = &discard
		}
	}
	return pointers
}

// GetRelationQuery returns nil for the mock relation.
func (m *mockRelation) GetRelationQuery() contract.QueryStateProvider {
	return nil
}

// EagerLoad records parents and returns m.err.
func (m *mockRelation) EagerLoad(
	_ context.Context,
	_ contract.DB,
	parents []testModel,
) error {
	m.called = true
	m.parents = parents
	return m.err
}

// testMutatorDehydrate dehydrates a testMutator into columns and values.
func testMutatorDehydrate(
	mutator *testMutator,
) ([]string, []any) {
	var cols []string
	var vals []any
	if mutator.ID != nil {
		cols = append(cols, "id")
		vals = append(vals, *mutator.ID)
	}
	if mutator.Email != nil {
		cols = append(cols, "email")
		vals = append(vals, *mutator.Email)
	}
	return cols, vals
}
