package kvstore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	s1, err := New(Options{Name: "name"})
	require.NoError(t, err)
	s2, err := New(Options{Name: "name"})
	require.NoError(t, err)
	require.EqualValues(t, s1, s2)
	s3, err := New(Options{Name: "other-name"})
	require.NoError(t, err)
	require.NotEqualValues(t, s1, s3)
}
