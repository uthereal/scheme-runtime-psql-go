package aip160

import (
	"errors"
	"fmt"
	"slices"
)

// Pop removes and returns the top-most item from the stack.
func Pop[R any](stack []R) (item R, updated []R, err error) {
	var zero R
	n := len(stack)
	if n == 0 {
		return zero, stack, errors.New("attempted to pop from an empty stack")
	}

	last := stack[n-1]
	stack[n-1] = zero
	return last, stack[:n-1], nil
}

// Combine merges count items from the top of the stack using merge.
func Combine[R any](
	stack []R,
	count int,
	merge func(args ...R) (R, error),
) ([]R, error) {
	if count <= 1 {
		return stack, nil
	}
	if merge == nil {
		return nil, errors.New("merge function is nil")
	}
	if len(stack) < count {
		return nil, errors.New("attempted to pop from an empty stack")
	}

	split := len(stack) - count
	parts := slices.Clone(stack[split:])
	clear(stack[split:])
	remaining := stack[:split]

	combined, err := merge(parts...)
	if err != nil {
		return nil, fmt.Errorf("failed to merge conditions -> %w", err)
	}

	return append(remaining, combined), nil
}
