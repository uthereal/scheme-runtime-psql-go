package contract

// Column represents a column associated with a specific Model,
// carrying its physical column name and PostgreSQL type-serialization helpers.
type Column[Model any] interface {
	QualifiedColumn

	// ColumnName returns the physical name of the column in the database
	// table.
	ColumnName() string

	// PostgresCast returns the PostgreSQL cast suffix (e.g., "::bigint[]",
	// "::text[]").
	PostgresCast() string

	// ToTypedSlice converts a generic slice of []any to a strongly-typed
	// slice of this column's type.
	ToTypedSlice(slice []any) any

	// IsArray returns true if this column is an array type in the database.
	IsArray() bool
}

// QualifiedColumn provides a schema- and table-qualified column identifier
// for column-to-column comparisons in correlated subqueries and joins.
type QualifiedColumn interface {
	// QualifiedColumnName returns "schema.table.column".
	QualifiedColumnName() string
}

// TypedQualifiedColumn pairs a schema- and table-qualified column identifier
// with its compile-time Go value type T for column-to-column comparisons.
type TypedQualifiedColumn[T any] interface {
	QualifiedColumn

	// BindType returns the zero value of T to bind column comparisons at
	// compile time.
	BindType() (zero T)
}

// TypedColumn pairs a Model-bound Column with its compile-time Go value
// type T.
type TypedColumn[Model any, T any] interface {
	Column[Model]

	// BindType returns the zero value of T to bind column operations at
	// compile time.
	BindType() (zero T)
}
