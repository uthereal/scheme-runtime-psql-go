package aip160

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.chromium.org/luci/common/data/aip160"
)

func Test_IterativeWalk_EmptyExpression(t *testing.T) {
	t.Parallel()

	assert.NoError(t, IterativeWalk(nil, func(_ any) error { return nil }))
	assert.NoError(
		t,
		IterativeWalk(&aip160.Filter{}, func(_ any) error { return nil }),
	)
}

func Test_IterativeWalk_Success(t *testing.T) {
	t.Parallel()

	f, err := aip160.ParseFilter(
		`id = 10 OR (name = "foo" AND -is_active = true)`,
	)
	require.NoError(t, err)

	var restrictionFields []string
	err = IterativeWalk(f, func(node any) error {
		r, ok := node.(*aip160.Restriction)
		if ok && r.Comparable != nil && r.Comparable.Member != nil {
			restrictionFields = append(
				restrictionFields,
				r.Comparable.Member.Input(),
			)
		}
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"id", "name", "is_active"}, restrictionFields)
}

func Test_IterativeWalk_Error(t *testing.T) {
	t.Parallel()

	f, err := aip160.ParseFilter("id = 10")
	require.NoError(t, err)

	errWalk := errors.New("walk error")
	err = IterativeWalk(f, func(_ any) error {
		return errWalk
	})
	assert.ErrorIs(t, err, errWalk)
}
