// Package compression provides context window management and compression.
package compression

import (
	"context"

	"github.com/smorand/smoaicli/internal/inference"
)

// Compressor defines the interface for context compression strategies.
type Compressor interface {
	// Compress compresses the conversation history to fit within the token limit.
	Compress(ctx context.Context, messages []inference.Message, maxTokens int) ([]inference.Message, error)

	// ShouldCompress returns true if compression is needed.
	ShouldCompress(ctx context.Context, messages []inference.Message, maxTokens int, threshold float64) (bool, error)
}

// TokenCounter provides token counting functionality.
type TokenCounter interface {
	CountTokens(ctx context.Context, text string) (int, error)
}

// CompressionStats holds statistics about a compression operation.
type CompressionStats struct {
	OriginalTokens   int
	CompressedTokens int
	MessagesRemoved  int
	SummaryAdded     bool
}
