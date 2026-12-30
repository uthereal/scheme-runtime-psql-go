package relation

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/grammar"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
)

// relParent is a parent model fixture for relation tests.
type relParent struct {
	ID       int64
	TenantID int64
	Key      any
	Children []relChild
}

// relChild is a child model fixture for relation tests.
type relChild struct {
	ID       int64
	ParentID int64
	TenantID int64
	Name     string
}

// relMutator is a minimal mutator fixture for relation tests.
type relMutator struct{}

// relMockDB is a minimal contract.DB mock for relation eager-load tests.
type relMockDB struct {
	queries     []string
	args        [][]any
	queue       []*relMockRows
	errAtCall   map[int]error
	callCounter int
}

// relMockRows is a minimal pgx.Rows mock for relation eager-load tests.
type relMockRows struct {
	records [][]any
	cursor  int
	errScan error
	errRows error
}

// relStringer is a fmt.Stringer fixture for normalizeKey tests.
type relStringer struct {
	s string
}

// String returns the wrapped string.
func (r relStringer) String() string {
	return r.s
}

// newChildQB creates a QueryBuilder for relChild backed by db.
func newChildQB(db contract.DB) *orm.QueryBuilder[relChild, relMutator] {
	idCol := column.NumericColumn[*relChild, int64]{
		Column: column.Column[*relChild, int64]{Name: "id"},
	}
	parentCol := column.NumericColumn[*relChild, int64]{
		Column: column.Column[*relChild, int64]{Name: "parent_id"},
	}
	tenantCol := column.NumericColumn[*relChild, int64]{
		Column: column.Column[*relChild, int64]{Name: "tenant_id"},
	}
	nameCol := column.StringColumn[*relChild, string]{
		Column: column.Column[*relChild, string]{Name: "name"},
	}
	meta := contract.TableMetadata[*relChild]{
		SchemaName: "public",
		TableName:  "children",
		DefaultColumns: []contract.Column[*relChild]{
			idCol, parentCol, tenantCol, nameCol,
		},
	}
	hydrate := func(m *relChild, cols []string) []any {
		ptrs := make([]any, len(cols))
		for i, c := range cols {
			switch c {
			case "id":
				ptrs[i] = &m.ID
			case "parent_id":
				ptrs[i] = &m.ParentID
			case "tenant_id":
				ptrs[i] = &m.TenantID
			case "name":
				ptrs[i] = &m.Name
			default:
				var discard any
				ptrs[i] = &discard
			}
		}
		return ptrs
	}
	dehydrate := func(_ *relMutator) ([]string, []any) {
		return nil, nil
	}
	return orm.NewQueryBuilder[relChild, relMutator](
		db, grammar.NewPostgresGrammar(), meta, hydrate, dehydrate,
	)
}

// Exec returns an empty command tag for relMockDB.
func (m *relMockDB) Exec(
	_ context.Context,
	_ string,
	_ ...any,
) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

// Query records sql/args and pops the next queued relMockRows.
func (m *relMockDB) Query(
	_ context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	idx := m.callCounter
	m.callCounter++
	m.queries = append(m.queries, sql)
	m.args = append(m.args, args)

	err, ok := m.errAtCall[idx]
	if ok && err != nil {
		return nil, err
	}
	if len(m.queue) == 0 {
		return &relMockRows{}, nil
	}
	next := m.queue[0]
	m.queue = m.queue[1:]
	return next, nil
}

// QueryRow returns nil for relMockDB.
func (m *relMockDB) QueryRow(
	_ context.Context,
	_ string,
	_ ...any,
) pgx.Row {
	return nil
}

// Begin returns an unsupported error for relMockDB.
func (m *relMockDB) Begin(_ context.Context) (pgx.Tx, error) {
	return nil, errors.ErrUnsupported
}

// BeginTx returns an unsupported error for relMockDB.
func (m *relMockDB) BeginTx(
	_ context.Context,
	_ pgx.TxOptions,
) (pgx.Tx, error) {
	return nil, errors.ErrUnsupported
}

// CopyFrom returns an unsupported error for relMockDB.
func (m *relMockDB) CopyFrom(
	_ context.Context,
	_ pgx.Identifier,
	_ []string,
	_ pgx.CopyFromSource,
) (int64, error) {
	return 0, errors.ErrUnsupported
}

// Close is a no-op for relMockRows.
func (r *relMockRows) Close() {}

// Err returns the configured row iteration error.
func (r *relMockRows) Err() error {
	return r.errRows
}

// CommandTag returns an empty command tag.
func (r *relMockRows) CommandTag() pgconn.CommandTag {
	return pgconn.CommandTag{}
}

// FieldDescriptions returns nil.
func (r *relMockRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

// Next advances the row cursor.
func (r *relMockRows) Next() bool {
	if r.cursor < len(r.records) {
		r.cursor++
		return true
	}
	return false
}

// Scan populates destination pointers from the current mock row.
func (r *relMockRows) Scan(dest ...any) error {
	if r.errScan != nil {
		return r.errScan
	}
	row := r.records[r.cursor-1]
	for i, val := range row {
		if i >= len(dest) {
			break
		}
		switch d := dest[i].(type) {
		case *int64:
			*d = val.(int64)
		case *string:
			*d = val.(string)
		case *any:
			*d = val
		}
	}
	return nil
}

// Values returns nil.
func (r *relMockRows) Values() ([]any, error) {
	return nil, nil
}

// RawValues returns nil.
func (r *relMockRows) RawValues() [][]byte {
	return nil
}

// Conn returns nil.
func (r *relMockRows) Conn() *pgx.Conn {
	return nil
}

// TypeMap returns nil.
func (r *relMockRows) TypeMap() *pgtype.Map {
	return nil
}
