package single

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160/fields"
)

// aip160FieldMap maps column names to AIP-160 field evaluators.
type aip160FieldMap = map[string]contract.Aip160Field[contract.Where]

// GlobalGroupAip160Fields defines global search fields for Group models.
var GlobalGroupAip160Fields = []contract.Aip160Field[contract.Where]{
	fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.Group.Name),
}

// MapGroupColumnToAip160Field maps Group column names to AIP-160 fields.
var MapGroupColumnToAip160Field = aip160FieldMap{
	"id": fields.NewUUIDField[
		uuid.UUID,
		contract.Where,
	](Schema.Public.Group.ID),
	"name": fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.Group.Name),
}

// GlobalPostAip160Fields defines global search fields for Post models.
var GlobalPostAip160Fields = []contract.Aip160Field[contract.Where]{
	fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.Post.Title),
	fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.Post.Content),
}

// MapPostColumnToAip160Field maps Post column names to AIP-160 fields.
var MapPostColumnToAip160Field = aip160FieldMap{
	"id": fields.NewIntegerField[
		int64,
		contract.Where,
	](Schema.Public.Post.ID),
	"title": fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.Post.Title),
	"content": fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.Post.Content),
	"rating": fields.NewDecimalField[
		pgtype.Numeric,
		contract.Where,
	](Schema.Public.Post.Rating),
}

// GlobalUserAip160Fields defines global search fields for User models.
var GlobalUserAip160Fields = []contract.Aip160Field[contract.Where]{
	fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.User.Email),
}

// MapUserColumnToAip160Field maps User column names to AIP-160 fields.
var MapUserColumnToAip160Field = aip160FieldMap{
	"id": fields.NewIntegerField[
		int64,
		contract.Where,
	](Schema.Public.User.ID),
	"email": fields.NewStringField[
		string,
		contract.Where,
	](Schema.Public.User.Email),
	"age": fields.NewIntegerField[
		int,
		contract.Where,
	](Schema.Public.User.Age),
}
