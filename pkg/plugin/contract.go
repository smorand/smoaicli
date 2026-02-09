// Package plugin provides the plugin SDK for creating smoaicli tool plugins.
package plugin

import (
	"context"
)

// ToolDefinition represents a tool that can be called by the AI model.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolResult represents the result of a tool execution.
type ToolResult struct {
	Content  string
	IsError  bool
	Metadata map[string]any
}

// NewToolResult creates a successful tool result.
func NewToolResult(content string) *ToolResult {
	return &ToolResult{
		Content: content,
		IsError: false,
	}
}

// NewErrorResult creates an error tool result.
func NewErrorResult(err error) *ToolResult {
	return &ToolResult{
		Content: err.Error(),
		IsError: true,
	}
}

// Provider is the interface that plugins must implement.
// Plugins should export a NewProvider function with the signature:
//
//	func NewProvider(logger Logger) Provider
type Provider interface {
	// Name returns the provider name.
	Name() string

	// Initialize initializes the provider.
	Initialize(ctx context.Context) error

	// Close closes the provider and releases resources.
	Close(ctx context.Context) error

	// Tools returns the list of available tools.
	Tools(ctx context.Context) ([]ToolDefinition, error)

	// Execute executes a tool and returns the result.
	Execute(ctx context.Context, toolName string, arguments string) (*ToolResult, error)

	// RequiresApproval returns true if this provider requires approval for tool execution.
	RequiresApproval() bool
}

// Logger is a minimal logging interface for plugins.
type Logger interface {
	Debug() LogEvent
	Info() LogEvent
	Warn() LogEvent
	Error() LogEvent
}

// LogEvent represents a logging event.
type LogEvent interface {
	Str(key, val string) LogEvent
	Int(key string, val int) LogEvent
	Err(err error) LogEvent
	Msg(msg string)
}
