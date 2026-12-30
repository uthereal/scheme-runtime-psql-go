package multi

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/column"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/relation"
)

// Schema defines the type-safe column schema metadata.
var Schema = struct {
	Public struct {
		Role struct {
			ID    column.NumericColumn[*Role, int64]
			Name  column.StringColumn[*Role, string]
			Users relation.HasMany[Role, TenantUser, TenantUserMutator]
		}
		Permission struct {
			ID   column.NumericColumn[*Permission, int64]
			Name column.StringColumn[*Permission, string]
		}
	}
	Tenant struct {
		TenantUser struct {
			ID          column.NumericColumn[*TenantUser, int64]
			Email       column.StringColumn[*TenantUser, string]
			Status      column.StringColumn[*TenantUser, UserStatus]
			RoleID      column.NumericColumn[*TenantUser, int64]
			Role        relation.BelongsTo[TenantUser, Role, RoleMutator]
			Permissions relation.BelongsToMany[
				TenantUser,
				Permission,
				PermissionMutator,
			]
		}
	}
}{
	Public: struct {
		Role struct {
			ID    column.NumericColumn[*Role, int64]
			Name  column.StringColumn[*Role, string]
			Users relation.HasMany[Role, TenantUser, TenantUserMutator]
		}
		Permission struct {
			ID   column.NumericColumn[*Permission, int64]
			Name column.StringColumn[*Permission, string]
		}
	}{
		Role: struct {
			ID    column.NumericColumn[*Role, int64]
			Name  column.StringColumn[*Role, string]
			Users relation.HasMany[Role, TenantUser, TenantUserMutator]
		}{
			ID: column.NumericColumn[*Role, int64]{
				Schema: "public",
				Table:  "roles",
				Name:   "id",
			},
			Name: column.StringColumn[*Role, string]{
				Schema: "public",
				Table:  "roles",
				Name:   "name",
			},
		},
		Permission: struct {
			ID   column.NumericColumn[*Permission, int64]
			Name column.StringColumn[*Permission, string]
		}{
			ID: column.NumericColumn[*Permission, int64]{
				Schema: "public",
				Table:  "permissions",
				Name:   "id",
			},
			Name: column.StringColumn[*Permission, string]{
				Schema: "public",
				Table:  "permissions",
				Name:   "name",
			},
		},
	},
	Tenant: struct {
		TenantUser struct {
			ID          column.NumericColumn[*TenantUser, int64]
			Email       column.StringColumn[*TenantUser, string]
			Status      column.StringColumn[*TenantUser, UserStatus]
			RoleID      column.NumericColumn[*TenantUser, int64]
			Role        relation.BelongsTo[TenantUser, Role, RoleMutator]
			Permissions relation.BelongsToMany[
				TenantUser,
				Permission,
				PermissionMutator,
			]
		}
	}{
		TenantUser: struct {
			ID          column.NumericColumn[*TenantUser, int64]
			Email       column.StringColumn[*TenantUser, string]
			Status      column.StringColumn[*TenantUser, UserStatus]
			RoleID      column.NumericColumn[*TenantUser, int64]
			Role        relation.BelongsTo[TenantUser, Role, RoleMutator]
			Permissions relation.BelongsToMany[
				TenantUser,
				Permission,
				PermissionMutator,
			]
		}{
			ID: column.NumericColumn[*TenantUser, int64]{
				Schema: "tenant",
				Table:  "users",
				Name:   "id",
			},
			Email: column.StringColumn[*TenantUser, string]{
				Schema: "tenant",
				Table:  "users",
				Name:   "email",
			},
			Status: column.StringColumn[*TenantUser, UserStatus]{
				Schema: "tenant",
				Table:  "users",
				Name:   "status",
			},
			RoleID: column.NumericColumn[*TenantUser, int64]{
				Schema: "tenant",
				Table:  "users",
				Name:   "role_id",
			},
		},
	},
}
