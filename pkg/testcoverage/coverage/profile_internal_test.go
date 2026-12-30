package coverage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/cover"
)

func TestMergeSameFileProfileFailureDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	a := &cover.Profile{FileName: "file.go", Blocks: []cover.ProfileBlock{
		{StartLine: 1, Count: 1},
		{StartLine: 2, Count: 2},
	}}
	b := &cover.Profile{FileName: "file.go", Blocks: []cover.ProfileBlock{
		{StartLine: 1, Count: 10},
		{StartLine: 3, Count: 20},
	}}

	_, err := mergeSameFileProfile(a, b)
	require.Error(t, err)
	assert.Equal(t, 1, a.Blocks[0].Count)
	assert.Equal(t, 2, a.Blocks[1].Count)
}
