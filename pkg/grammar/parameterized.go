package grammar

import "strconv"

// bindingsTracker tracks positional parameter values for prepared statements.
type bindingsTracker struct {
	values []any
}

// Bind appends val to the tracker and returns its PostgreSQL positional
// placeholder ($1, $2, ...).
func (b *bindingsTracker) Bind(val any) string {
	b.values = append(b.values, val)
	return "$" + strconv.Itoa(len(b.values))
}
