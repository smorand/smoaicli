// Package ui provides user interface abstractions.
package ui

import (
	"context"
	"errors"
	"time"

	"github.com/smorand/smoaicli/internal/tools"
)

// ErrExit signals that the user wants to exit the application.
var ErrExit = errors.New("user requested exit")

// Status represents the current UI status.
type Status string

const (
	StatusLoading    Status = "loading"
	StatusIdle       Status = "idle"
	StatusThinking   Status = "thinking"
	StatusGenerating Status = "generating"
	StatusToolCall   Status = "tool_call"
	StatusError      Status = "error"
)

// Message represents a displayable message.
type Message struct {
	Role          string
	Content       string
	Timestamp     string
	ResponseTime  time.Duration // Time taken to generate response (assistant only)
	TokenCount    int           // Number of tokens in the response (assistant only)
	ContextTokens int           // Number of prompt tokens used (context window usage)
}

// Renderer defines methods for rendering content.
type Renderer interface {
	// RenderMessage renders a message to the UI.
	RenderMessage(msg Message) error

	// RenderStreaming renders streaming tokens.
	RenderStreaming(ctx context.Context, tokens <-chan string) error

	// RenderStatus renders the current status.
	RenderStatus(status Status) error

	// RenderToolApproval prompts for tool execution approval.
	RenderToolApproval(req tools.ApprovalRequest) (approved bool, always bool, err error)

	// RenderSystemMessage renders a system message (command output, errors, etc).
	RenderSystemMessage(msg string)

	// ClearScreen clears the screen.
	ClearScreen()

	// CopyToClipboard copies conversation to clipboard.
	// If copyLast is true, copies only the last assistant response.
	// If copyAll is true, copies the entire conversation.
	CopyToClipboard(copyLast, copyAll bool)

	// UpdateContextUsage updates the last assistant message with context token usage.
	UpdateContextUsage(promptTokens int)
}

// InputHandler defines methods for handling user input.
type InputHandler interface {
	// ReadMessage reads a message from the user.
	ReadMessage(ctx context.Context) (string, error)

	// OnInterrupt registers an interrupt handler.
	OnInterrupt(handler func())
}

// EventHandler defines methods for handling UI events.
type EventHandler interface {
	// HandleMessage processes a user message and returns.
	HandleMessage(ctx context.Context, userMsg string) error
}

// UI combines all UI interfaces.
type UI interface {
	Renderer
	InputHandler

	// Run starts the UI main loop with the given event handler.
	Run(ctx context.Context, handler EventHandler) error

	// NotifyReady notifies the UI that the backend is ready to accept requests.
	// loadDuration is the time it took to load the model.
	NotifyReady(loadDuration time.Duration)

	// NotifyLoadError notifies the UI that the backend failed to load.
	NotifyLoadError(err error)
}
