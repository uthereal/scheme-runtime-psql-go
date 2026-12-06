package multi

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160/fields"
)

// aip160FieldMap maps column names to AIP-160 field evaluators.
type aip160FieldMap = map[string]contract.Aip160Field[contract.Where]

// GlobalTenantUserAip160Fields defines global search fields for TenantUser.
var GlobalTenantUserAip160Fields = []contract.Aip160Field[contract.Where]{
	fields.NewStringField[
		string,
		contract.Where,
	](Schema.Tenant.TenantUser.Email),
}

// MapTenantUserColumnToAip160Field maps TenantUser columns to AIP-160
// fields.
var MapTenantUserColumnToAip160Field = aip160FieldMap{
	"id": fields.NewIntegerField[
		int64,
		contract.Where,
	](Schema.Tenant.TenantUser.ID),
	"email": fields.NewStringField[
		string,
		contract.Where,
	](Schema.Tenant.TenantUser.Email),
	"status": fields.NewStringEnumField[
		UserStatus,
		contract.Where,
	](Schema.Tenant.TenantUser.Status),
}
