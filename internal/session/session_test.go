package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/smorand/smoaicli/internal/inference"
	"github.com/smorand/smoaicli/internal/logging"
)

func TestNewSession(t *testing.T) {
	s := NewSession("test-id", "test-name")

	assert.Equal(t, "test-id", s.ID)
	assert.Equal(t, "test-name", s.Name)
	assert.NotZero(t, s.CreatedAt)
	assert.NotZero(t, s.UpdatedAt)
	assert.Empty(t, s.Messages)
}

func TestSessionAddMessage(t *testing.T) {
	s := NewSession("test-id", "test-name")

	msg := inference.NewUserMessage("Hello")
	s.AddMessage(msg)

	assert.Len(t, s.Messages, 1)
	assert.Equal(t, "Hello", s.Messages[0].Content)
}

func TestSessionMetadata(t *testing.T) {
	s := NewSession("test-id", "test-name")

	s.SetMetadata("key1", "value1")
	s.SetMetadata("key2", "value2")

	val, ok := s.GetMetadata("key1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)

	val, ok = s.GetMetadata("nonexistent")
	assert.False(t, ok)
	assert.Empty(t, val)
}

func TestManagerCreateAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	logger := logging.Nop()
	mgr := NewManager(tmpDir, logger)

	ctx := context.Background()

	// Create a session
	s, err := mgr.Create(ctx, "test-session")
	require.NoError(t, err)
	assert.NotEmpty(t, s.ID)
	assert.Equal(t, "test-session", s.Name)

	// Add a message
	s.AddMessage(inference.NewUserMessage("Hello"))

	// Save it
	err = mgr.Save(ctx, s)
	require.NoError(t, err)

	// Verify file exists
	files, _ := os.ReadDir(tmpDir)
	assert.Len(t, files, 1)

	// Load it back
	loaded, err := mgr.Load(ctx, "test-session")
	require.NoError(t, err)
	assert.Equal(t, s.ID, loaded.ID)
	assert.Equal(t, s.Name, loaded.Name)
	assert.Len(t, loaded.Messages, 1)
}

func TestManagerList(t *testing.T) {
	tmpDir := t.TempDir()
	logger := logging.Nop()
	mgr := NewManager(tmpDir, logger)

	ctx := context.Background()

	// Create multiple sessions
	s1, _ := mgr.Create(ctx, "session-1")
	_ = mgr.Save(ctx, s1)

	s2, _ := mgr.Create(ctx, "session-2")
	_ = mgr.Save(ctx, s2)

	// List them
	sessions, err := mgr.List(ctx)
	require.NoError(t, err)
	assert.Len(t, sessions, 2)
}

func TestManagerDelete(t *testing.T) {
	tmpDir := t.TempDir()
	logger := logging.Nop()
	mgr := NewManager(tmpDir, logger)

	ctx := context.Background()

	// Create and save a session
	s, _ := mgr.Create(ctx, "to-delete")
	_ = mgr.Save(ctx, s)

	// Verify it exists
	_, err := mgr.Load(ctx, "to-delete")
	require.NoError(t, err)

	// Delete it
	err = mgr.Delete(ctx, "to-delete")
	require.NoError(t, err)

	// Verify it's gone
	_, err = mgr.Load(ctx, "to-delete")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestManagerAnonymousSession(t *testing.T) {
	tmpDir := t.TempDir()
	logger := logging.Nop()
	mgr := NewManager(tmpDir, logger)

	ctx := context.Background()

	// Create anonymous session
	s, err := mgr.CreateAnonymous(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, s.ID)
	assert.Empty(t, s.Name)

	// Save should not persist (anonymous)
	err = mgr.Save(ctx, s)
	require.NoError(t, err)

	// Verify no file was created
	files, _ := filepath.Glob(filepath.Join(tmpDir, "*.json"))
	assert.Len(t, files, 0)
}
