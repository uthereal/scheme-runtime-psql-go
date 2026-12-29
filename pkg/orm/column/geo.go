package column

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

// GeoColumn represents a strongly-typed column schema for database
// geometric types.
type GeoColumn[Model any, GeoType any] struct {
	Column[Model, GeoType]
}

// NullableGeoColumn represents a strongly-typed column schema for nullable
// geometric fields.
type NullableGeoColumn[Model any, GeoType any] struct {
	GeoColumn[Model, GeoType]
}

// Overlaps returns a condition checking if two geometric objects overlap.
func (c GeoColumn[Model, GeoType]) Overlaps(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoOverlaps, val)
}

// Contains returns a condition checking if this geometric object contains
// another.
func (c GeoColumn[Model, GeoType]) Contains(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoContains, val)
}

// ContainedBy returns a condition checking if this geometric object is
// contained within another.
func (c GeoColumn[Model, GeoType]) ContainedBy(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoContainedBy, val)
}

// StrictLeft returns a condition checking if this geometric object is strictly
// to the left of another.
func (c GeoColumn[Model, GeoType]) StrictLeft(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoStrictLeft, val)
}

// StrictRight returns a condition checking if this geometric object is
// strictly to the right of another.
func (c GeoColumn[Model, GeoType]) StrictRight(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoStrictRight, val)
}

// Below returns a condition checking if this geometric object is below
// another.
func (c GeoColumn[Model, GeoType]) Below(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoBelow, val)
}

// Above returns a condition checking if this geometric object is above
// another.
func (c GeoColumn[Model, GeoType]) Above(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoAbove, val)
}

// Distance returns a condition checking the distance between two geometric
// objects.
func (c GeoColumn[Model, GeoType]) Distance(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoDistance, val)
}

// ClosestProx returns a condition checking proximity between two geometric
// objects.
func (c GeoColumn[Model, GeoType]) ClosestProx(
	val GeoType,
) contract.ModelWhere[Model] {
	return basicWhere[Model](c.Name, contract.OpGeoClosestProx, val)
}

// IsNull returns a condition checking if this column is NULL.
func (
	c NullableGeoColumn[Model, GeoType],
) IsNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, false)
}

// IsNotNull returns a condition checking if this column is NOT NULL.
func (
	c NullableGeoColumn[Model, GeoType],
) IsNotNull() contract.ModelWhere[Model] {
	return nullWhere[Model](c.Name, true)
}

// EqPtr returns an equality check condition against a pointer value, or IS
// NULL when val is nil.
func (c NullableGeoColumn[Model, GeoType]) EqPtr(
	val *GeoType,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNull()
	}

	return c.Eq(*val)
}

// NeqPtr returns an inequality check condition against a pointer value, or IS
// NOT NULL when val is nil.
func (c NullableGeoColumn[Model, GeoType]) NeqPtr(
	val *GeoType,
) contract.ModelWhere[Model] {
	if val == nil {
		return c.IsNotNull()
	}

	return c.Neq(*val)
}

// AscNullsFirst returns an ascending sort order with NULL values first.
func (
	c NullableGeoColumn[Model, GeoType],
) AscNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsFirst)
}

// AscNullsLast returns an ascending sort order with NULL values last.
func (
	c NullableGeoColumn[Model, GeoType],
) AscNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortAsc, contract.NullsLast)
}

// DescNullsFirst returns a descending sort order with NULL values first.
func (
	c NullableGeoColumn[Model, GeoType],
) DescNullsFirst() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsFirst)
}

// DescNullsLast returns a descending sort order with NULL values last.
func (
	c NullableGeoColumn[Model, GeoType],
) DescNullsLast() contract.ModelOrder[Model] {
	return columnOrder[Model](c.Name, contract.SortDesc, contract.NullsLast)
}
