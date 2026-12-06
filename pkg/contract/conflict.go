package contract

// OnConflictClause represents the compiled metadata for conflict resolution.
type OnConflictClause struct {
	// Action is the conflict resolution behavior (DO NOTHING or DO UPDATE).
	Action OnConflictAction

	// ConflictColumns lists the column names forming the conflict target.
	ConflictColumns []string

	// UpdateColumns lists the column names updated on conflict.
	UpdateColumns []string
}

// OnConflictAction represents the resolution action when an insert conflicts.
type OnConflictAction int

// OnConflictNone represents the default action of ON CONFLICT.
const OnConflictNone OnConflictAction = 0

// OnConflictDoNothing performs no operation (DO NOTHING) ON CONFLICT.
const OnConflictDoNothing OnConflictAction = 1

// OnConflictDoUpdate performs an update (DO UPDATE) ON CONFLICT.
const OnConflictDoUpdate OnConflictAction = 2
