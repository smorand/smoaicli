// Package tools provides tool management and execution.
package tools

import (
	"context"
)

// ToolDefinition represents a tool available to the model.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolProvider defines the interface for tool providers (MCP, plugins, etc.).
type ToolProvider interface {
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
