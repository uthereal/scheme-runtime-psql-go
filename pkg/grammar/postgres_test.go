package grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewPostgresGrammar(t *testing.T) {
	t.Parallel()

	assert.NotNil(t, NewPostgresGrammar())
}

func Test_SanitizeColumn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "star", in: "*", want: "*"},
		{name: "table star", in: "users.*", want: `"users".*`},
		{name: "schema table star", in: "public.users.*", want: `"public"."users".*`},
		{name: "simple column", in: "id", want: `"id"`},
		{name: "qualified column", in: "users.id", want: `"users"."id"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, sanitizeColumn(tt.in))
		})
	}
}

func Test_SanitizeTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		schema string
		table  string
		want   string
	}{
		{name: "with schema", schema: "public", table: "users", want: `"public"."users"`},
		{name: "without schema", schema: "", table: "users", want: `"users"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, sanitizeTable(tt.schema, tt.table))
		})
	}
}

func Test_JoinSanitizedColumns(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "", joinSanitizedColumns(nil))
	assert.Equal(t, `"id"`, joinSanitizedColumns([]string{"id"}))
	assert.Equal(t, `"id", "users"."email"`, joinSanitizedColumns([]string{"id", "users.email"}))
}
