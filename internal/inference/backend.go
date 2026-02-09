// Package inference provides the AI model inference backend interface.
package inference

import (
	"context"
	"io"
)

// Backend defines the interface for AI model inference backends.
type Backend interface {
	// Start initializes and starts the backend.
	Start(ctx context.Context) error

	// Stop gracefully stops the backend.
	Stop(ctx context.Context) error

	// IsReady returns true if the backend is ready to accept requests.
	IsReady(ctx context.Context) bool

	// Generate performs non-streaming generation.
	Generate(ctx context.Context, req GenerateRequest, w io.Writer) (*GenerateResponse, error)

	// GenerateStream performs streaming generation, writing tokens to the channel.
	GenerateStream(ctx context.Context, req GenerateRequest, tokens chan<- string) (*GenerateResponse, error)

	// CountTokens returns the token count for the given text.
	CountTokens(ctx context.Context, text string) (int, error)
}

// GenerateRequest represents a generation request.
type GenerateRequest struct {
	Messages      []Message
	Temperature   float64
	TopP          float64
	TopK          int
	RepeatPenalty float64
	MaxTokens     int
	StopSequences []string
	Tools         []ToolDefinition
}

// GenerateResponse represents a generation response.
type GenerateResponse struct {
	Content      string
	ToolCalls    []ToolCall
	FinishReason string
	TokensUsed   TokenUsage
}

// TokenUsage represents token usage statistics.
type TokenUsage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// ToolDefinition represents a tool available to the model.
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToolCall represents a tool call from the model.
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
