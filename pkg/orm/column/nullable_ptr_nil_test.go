package column

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

func Test_NullableColumns_EqPtrNeqPtr_Nil(t *testing.T) {
	t.Parallel()

	colBase := NullableColumn[any, int]{
		Column: Column[any, int]{Name: "col"},
	}
	colUUID := NullableUUIDColumn[any]{
		UUIDColumn: UUIDColumn[any]{
			Column: Column[any, uuid.UUID]{Name: "season_id"},
		},
	}
	colStr := NullableStringColumn[any, string]{
		StringColumn: StringColumn[any, string]{
			Column: Column[any, string]{Name: "name"},
		},
	}
	colNum := NullableNumericColumn[any, int64]{
		NumericColumn: NumericColumn[any, int64]{
			Column: Column[any, int64]{Name: "score"},
		},
	}
	colArr := NullableArrayColumn[any, string]{
		ArrayColumn: ArrayColumn[any, string]{
			Column: Column[any, []string]{Name: "tags"},
		},
	}
	colJSON := NullableJSONColumn[any, map[string]any]{
		JSONColumn: JSONColumn[any, map[string]any]{
			Column: Column[any, map[string]any]{Name: "meta"},
		},
	}
	colByte := NullableByteColumn[any]{
		ByteColumn: ByteColumn[any]{
			Column: Column[any, []byte]{Name: "raw"},
		},
	}
	colInterval := NullableIntervalColumn[any, pgtype.Interval]{
		IntervalColumn: IntervalColumn[any, pgtype.Interval]{
			Column: Column[any, pgtype.Interval]{Name: "dur"},
		},
	}
	colGeo := NullableGeoColumn[any, string]{
		GeoColumn: GeoColumn[any, string]{
			Column: Column[any, string]{Name: "loc"},
		},
	}

	tests := []struct {
		name   string
		eqNil  func() contract.ModelWhere[any]
		neqNil func() contract.ModelWhere[any]
		column string
	}{
		{
			name:   "NullableColumn",
			column: "col",
			eqNil:  func() contract.ModelWhere[any] { return colBase.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colBase.NeqPtr(nil) },
		},
		{
			name:   "NullableUUIDColumn",
			column: "season_id",
			eqNil:  func() contract.ModelWhere[any] { return colUUID.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colUUID.NeqPtr(nil) },
		},
		{
			name:   "NullableStringColumn",
			column: "name",
			eqNil:  func() contract.ModelWhere[any] { return colStr.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colStr.NeqPtr(nil) },
		},
		{
			name:   "NullableNumericColumn",
			column: "score",
			eqNil:  func() contract.ModelWhere[any] { return colNum.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colNum.NeqPtr(nil) },
		},
		{
			name:   "NullableArrayColumn",
			column: "tags",
			eqNil:  func() contract.ModelWhere[any] { return colArr.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colArr.NeqPtr(nil) },
		},
		{
			name:   "NullableJSONColumn",
			column: "meta",
			eqNil:  func() contract.ModelWhere[any] { return colJSON.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colJSON.NeqPtr(nil) },
		},
		{
			name:   "NullableByteColumn",
			column: "raw",
			eqNil:  func() contract.ModelWhere[any] { return colByte.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colByte.NeqPtr(nil) },
		},
		{
			name:   "NullableIntervalColumn",
			column: "dur",
			eqNil:  func() contract.ModelWhere[any] { return colInterval.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colInterval.NeqPtr(nil) },
		},
		{
			name:   "NullableGeoColumn",
			column: "loc",
			eqNil:  func() contract.ModelWhere[any] { return colGeo.EqPtr(nil) },
			neqNil: func() contract.ModelWhere[any] { return colGeo.NeqPtr(nil) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			eqNull, ok := tt.eqNil().WhereClause().(where.NullWhere)
			require.True(t, ok)
			assert.Equal(t, tt.column, eqNull.Column)
			assert.False(t, eqNull.Not)

			neqNull, ok := tt.neqNil().WhereClause().(where.NullWhere)
			require.True(t, ok)
			assert.Equal(t, tt.column, neqNull.Column)
			assert.True(t, neqNull.Not)
		})
	}
}
