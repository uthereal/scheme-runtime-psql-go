package single

import (
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/aip160/fields"
)

// GlobalGroupAip160Fields defines global search fields for Group models.
var GlobalGroupAip160Fields = []orm.Aip160Field[*Group]{
	fields.NewStringField(Schema.Public.Group.Name),
}

// MapGroupColumnToAip160Field maps Group column names to AIP-160 fields.
var MapGroupColumnToAip160Field = map[string]orm.Aip160Field[*Group]{
	"id":   fields.NewUUIDField(Schema.Public.Group.ID),
	"name": fields.NewStringField(Schema.Public.Group.Name),
}

// GlobalPostAip160Fields defines global search fields for Post models.
var GlobalPostAip160Fields = []orm.Aip160Field[*Post]{
	fields.NewStringField(Schema.Public.Post.Title),
	fields.NewStringField(Schema.Public.Post.Content),
}

// MapPostColumnToAip160Field maps Post column names to AIP-160 fields.
var MapPostColumnToAip160Field = map[string]orm.Aip160Field[*Post]{
	"id":      fields.NewIntegerField(Schema.Public.Post.ID),
	"title":   fields.NewStringField(Schema.Public.Post.Title),
	"content": fields.NewStringField(Schema.Public.Post.Content),
	"rating":  fields.NewDecimalField(Schema.Public.Post.Rating),
}

// GlobalUserAip160Fields defines global search fields for User models.
var GlobalUserAip160Fields = []orm.Aip160Field[*User]{
	fields.NewStringField(Schema.Public.User.Email),
}

// MapUserColumnToAip160Field maps User column names to AIP-160 fields.
var MapUserColumnToAip160Field = map[string]orm.Aip160Field[*User]{
	"id":    fields.NewIntegerField(Schema.Public.User.ID),
	"email": fields.NewStringField(Schema.Public.User.Email),
	"age":   fields.NewIntegerField(Schema.Public.User.Age),
}
