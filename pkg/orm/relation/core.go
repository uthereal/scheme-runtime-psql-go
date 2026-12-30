package relation

import (
	"context"
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/contract"
	"github.com/uthereal/scheme-runtime-psql-go/pkg/orm/where"
)

// relationCol captures the non-generic naming methods of contract.Column.
type relationCol interface {
	ColumnName() string
	QualifiedColumnName() string
}

// correlatedQueryState wraps a child QueryStateProvider with correlation
// predicates and an optional FROM table alias.
type correlatedQueryState struct {
	base            contract.QueryStateProvider
	alias           string
	selectedColumns []string
	wheres          []contract.Where
	includeOrders   bool
	forceLimitOne   bool
}

// nestedQueryState provides a minimal QueryStateProvider implementation
// for compiling nested relationship conditions.
type nestedQueryState struct {
	wheres []contract.Where
}

// pivotQueryState provides a minimal QueryStateProvider for compiling
// correlated EXISTS checks against a BelongsToMany pivot table.
type pivotQueryState struct {
	schemaName string
	tableName  string
	wheres     []contract.Where
}

// selfRelationAlias aliases the inner table in self-referential subqueries.
const selfRelationAlias = "__scheme_rel"

// GetTableAlias returns the optional SQL alias for correlated subqueries.
func (c correlatedQueryState) GetTableAlias() string {
	return c.alias
}

// GetSchemaName returns the child schema name.
func (c correlatedQueryState) GetSchemaName() string {
	return c.base.GetSchemaName()
}

// GetTableName returns the child table name.
func (c correlatedQueryState) GetTableName() string {
	return c.base.GetTableName()
}

// GetDefaultColumns returns the child default columns.
func (c correlatedQueryState) GetDefaultColumns() []string {
	return c.base.GetDefaultColumns()
}

// GetSelectedColumns returns the correlated projection columns.
func (c correlatedQueryState) GetSelectedColumns() []string {
	return c.selectedColumns
}

// IsDistinct reports whether the child query is distinct.
func (c correlatedQueryState) IsDistinct() bool {
	return c.base.IsDistinct()
}

// GetAggregate returns the child aggregate state.
func (c correlatedQueryState) GetAggregate() *contract.AggregateState {
	return c.base.GetAggregate()
}

// GetWheres returns the merged customizer and correlation predicates.
func (c correlatedQueryState) GetWheres() []contract.Where {
	return c.wheres
}

// GetOrders returns child order clauses when enabled for scalar subqueries.
func (c correlatedQueryState) GetOrders() []contract.Order {
	if !c.includeOrders {
		return nil
	}

	return c.base.GetOrders()
}

// GetGroups returns the child GROUP BY columns.
func (c correlatedQueryState) GetGroups() []string {
	return c.base.GetGroups()
}

// GetHavings returns the child HAVING clauses.
func (c correlatedQueryState) GetHavings() []contract.Where {
	return c.base.GetHavings()
}

// GetLimit returns LIMIT 1 for scalar ordering subqueries or the child limit.
func (c correlatedQueryState) GetLimit() (uint64, bool) {
	if c.forceLimitOne {
		return 1, true
	}

	return c.base.GetLimit()
}

// GetOffset returns the child OFFSET value.
func (c correlatedQueryState) GetOffset() (uint64, bool) {
	return c.base.GetOffset()
}

// GetColumnCastAndTypedSlice delegates column cast metadata to base.
func (c correlatedQueryState) GetColumnCastAndTypedSlice(
	colName string,
	slice []any,
) (cast string, typed any, isArray bool) {
	return c.base.GetColumnCastAndTypedSlice(colName, slice)
}

// GetOnConflict returns nil for correlated subqueries.
func (c correlatedQueryState) GetOnConflict() *contract.OnConflictClause {
	return nil
}

// GetSchemaName returns the schema name for nested query state.
func (n nestedQueryState) GetSchemaName() string {
	return ""
}

// GetTableName returns the table name for nested query state.
func (n nestedQueryState) GetTableName() string {
	return ""
}

// GetDefaultColumns returns default columns for nested query state.
func (n nestedQueryState) GetDefaultColumns() []string {
	return nil
}

// GetSelectedColumns returns selected columns for nested query state.
func (n nestedQueryState) GetSelectedColumns() []string {
	return nil
}

// IsDistinct returns whether the nested query is distinct.
func (n nestedQueryState) IsDistinct() bool {
	return false
}

// GetAggregate returns aggregate state for nested query state.
func (n nestedQueryState) GetAggregate() *contract.AggregateState {
	return nil
}

// GetWheres returns the nested where conditions.
func (n nestedQueryState) GetWheres() []contract.Where {
	return n.wheres
}

// GetOrders returns order clauses for nested query state.
func (n nestedQueryState) GetOrders() []contract.Order {
	return nil
}

// GetGroups returns group by columns for nested query state.
func (n nestedQueryState) GetGroups() []string {
	return nil
}

// GetHavings returns having conditions for nested query state.
func (n nestedQueryState) GetHavings() []contract.Where {
	return nil
}

// GetLimit returns the limit and whether it is set.
func (n nestedQueryState) GetLimit() (uint64, bool) {
	return 0, false
}

// GetOffset returns the offset and whether it is set.
func (n nestedQueryState) GetOffset() (uint64, bool) {
	return 0, false
}

// GetColumnCastAndTypedSlice returns column cast suffix and typed slice.
func (n nestedQueryState) GetColumnCastAndTypedSlice(
	_ string,
	slice []any,
) (cast string, typed any, isArray bool) {
	return "", slice, false
}

// GetOnConflict returns nil for nested relation query state.
func (n nestedQueryState) GetOnConflict() *contract.OnConflictClause {
	return nil
}

// GetSchemaName returns the pivot table schema name.
func (p pivotQueryState) GetSchemaName() string {
	return p.schemaName
}

// GetTableName returns the pivot table name.
func (p pivotQueryState) GetTableName() string {
	return p.tableName
}

// GetDefaultColumns returns nil for pivot EXISTS subqueries.
func (p pivotQueryState) GetDefaultColumns() []string {
	return nil
}

// GetSelectedColumns returns nil so pivot EXISTS subqueries project *.
func (p pivotQueryState) GetSelectedColumns() []string {
	return nil
}

// IsDistinct returns false for pivot EXISTS subqueries.
func (p pivotQueryState) IsDistinct() bool {
	return false
}

// GetAggregate returns nil for pivot EXISTS subqueries.
func (p pivotQueryState) GetAggregate() *contract.AggregateState {
	return nil
}

// GetWheres returns the pivot correlation predicates.
func (p pivotQueryState) GetWheres() []contract.Where {
	return p.wheres
}

// GetOrders returns nil for pivot EXISTS subqueries.
func (p pivotQueryState) GetOrders() []contract.Order {
	return nil
}

// GetGroups returns nil for pivot EXISTS subqueries.
func (p pivotQueryState) GetGroups() []string {
	return nil
}

// GetHavings returns nil for pivot EXISTS subqueries.
func (p pivotQueryState) GetHavings() []contract.Where {
	return nil
}

// GetLimit returns unset limit for pivot EXISTS subqueries.
func (p pivotQueryState) GetLimit() (uint64, bool) {
	return 0, false
}

// GetOffset returns unset offset for pivot EXISTS subqueries.
func (p pivotQueryState) GetOffset() (uint64, bool) {
	return 0, false
}

// GetColumnCastAndTypedSlice returns empty cast metadata for pivot queries.
func (p pivotQueryState) GetColumnCastAndTypedSlice(
	_ string,
	slice []any,
) (cast string, typed any, isArray bool) {
	return "", slice, false
}

// GetOnConflict returns nil for pivot EXISTS subqueries.
func (p pivotQueryState) GetOnConflict() *contract.OnConflictClause {
	return nil
}

// buildCorrelatedStateCore constructs the correlated child QueryStateProvider
// without per-relation generic monomorphization.
func buildCorrelatedStateCore(
	base contract.QueryStateProvider,
	localCols []relationCol,
	foreignCols []relationCol,
	selectCols []relationCol,
	includeOrders bool,
	forceLimitOne bool,
) contract.QueryStateProvider {
	if base == nil ||
		len(localCols) == 0 ||
		len(localCols) != len(foreignCols) {
		return nil
	}

	parentSchema, parentTable := splitColumnQualifier(
		localCols[0], localCols[0].ColumnName(),
	)
	childSchema := base.GetSchemaName()
	childTable := base.GetTableName()
	if childTable == "" {
		childSchema, childTable = splitColumnQualifier(
			foreignCols[0], foreignCols[0].ColumnName(),
		)
	}

	var alias string
	if childTable != "" &&
		childSchema == parentSchema &&
		childTable == parentTable {
		alias = selfRelationAlias
	}

	correlations := make([]contract.Where, len(foreignCols))
	for i, fkCol := range foreignCols {
		localCol := localCols[i]
		childRef := qualifyChildColumn(alias, childSchema, childTable, fkCol)
		correlations[i] = where.ColumnWhere{
			First:    childRef,
			Operator: contract.OpEqual,
			Second:   localCol.QualifiedColumnName(),
			Boolean:  contract.BoolAnd,
		}
	}

	var projected []string
	if len(selectCols) > 0 {
		projected = make([]string, len(selectCols))
		for i, col := range selectCols {
			projected[i] = qualifyChildColumn(
				alias, childSchema, childTable, col,
			)
		}
	}

	return correlatedQueryState{
		base:            base,
		alias:           alias,
		selectedColumns: projected,
		wheres:          mergeCorrelatedWheres(base.GetWheres(), correlations),
		includeOrders:   includeOrders,
		forceLimitOne:   forceLimitOne,
	}
}

// buildPivotExistsCore builds the correlated child+pivot QueryStateProvider
// without per-relation generic monomorphization.
func buildPivotExistsCore(
	base contract.QueryStateProvider,
	localCol relationCol,
	childFKCol relationCol,
	pivotSchemaIn string,
	pivotTableIn string,
	pivotParentFK string,
	pivotChildFK string,
) contract.QueryStateProvider {
	if base == nil ||
		localCol == nil ||
		childFKCol == nil ||
		pivotTableIn == "" ||
		pivotParentFK == "" ||
		pivotChildFK == "" {
		return nil
	}

	parentSchema, parentTable := splitColumnQualifier(
		localCol, localCol.ColumnName(),
	)
	childSchema := base.GetSchemaName()
	childTable := base.GetTableName()
	if childTable == "" {
		childSchema, childTable = splitColumnQualifier(
			childFKCol, childFKCol.ColumnName(),
		)
	}

	var alias string
	if childTable != "" &&
		childSchema == parentSchema &&
		childTable == parentTable {
		alias = selfRelationAlias
	}

	pivotSchema, pivotTable := resolvePivotSchemaAndTable(
		pivotSchemaIn, pivotTableIn,
	)
	childRef := qualifyChildColumn(alias, childSchema, childTable, childFKCol)
	pivotExists := where.ExistsWhere{
		Query: pivotQueryState{
			schemaName: pivotSchema,
			tableName:  pivotTable,
			wheres: []contract.Where{
				where.ColumnWhere{
					First: qualifyTableColumn(
						pivotSchema, pivotTable, pivotParentFK,
					),
					Operator: contract.OpEqual,
					Second:   localCol.QualifiedColumnName(),
					Boolean:  contract.BoolAnd,
				},
				where.ColumnWhere{
					First: qualifyTableColumn(
						pivotSchema, pivotTable, pivotChildFK,
					),
					Operator: contract.OpEqual,
					Second:   childRef,
					Boolean:  contract.BoolAnd,
				},
			},
		},
		Not:     false,
		Boolean: contract.BoolAnd,
	}

	return correlatedQueryState{
		base:  base,
		alias: alias,
		wheres: mergeCorrelatedWheres(
			base.GetWheres(), []contract.Where{pivotExists},
		),
	}
}

// buildRelationKeyFilter constructs the single- or composite-key WHERE clause
// matching localKeys against foreignColNames.
func buildRelationKeyFilter(
	foreignColNames []string, localKeys []any,
) (contract.Where, bool) {
	if len(foreignColNames) == 1 {
		return where.InWhere{
			Column:  foreignColNames[0],
			Values:  localKeys,
			Boolean: contract.BoolAnd,
		}, true
	}

	compositeWheres := make([]contract.Where, 0, len(localKeys))
	for _, key := range localKeys {
		parts, ok := key.([]any)
		if !ok || len(parts) != len(foreignColNames) {
			continue
		}

		andWheres := make([]contract.Where, len(foreignColNames))
		for idx, colName := range foreignColNames {
			andWheres[idx] = where.BasicWhere{
				Column:   colName,
				Operator: contract.OpEqual,
				Value:    parts[idx],
				Boolean:  contract.BoolAnd,
			}
		}

		compositeWheres = append(compositeWheres, where.NestedWhere{
			Query:   nestedQueryState{wheres: andWheres},
			Boolean: contract.BoolOr,
		})
	}

	if len(compositeWheres) == 0 {
		return nil, false
	}

	return where.NestedWhere{
		Query:   nestedQueryState{wheres: compositeWheres},
		Boolean: contract.BoolAnd,
	}, true
}

// collectParentKeys deduplicates comparable parent keys via extractKey.
func collectParentKeys(
	parentCount int, extractKey func(i int) any,
) []any {
	localKeys := make([]any, 0, parentCount)
	mapKeyToSeen := make(map[any]bool, parentCount)
	for i := range parentCount {
		rawKey := extractKey(i)
		compKey := toComparableKey(rawKey)
		if compKey == nil || mapKeyToSeen[compKey] {
			continue
		}

		mapKeyToSeen[compKey] = true
		localKeys = append(localKeys, rawKey)
	}

	return localKeys
}

// queryPivotLinks queries the pivot table for localKeys and returns the
// parent->child key map alongside deduplicated raw child keys.
func queryPivotLinks(
	ctx context.Context,
	db contract.DB,
	pivotSchema string,
	pivotTableIn string,
	pivotParentFK string,
	pivotChildFK string,
	localKeys []any,
) (mapParentKeyToChildKeys map[any][]any, childKeys []any, err error) {
	pivotTable := sanitizePivotTable(pivotSchema, pivotTableIn)
	parentCol := pgx.Identifier{pivotParentFK}.Sanitize()
	childCol := pgx.Identifier{pivotChildFK}.Sanitize()

	sqlPivot := fmt.Sprintf(
		"SELECT %s, %s FROM %s WHERE %s = ANY($1)",
		parentCol,
		childCol,
		pivotTable,
		parentCol,
	)

	rows, err := db.Query(ctx, sqlPivot, localKeys)
	if err != nil {
		return nil, nil, fmt.Errorf("failed querying pivot table -> %w", err)
	}
	defer rows.Close()

	mapParentKeyToChildKeys = make(map[any][]any)
	mapChildKeyToIsSeen := make(map[any]bool)
	for rows.Next() {
		var parentKey any
		var childKey any
		err = rows.Scan(&parentKey, &childKey)
		if err != nil {
			return nil, nil, fmt.Errorf("failed scanning pivot row -> %w", err)
		}

		pKey := normalizeKey(parentKey)
		cKey := normalizeKey(childKey)
		if pKey == nil || cKey == nil {
			continue
		}

		mapParentKeyToChildKeys[pKey] = append(
			mapParentKeyToChildKeys[pKey],
			cKey,
		)
		if !mapChildKeyToIsSeen[cKey] {
			mapChildKeyToIsSeen[cKey] = true
			childKeys = append(childKeys, childKey)
		}
	}

	err = rows.Err()
	if err != nil {
		return nil, nil, fmt.Errorf("pivot row iteration error -> %w", err)
	}

	return mapParentKeyToChildKeys, childKeys, nil
}

// collectNormalizedParentKeys deduplicates normalized parent keys for pivot
// queries.
func collectNormalizedParentKeys(
	parentCount int, extractKey func(i int) any,
) []any {
	localKeys := make([]any, 0, parentCount)
	mapLocalKeyToIsSeen := make(map[any]bool, parentCount)
	for i := range parentCount {
		rawKey := derefValue(extractKey(i))
		normKey := normalizeKey(rawKey)
		if normKey != nil && !mapLocalKeyToIsSeen[normKey] {
			mapLocalKeyToIsSeen[normKey] = true
			localKeys = append(localKeys, rawKey)
		}
	}

	return localKeys
}

// splitColumnQualifier extracts the schema and table qualifier from col.
func splitColumnQualifier(
	col contract.QualifiedColumn,
	colName string,
) (schema string, table string) {
	qualified := col.QualifiedColumnName()
	if qualified == "" || qualified == colName {
		return "", ""
	}

	prefix := strings.TrimSuffix(qualified, "."+colName)
	s, t, hasDot := strings.Cut(prefix, ".")
	if hasDot {
		return s, t
	}

	return "", prefix
}

// qualifyChildColumn qualifies col with alias when set, or with childSchema
// and childTable when col does not already carry a table qualifier.
func qualifyChildColumn(
	alias string,
	childSchema string,
	childTable string,
	col relationCol,
) string {
	colName := col.ColumnName()
	if alias != "" {
		return alias + "." + colName
	}

	qualified := col.QualifiedColumnName()
	if qualified != colName {
		return qualified
	}

	return qualifyTableColumn(childSchema, childTable, colName)
}

// qualifyTableColumn qualifies colName with optional schema and table names.
func qualifyTableColumn(
	schema string, table string, colName string,
) string {
	if table == "" {
		return colName
	}

	if schema == "" {
		return table + "." + colName
	}

	return schema + "." + table + "." + colName
}

// mergeCorrelatedWheres wraps customizer wheres in a NestedWhere when needed
// so OR clauses cannot break correlation AND predicates.
func mergeCorrelatedWheres(
	existing []contract.Where,
	correlations []contract.Where,
) []contract.Where {
	if len(existing) == 0 {
		return correlations
	}

	_, isRaw := existing[0].(contract.RawWhere)
	if len(existing) == 1 && !isRaw {
		first := existing[0].WithBoolean(contract.BoolAnd)
		return append([]contract.Where{first}, correlations...)
	}

	nested := where.NestedWhere{
		Query:   nestedQueryState{wheres: slices.Clone(existing)},
		Boolean: contract.BoolAnd,
	}

	return append([]contract.Where{nested}, correlations...)
}

// resolvePivotSchemaAndTable splits a dot-qualified pivot table when
// pivotSchema is empty.
func resolvePivotSchemaAndTable(
	pivotSchema string, pivotTable string,
) (schema string, table string) {
	if pivotSchema == "" {
		s, t, hasDot := strings.Cut(pivotTable, ".")
		if hasDot {
			return s, t
		}
	}

	return pivotSchema, pivotTable
}

// sanitizePivotTable quotes a pivot table identifier with optional schema.
func sanitizePivotTable(schema string, table string) string {
	if strings.Contains(table, ".") {
		return pgx.Identifier(strings.Split(table, ".")).Sanitize()
	}

	if schema != "" {
		return pgx.Identifier{schema, table}.Sanitize()
	}

	return pgx.Identifier{table}.Sanitize()
}

// toComparableKey converts a scalar or composite key into a comparable map
// key, returning nil for nil or typed-nil values.
func toComparableKey(val any) any {
	slice, ok := val.([]any)
	if ok {
		derefed := make([]any, len(slice))
		for i, item := range slice {
			d := derefValue(item)
			if d == nil {
				return nil
			}

			derefed[i] = d
		}

		return fmt.Sprintf("%#v", derefed)
	}

	return derefValue(val)
}

// derefValue unwraps pointer values to their underlying comparable value,
// returning nil for nil or typed-nil pointers.
func derefValue(val any) any {
	if val == nil {
		return nil
	}

	switch p := val.(type) {
	case *int:
		if p == nil {
			return nil
		}
		return *p
	case *int64:
		if p == nil {
			return nil
		}
		return *p
	case *int32:
		if p == nil {
			return nil
		}
		return *p
	case *int16:
		if p == nil {
			return nil
		}
		return *p
	case *int8:
		if p == nil {
			return nil
		}
		return *p
	case *uint:
		if p == nil {
			return nil
		}
		return *p
	case *uint64:
		if p == nil {
			return nil
		}
		return *p
	case *uint32:
		if p == nil {
			return nil
		}
		return *p
	case *uint16:
		if p == nil {
			return nil
		}
		return *p
	case *uint8:
		if p == nil {
			return nil
		}
		return *p
	case *string:
		if p == nil {
			return nil
		}
		return *p
	case *bool:
		if p == nil {
			return nil
		}
		return *p
	case *float64:
		if p == nil {
			return nil
		}
		return *p
	case *float32:
		if p == nil {
			return nil
		}
		return *p
	case *netip.Addr:
		if p == nil {
			return nil
		}
		return *p
	case *netip.Prefix:
		if p == nil {
			return nil
		}
		return *p
	case *uuid.UUID:
		if p == nil {
			return nil
		}
		return *p
	case pgtype.UUID:
		if !p.Valid {
			return nil
		}
		return p
	case *pgtype.UUID:
		if p == nil || !p.Valid {
			return nil
		}
		return *p
	case *time.Time:
		if p == nil {
			return nil
		}
		return *p
	}

	return val
}

// normalizeKey converts database/Go key representations into a canonical
// comparable map key without altering case-sensitive strings.
func normalizeKey(val any) any {
	val = derefValue(val)
	if val == nil {
		return nil
	}

	switch v := val.(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int16:
		return int64(v)
	case int8:
		return int64(v)
	case uint:
		if uint64(v) <= math.MaxInt64 {
			return int64(v)
		}
		return uint64(v)
	case uint64:
		if v <= math.MaxInt64 {
			return int64(v)
		}
		return v
	case uint32:
		return int64(v)
	case uint16:
		return int64(v)
	case uint8:
		return int64(v)
	case [16]byte:
		return uuid.UUID(v).String()
	case uuid.UUID:
		return v.String()
	case pgtype.UUID:
		if !v.Valid {
			return nil
		}
		return uuid.UUID(v.Bytes).String()
	case fmt.Stringer:
		return v.String()
	case string:
		return v
	}

	return val
}
