package multi

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160/fields"
)

// GlobalTenantUserAip160Fields defines global search fields for TenantUser.
var GlobalTenantUserAip160Fields = []orm.Aip160Field[*TenantUser]{
	fields.NewStringField(Schema.Tenant.TenantUser.Email),
}

// MapTenantUserColumnToAip160Field maps TenantUser columns to AIP-160
// fields. Relation fields are registered in relations.go's init after Schema
// relation structs are populated.
var MapTenantUserColumnToAip160Field = map[string]orm.Aip160Field[*TenantUser]{
	"id":     fields.NewIntegerField(Schema.Tenant.TenantUser.ID),
	"email":  fields.NewStringField(Schema.Tenant.TenantUser.Email),
	"status": fields.NewStringEnumField(Schema.Tenant.TenantUser.Status),
}
