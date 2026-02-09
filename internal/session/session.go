// Package session provides conversation session management.
package session

import (
	"time"

	"github.com/smorand/smoaicli/internal/inference"
)

// Session represents a conversation session.
type Session struct {
	ID           string              `json:"id"`
	Name         string              `json:"name,omitempty"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
	Messages     []inference.Message `json:"messages"`
	Metadata     map[string]string   `json:"metadata,omitempty"`
	ModelPath    string              `json:"model_path,omitempty"`
	SystemPrompt string              `json:"system_prompt,omitempty"`
}

// NewSession creates a new session with the given ID and name.
func NewSession(id, name string) *Session {
	now := time.Now()
	return &Session{
		ID:        id,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
		Messages:  make([]inference.Message, 0),
		Metadata:  make(map[string]string),
	}
}

// AddMessage adds a message to the session.
func (s *Session) AddMessage(msg inference.Message) {
	s.Messages = append(s.Messages, msg)
	s.UpdatedAt = time.Now()
}

// ClearMessages clears all messages from the session.
func (s *Session) ClearMessages() {
	s.Messages = make([]inference.Message, 0)
	s.UpdatedAt = time.Now()
}

// MessageCount returns the number of messages in the session.
func (s *Session) MessageCount() int {
	return len(s.Messages)
}

// SetMetadata sets a metadata value.
func (s *Session) SetMetadata(key, value string) {
	if s.Metadata == nil {
		s.Metadata = make(map[string]string)
	}
	s.Metadata[key] = value
	s.UpdatedAt = time.Now()
}

// GetMetadata returns a metadata value.
func (s *Session) GetMetadata(key string) (string, bool) {
	if s.Metadata == nil {
		return "", false
	}
	val, ok := s.Metadata[key]
	return val, ok
}
