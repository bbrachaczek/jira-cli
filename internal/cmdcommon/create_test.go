package cmdcommon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsUnassigned(t *testing.T) {
	t.Parallel()

	assert.True(t, IsUnassigned("x"))
	assert.True(t, IsUnassigned("X"))
	assert.False(t, IsUnassigned(""))
	assert.False(t, IsUnassigned("none"))
	assert.False(t, IsUnassigned("unassigned"))
}
