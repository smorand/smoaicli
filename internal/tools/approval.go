package tools

import (
	"regexp"
	"sync"
)

// ApprovalRequest represents a request for tool execution approval.
type ApprovalRequest struct {
	ToolName  string
	Arguments string
	Provider  string
}

// ApprovalState tracks which tools are approved for automatic execution.
type ApprovalState struct {
	mu           sync.RWMutex
	autoApproved map[string]bool
	patterns     []*regexp.Regexp
}

// NewApprovalState creates a new approval state.
func NewApprovalState() *ApprovalState {
	return &ApprovalState{
		autoApproved: make(map[string]bool),
		patterns:     make([]*regexp.Regexp, 0),
	}
}

// AutoApprove adds a tool or pattern to the auto-approve list.
func (a *ApprovalState) AutoApprove(toolOrPattern string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Try to compile as regex pattern
	if isPattern(toolOrPattern) {
		pattern, err := regexp.Compile(toolOrPattern)
		if err != nil {
			return err
		}
		a.patterns = append(a.patterns, pattern)
	} else {
		a.autoApproved[toolOrPattern] = true
	}

	return nil
}

// IsApproved checks if a tool is auto-approved.
func (a *ApprovalState) IsApproved(toolName string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// Check exact match
	if a.autoApproved[toolName] {
		return true
	}

	// Check patterns
	for _, pattern := range a.patterns {
		if pattern.MatchString(toolName) {
			return true
		}
	}

	return false
}

// Revoke removes a tool from the auto-approve list.
func (a *ApprovalState) Revoke(toolName string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.autoApproved, toolName)
}

// RevokeAll clears all auto-approved tools.
func (a *ApprovalState) RevokeAll() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.autoApproved = make(map[string]bool)
	a.patterns = make([]*regexp.Regexp, 0)
}

// isPattern checks if a string looks like a regex pattern.
func isPattern(s string) bool {
	// Simple heuristic: contains regex metacharacters
	metaChars := []byte{'*', '+', '?', '[', ']', '(', ')', '{', '}', '|', '^', '$', '.'}
	for _, c := range metaChars {
		for i := range s {
			if s[i] == c {
				return true
			}
		}
	}
	return false
}
