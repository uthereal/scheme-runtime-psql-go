// Package where provides concrete AST node implementations for SQL WHERE
// and HAVING clause conditions.
package where

import "github.com/uthereal/scheme-runtime-psql-go/pkg/contract"

var _ contract.BasicWhere = BasicWhere{}
var _ contract.BetweenWhere = BetweenWhere{}
var _ contract.ColumnWhere = ColumnWhere{}
var _ contract.DateWhere = DateWhere{}
var _ contract.ExistsWhere = ExistsWhere{}
var _ contract.InWhere = InWhere{}
var _ contract.JsonWhere = JsonWhere{}
var _ contract.NestedWhere = NestedWhere{}
var _ contract.NullWhere = NullWhere{}
var _ contract.RawWhere = RawWhere{}
var _ contract.SubQueryWhere = SubQueryWhere{}
