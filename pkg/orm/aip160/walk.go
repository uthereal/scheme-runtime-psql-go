// Package aip160 provides iterative post-order AST traversal, typed literal
// coercion, evaluation stack helpers, and operator validation for Google
// AIP-160 filter expressions.
package aip160

import (
	"slices"

	"go.chromium.org/luci/common/data/aip160"
)

// WalkFunc is a callback function applied to each node during tree traversal.
type WalkFunc func(node any) error

// IterativeWalk traverses a parsed AIP-160 filter AST in left-to-right
// post-order and applies fn to each node.
func IterativeWalk(root *aip160.Filter, fn WalkFunc) error {
	if root == nil || root.Expression == nil || fn == nil {
		return nil
	}

	workStack := []any{root.Expression}
	postOrderStack := make([]any, 0, 32)

	for len(workStack) > 0 {
		curr := workStack[len(workStack)-1]
		workStack = workStack[:len(workStack)-1]

		postOrderStack = append(postOrderStack, curr)

		switch n := curr.(type) {
		case *aip160.Expression:
			for _, v := range n.Sequences {
				workStack = append(workStack, v)
			}
		case *aip160.Sequence:
			for _, v := range n.Factors {
				workStack = append(workStack, v)
			}
		case *aip160.Factor:
			for _, v := range n.Terms {
				workStack = append(workStack, v)
			}
		case *aip160.Term:
			if n.Simple != nil {
				workStack = append(workStack, n.Simple)
			}
		case *aip160.Simple:
			switch {
			case n.Restriction != nil:
				workStack = append(workStack, n.Restriction)
			case n.Composite != nil:
				workStack = append(workStack, n.Composite)
			}
		}
	}

	for _, p := range slices.Backward(postOrderStack) {
		err := fn(p)
		if err != nil {
			return err
		}
	}

	return nil
}
