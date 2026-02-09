package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/smorand/smoaicli/internal/logging"
)

// ErrNotFound is returned when a session is not found.
var ErrNotFound = errors.New("session not found")

// Manager handles session persistence.
type Manager struct {
	dataDir string
	logger  *logging.Logger
}

// NewManager creates a new session manager.
func NewManager(dataDir string, logger *logging.Logger) *Manager {
	return &Manager{
		dataDir: dataDir,
		logger:  logger.WithComponent("session-manager"),
	}
}

// Create creates a new named session.
func (m *Manager) Create(_ context.Context, name string) (*Session, error) {
	id := generateID()
	session := NewSession(id, name)

	// Ensure data directory exists
	if err := os.MkdirAll(m.dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	m.logger.Debug().Str("id", id).Str("name", name).Msg("Created session")
	return session, nil
}

// CreateAnonymous creates a new anonymous session (not persisted).
func (m *Manager) CreateAnonymous(_ context.Context) (*Session, error) {
	id := generateID()
	session := NewSession(id, "")
	m.logger.Debug().Str("id", id).Msg("Created anonymous session")
	return session, nil
}

// Load loads a session by name or ID.
func (m *Manager) Load(_ context.Context, nameOrID string) (*Session, error) {
	// Try to find by name first
	sessions, err := m.List(context.Background())
	if err != nil {
		return nil, err
	}

	for _, s := range sessions {
		if s.Name == nameOrID || s.ID == nameOrID {
			return m.loadSession(s.ID)
		}
	}

	return nil, ErrNotFound
}

// Save saves a session to disk.
func (m *Manager) Save(_ context.Context, session *Session) error {
	if session.Name == "" {
		// Don't persist anonymous sessions
		return nil
	}

	// Ensure data directory exists
	if err := os.MkdirAll(m.dataDir, 0o700); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	path := m.sessionPath(session.ID)
	session.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("failed to write session: %w", err)
	}

	m.logger.Debug().Str("id", session.ID).Str("path", path).Msg("Saved session")
	return nil
}

// Delete deletes a session.
func (m *Manager) Delete(_ context.Context, nameOrID string) error {
	sessions, err := m.List(context.Background())
	if err != nil {
		return err
	}

	for _, s := range sessions {
		if s.Name == nameOrID || s.ID == nameOrID {
			path := m.sessionPath(s.ID)
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to delete session: %w", err)
			}
			m.logger.Debug().Str("id", s.ID).Msg("Deleted session")
			return nil
		}
	}

	return ErrNotFound
}

// List returns all sessions.
func (m *Manager) List(_ context.Context) ([]*Session, error) {
	if _, err := os.Stat(m.dataDir); os.IsNotExist(err) {
		return []*Session{}, nil
	}

	entries, err := os.ReadDir(m.dataDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read data directory: %w", err)
	}

	sessions := make([]*Session, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		id := strings.TrimSuffix(entry.Name(), ".json")
		session, err := m.loadSession(id)
		if err != nil {
			m.logger.Warn().Err(err).Str("id", id).Msg("Failed to load session")
			continue
		}

		sessions = append(sessions, session)
	}

	// Sort by updated time, most recent first
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})

	return sessions, nil
}

// loadSession loads a session from disk.
func (m *Manager) loadSession(id string) (*Session, error) {
	path := m.sessionPath(id)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to read session: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

// sessionPath returns the file path for a session.
func (m *Manager) sessionPath(id string) string {
	return filepath.Join(m.dataDir, id+".json")
}

// generateID generates a unique session ID in format YYYYMMDD-HHMMSS-<uid>.
func generateID() string {
	now := time.Now()
	return fmt.Sprintf("%s-%04x", now.Format("20060102-150405"), now.UnixNano()&0xFFFF)
}
