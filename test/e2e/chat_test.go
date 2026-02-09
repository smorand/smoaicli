//go:build e2e

// Package e2e provides end-to-end tests for smoaicli.
package e2e

import (
	"testing"
)

// TestStartup verifies the application starts correctly (TS-001).
func TestStartup(t *testing.T) {
	t.Skip("E2E tests require a running model")
}

// TestModelLoading verifies model loading (TS-034).
func TestModelLoading(t *testing.T) {
	t.Skip("E2E tests require a GGUF model file")
}

// TestBasicChat verifies basic chat functionality (TS-006).
func TestBasicChat(t *testing.T) {
	t.Skip("E2E tests require a running model")
}

// TestSessionPersistence verifies session save/load (TS-010).
func TestSessionPersistence(t *testing.T) {
	t.Skip("E2E tests require a running model")
}

// TestToolExecution verifies tool execution (TS-017).
func TestToolExecution(t *testing.T) {
	t.Skip("E2E tests require tool providers")
}
