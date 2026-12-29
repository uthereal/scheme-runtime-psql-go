package multi

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/testutil"
)

// multiSchemaDDL defines the cross-schema database tables for testing.
const multiSchemaDDL = `
CREATE SCHEMA IF NOT EXISTS tenant;

CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE permissions (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE tenant.users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL,
    role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE
);

CREATE TABLE tenant.user_permissions (
    user_id BIGINT NOT NULL REFERENCES tenant.users(id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, permission_id)
);
`

// pgContainer holds the shared Postgres test container instance.
var pgContainer *testutil.PostgresContainer

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run starts the shared Postgres container, runs tests, and tears it down.
func run(m *testing.M) int {
	ctxStart, cancelStart := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancelStart()

	var err error
	pgContainer, err = testutil.StartPostgresContainer(ctxStart)
	if err != nil {
		_, _ = fmt.Fprintf(
			os.Stderr,
			"Failed to start Postgres container: %v\n",
			err,
		)
		return 1
	}
	defer func() {
		ctxStop, cancelStop := context.WithTimeout(
			context.WithoutCancel(ctxStart),
			30*time.Second,
		)
		defer cancelStop()
		_ = testutil.StopPostgresContainer(ctxStop, pgContainer)
	}()

	err = pgContainer.SetupTemplateDB(
		ctxStart,
		"multi_template_db",
		multiSchemaDDL,
	)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Failed to setup template DB: %v\n", err)
		return 1
	}

	return m.Run()
}

func Test_Integration_MultiSchema(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db, cleanup, err := pgContainer.CreateDB(ctx, t)
	require.NoError(t, err)
	defer cleanup()

	roleQuery := NewRoleQuery(db)
	permQuery := NewPermissionQuery(db)
	userQuery := NewTenantUserQuery(db)

	var adminRole *Role
	var guestRole *Role
	var readPerm *Permission
	var writePerm *Permission

	t.Run("Insert roles, permissions and tenant users", func(t *testing.T) {
		r1, err := roleQuery.InsertReturning(ctx, RoleMutator{
			Name: contract.Set[string]{IsSet: true, Value: "Administrator"},
		})
		require.NoError(t, err)
		assert.Greater(t, r1.ID, int64(0))
		assert.Equal(t, "Administrator", r1.Name)
		adminRole = r1

		r2, err := roleQuery.InsertReturning(ctx, RoleMutator{
			Name: contract.Set[string]{IsSet: true, Value: "Guest"},
		})
		require.NoError(t, err)
		assert.Greater(t, r2.ID, int64(0))
		assert.Equal(t, "Guest", r2.Name)
		guestRole = r2

		p1, err := permQuery.InsertReturning(ctx, PermissionMutator{
			Name: contract.Set[string]{IsSet: true, Value: "read"},
		})
		require.NoError(t, err)
		assert.Greater(t, p1.ID, int64(0))
		assert.Equal(t, "read", p1.Name)
		readPerm = p1

		p2, err := permQuery.InsertReturning(ctx, PermissionMutator{
			Name: contract.Set[string]{IsSet: true, Value: "write"},
		})
		require.NoError(t, err)
		assert.Greater(t, p2.ID, int64(0))
		assert.Equal(t, "write", p2.Name)
		writePerm = p2

		u1, err := userQuery.InsertReturning(ctx, TenantUserMutator{
			Email: contract.Set[string]{
				IsSet: true,
				Value: "user1@tenant.example.com",
			},
			Status: contract.Set[UserStatus]{
				IsSet: true,
				Value: UserStatusActive,
			},
			RoleID: contract.Set[int64]{
				IsSet: true,
				Value: adminRole.ID,
			},
		})
		require.NoError(t, err)
		assert.Greater(t, u1.ID, int64(0))

		u2, err := userQuery.InsertReturning(ctx, TenantUserMutator{
			Email: contract.Set[string]{
				IsSet: true,
				Value: "user2@tenant.example.com",
			},
			Status: contract.Set[UserStatus]{
				IsSet: true,
				Value: UserStatusInactive,
			},
			RoleID: contract.Set[int64]{
				IsSet: true,
				Value: adminRole.ID,
			},
		})
		require.NoError(t, err)
		assert.Greater(t, u2.ID, int64(0))

		u3, err := userQuery.InsertReturning(ctx, TenantUserMutator{
			Email: contract.Set[string]{
				IsSet: true,
				Value: "user3@tenant.example.com",
			},
			Status: contract.Set[UserStatus]{
				IsSet: true,
				Value: UserStatusActive,
			},
			RoleID: contract.Set[int64]{
				IsSet: true,
				Value: guestRole.ID,
			},
		})
		require.NoError(t, err)
		assert.Greater(t, u3.ID, int64(0))

		// Insert tenant.user_permissions pivot entries
		_, err = db.Exec(
			ctx,
			"INSERT INTO tenant.user_permissions (user_id, permission_id) VALUES ($1, $2), ($3, $4), ($5, $6)",
			u1.ID, readPerm.ID,
			u1.ID, writePerm.ID,
			u3.ID, readPerm.ID,
		)
		require.NoError(t, err)
	})

	t.Run("Eager Load: TenantUser -> Role (BelongsTo)", func(t *testing.T) {
		users, err := NewTenantUserQuery(db).
			With(Schema.Tenant.TenantUser.Role).
			Where(Schema.Tenant.TenantUser.Email.Eq("user1@tenant.example.com")).
			Get(ctx)
		require.NoError(t, err)
		require.Len(t, users, 1)

		u := users[0]
		require.NotNil(t, u.Role)
		assert.Equal(t, adminRole.ID, u.Role.ID)
		assert.Equal(t, "Administrator", u.Role.Name)
	})

	t.Run("Eager Load: Role -> TenantUser (HasMany)", func(t *testing.T) {
		roles, err := NewRoleQuery(db).
			With(Schema.Public.Role.Users).
			Where(Schema.Public.Role.ID.Eq(adminRole.ID)).
			Get(ctx)
		require.NoError(t, err)
		require.Len(t, roles, 1)

		r := roles[0]
		require.Len(t, r.Users, 2)
		assert.Equal(t, "user1@tenant.example.com", r.Users[0].Email)
		assert.Equal(t, "user2@tenant.example.com", r.Users[1].Email)
	})

	t.Run(
		"Eager Load: TenantUser -> Permissions (BelongsToMany)",
		func(t *testing.T) {
			users, err := NewTenantUserQuery(db).
				With(Schema.Tenant.TenantUser.Permissions).
				Where(Schema.Tenant.TenantUser.Email.Eq("user1@tenant.example.com")).
				Get(ctx)
			require.NoError(t, err)
			require.Len(t, users, 1)

			u := users[0]
			require.Len(t, u.Permissions, 2)
			assert.Equal(t, "read", u.Permissions[0].Name)
			assert.Equal(t, "write", u.Permissions[1].Name)

			users3, err := NewTenantUserQuery(db).
				With(Schema.Tenant.TenantUser.Permissions).
				Where(Schema.Tenant.TenantUser.Email.Eq("user3@tenant.example.com")).
				Get(ctx)
			require.NoError(t, err)
			require.Len(t, users3, 1)

			u3 := users3[0]
			require.Len(t, u3.Permissions, 1)
			assert.Equal(t, "read", u3.Permissions[0].Name)
		})

	t.Run("Cross-Schema Enum Filtering", func(t *testing.T) {
		activeUsers, err := NewTenantUserQuery(db).
			Where(Schema.Tenant.TenantUser.Status.Eq(UserStatusActive)).
			OrderBy(Schema.Tenant.TenantUser.Email.Asc()).
			Get(ctx)
		require.NoError(t, err)
		require.Len(t, activeUsers, 2)
		assert.Equal(t, "user1@tenant.example.com", activeUsers[0].Email)
		assert.Equal(t, "user3@tenant.example.com", activeUsers[1].Email)
	})

	t.Run("Cross-Schema Pagination", func(t *testing.T) {
		pag, err := NewTenantUserQuery(db).
			OrderBy(Schema.Tenant.TenantUser.Email.Asc()).
			Paginate(ctx, 1, 1)
		require.NoError(t, err)
		assert.True(t, pag.HasMore)
		require.Len(t, pag.Items, 1)
		assert.Equal(t, "user2@tenant.example.com", pag.Items[0].Email)
	})

	t.Run("Cross-Schema AIP-160 Global Filtering", func(t *testing.T) {
		// 1. Enum filter + global filter matching user1
		q, err := NewTenantUserQuery(db).WhereAip160(
			`status = "active" AND "user1"`,
			GlobalTenantUserAip160Fields,
			MapTenantUserColumnToAip160Field,
		)
		require.NoError(t, err)
		matchedUsers, err := q.Get(ctx)
		require.NoError(t, err)
		require.Len(t, matchedUsers, 1)
		assert.Equal(t, "user1@tenant.example.com", matchedUsers[0].Email)

		// 2. Global search matching all active tenant users
		q, err = NewTenantUserQuery(db).WhereAip160(
			`status = "active" AND "tenant.example.com"`,
			GlobalTenantUserAip160Fields,
			MapTenantUserColumnToAip160Field,
		)
		require.NoError(t, err)
		matchedUsers, err = q.OrderBy(
			Schema.Tenant.TenantUser.Email.Asc(),
		).Get(ctx)
		require.NoError(t, err)
		require.Len(t, matchedUsers, 2)
		assert.Equal(t, "user1@tenant.example.com", matchedUsers[0].Email)
		assert.Equal(t, "user3@tenant.example.com", matchedUsers[1].Email)

		// 3. Unquoted global string literal fails fast
		_, err = NewTenantUserQuery(db).WhereAip160(
			`status = "active" AND user1@tenant.example.com`,
			GlobalTenantUserAip160Fields,
			MapTenantUserColumnToAip160Field,
		)
		require.Error(t, err)

		// 4. Cross-schema BelongsToMany NewRelationField + BelongsTo Order
		q, err = NewTenantUserQuery(db).WhereAip160(
			`permission = "write"`,
			GlobalTenantUserAip160Fields,
			MapTenantUserColumnToAip160Field,
		)
		require.NoError(t, err)
		writers, err := q.Get(ctx)
		require.NoError(t, err)
		require.Len(t, writers, 1)
		assert.Equal(t, "user1@tenant.example.com", writers[0].Email)

		orderedByRole, err := NewTenantUserQuery(db).
			OrderBy(Schema.Tenant.TenantUser.Role.Order(
				Schema.Public.Role.Name, orm.SortDesc,
			)).
			OrderBy(Schema.Tenant.TenantUser.Email.Asc()).
			Get(ctx)
		require.NoError(t, err)
		require.Len(t, orderedByRole, 3)
		assert.Equal(t, "user3@tenant.example.com", orderedByRole[0].Email)
	})
}
