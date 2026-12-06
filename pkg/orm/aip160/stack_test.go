package aip160

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Pop(t *testing.T) {
	t.Parallel()

	t.Run("empty stack", func(t *testing.T) {
		t.Parallel()

		var stack []int
		val, updated, err := Pop(stack)
		assert.Zero(t, val)
		assert.Equal(t, stack, updated)
		assert.Error(t, err)
	})

	t.Run("non-empty stack", func(t *testing.T) {
		t.Parallel()

		stack := []int{10, 20}
		val, updated, err := Pop(stack)
		require.NoError(t, err)
		assert.Equal(t, 20, val)
		assert.Equal(t, []int{10}, updated)
	})
}

func Test_Combine(t *testing.T) {
	t.Parallel()

	t.Run("count <= 1", func(t *testing.T) {
		t.Parallel()

		stack := []int{10}
		updated, err := Combine(stack, 1, nil)
		require.NoError(t, err)
		assert.Equal(t, stack, updated)
	})

	t.Run("preserves operand order", func(t *testing.T) {
		t.Parallel()

		stack := []int{10, 3}
		merge := func(args ...int) (int, error) {
			return args[0] - args[1], nil
		}
		updated, err := Combine(stack, 2, merge)
		require.NoError(t, err)
		assert.Equal(t, []int{7}, updated)
	})

	t.Run("nil merge function", func(t *testing.T) {
		t.Parallel()

		updated, err := Combine([]int{10, 20}, 2, nil)
		assert.Error(t, err)
		assert.Nil(t, updated)
	})

	t.Run("insufficient items", func(t *testing.T) {
		t.Parallel()

		merge := func(args ...int) (int, error) { return args[0], nil }
		updated, err := Combine([]int{10}, 2, merge)
		assert.Error(t, err)
		assert.Nil(t, updated)
	})

	t.Run("merge error", func(t *testing.T) {
		t.Parallel()

		errMerge := errors.New("merge error")
		merge := func(_ ...int) (int, error) { return 0, errMerge }
		updated, err := Combine([]int{10, 20}, 2, merge)
		assert.ErrorIs(t, err, errMerge)
		assert.Nil(t, updated)
	})
}
