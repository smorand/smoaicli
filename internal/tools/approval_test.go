package tools

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApprovalState(t *testing.T) {
	state := NewApprovalState()

	// Initially nothing is approved
	assert.False(t, state.IsApproved("some_tool"))

	// Add a tool
	err := state.AutoApprove("some_tool")
	require.NoError(t, err)
	assert.True(t, state.IsApproved("some_tool"))
	assert.False(t, state.IsApproved("other_tool"))

	// Add a pattern
	err = state.AutoApprove("test_.*")
	require.NoError(t, err)
	assert.True(t, state.IsApproved("test_something"))
	assert.True(t, state.IsApproved("test_another"))
	assert.False(t, state.IsApproved("not_test"))

	// Revoke a specific tool
	state.Revoke("some_tool")
	assert.False(t, state.IsApproved("some_tool"))

	// Pattern still works
	assert.True(t, state.IsApproved("test_something"))

	// Revoke all
	state.RevokeAll()
	assert.False(t, state.IsApproved("test_something"))
}
