package compression

import (
	"context"
	"fmt"
	"strings"

	"github.com/smorand/smoaicli/internal/inference"
	"github.com/smorand/smoaicli/internal/logging"
)

// SummaryCompressor implements compression by summarizing older messages.
type SummaryCompressor struct {
	counter TokenCounter
	backend inference.Backend
	logger  *logging.Logger
}

// NewSummaryCompressor creates a new summary-based compressor.
func NewSummaryCompressor(counter TokenCounter, backend inference.Backend, logger *logging.Logger) *SummaryCompressor {
	return &SummaryCompressor{
		counter: counter,
		backend: backend,
		logger:  logger.WithComponent("compressor"),
	}
}

// Compress compresses the conversation by summarizing older messages.
func (c *SummaryCompressor) Compress(ctx context.Context, messages []inference.Message, maxTokens int) ([]inference.Message, error) {
	// Count current tokens
	currentTokens, err := c.countMessages(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to count tokens: %w", err)
	}

	if currentTokens <= maxTokens {
		return messages, nil
	}

	c.logger.Debug().
		Int("current", currentTokens).
		Int("max", maxTokens).
		Msg("Starting compression")

	// Find system message (if any)
	var systemMsg *inference.Message
	startIdx := 0
	if len(messages) > 0 && messages[0].Role == inference.RoleSystem {
		systemMsg = &messages[0]
		startIdx = 1
	}

	// Keep recent messages, summarize older ones
	// We'll keep the last 25% of messages or at least 4 messages
	keepCount := len(messages) / 4
	if keepCount < 4 {
		keepCount = 4
	}
	if keepCount > len(messages)-startIdx {
		keepCount = len(messages) - startIdx
	}

	splitIdx := len(messages) - keepCount
	if splitIdx <= startIdx {
		// Not enough messages to compress
		return messages, nil
	}

	oldMessages := messages[startIdx:splitIdx]
	recentMessages := messages[splitIdx:]

	// Generate summary of old messages
	summary, err := c.generateSummary(ctx, oldMessages)
	if err != nil {
		c.logger.Warn().Err(err).Msg("Failed to generate summary, using truncation")
		// Fallback to simple truncation
		return c.truncate(ctx, messages, maxTokens)
	}

	// Build compressed message list
	compressed := make([]inference.Message, 0, len(recentMessages)+2)

	// Add system message if present
	if systemMsg != nil {
		compressed = append(compressed, *systemMsg)
	}

	// Add summary as a system message
	compressed = append(compressed, inference.Message{
		Role:    inference.RoleSystem,
		Content: fmt.Sprintf("[Previous conversation summary]\n%s", summary),
	})

	// Add recent messages
	compressed = append(compressed, recentMessages...)

	// Verify we're under the limit
	compressedTokens, _ := c.countMessages(ctx, compressed)
	c.logger.Debug().
		Int("original", currentTokens).
		Int("compressed", compressedTokens).
		Int("removed", len(oldMessages)).
		Msg("Compression complete")

	return compressed, nil
}

// ShouldCompress returns true if compression is needed.
func (c *SummaryCompressor) ShouldCompress(ctx context.Context, messages []inference.Message, maxTokens int, threshold float64) (bool, error) {
	currentTokens, err := c.countMessages(ctx, messages)
	if err != nil {
		return false, err
	}

	ratio := float64(currentTokens) / float64(maxTokens)
	return ratio >= threshold, nil
}

// countMessages counts the total tokens in messages.
func (c *SummaryCompressor) countMessages(ctx context.Context, messages []inference.Message) (int, error) {
	total := 0
	for _, msg := range messages {
		count, err := c.counter.CountTokens(ctx, msg.Content)
		if err != nil {
			return 0, err
		}
		total += count
	}
	return total, nil
}

// generateSummary generates a summary of the given messages.
func (c *SummaryCompressor) generateSummary(ctx context.Context, messages []inference.Message) (string, error) {
	// Build the conversation text
	var conv strings.Builder
	for _, msg := range messages {
		conv.WriteString(fmt.Sprintf("%s: %s\n\n", msg.Role, msg.Content))
	}

	// Generate summary using the model
	summaryReq := inference.GenerateRequest{
		Messages: []inference.Message{
			{
				Role: inference.RoleSystem,
				Content: `You are a conversation summarizer. Summarize the following conversation concisely,
preserving key information, decisions made, and any important context. Keep the summary under 200 words.`,
			},
			{
				Role:    inference.RoleUser,
				Content: conv.String(),
			},
		},
		Temperature: 0.3,
		MaxTokens:   300,
	}

	var summary strings.Builder
	tokenChan := make(chan string, 100)

	go func() {
		_, _ = c.backend.GenerateStream(ctx, summaryReq, tokenChan)
	}()

	for token := range tokenChan {
		summary.WriteString(token)
	}

	return strings.TrimSpace(summary.String()), nil
}

// truncate performs simple truncation of older messages.
func (c *SummaryCompressor) truncate(ctx context.Context, messages []inference.Message, maxTokens int) ([]inference.Message, error) {
	// Start from the end and work backwards
	result := make([]inference.Message, 0)
	currentTokens := 0

	// Always keep system message if present
	startIdx := 0
	if len(messages) > 0 && messages[0].Role == inference.RoleSystem {
		result = append(result, messages[0])
		tokens, _ := c.counter.CountTokens(ctx, messages[0].Content)
		currentTokens += tokens
		startIdx = 1
	}

	// Add messages from the end
	for i := len(messages) - 1; i >= startIdx; i-- {
		msg := messages[i]
		tokens, _ := c.counter.CountTokens(ctx, msg.Content)

		if currentTokens+tokens > maxTokens {
			break
		}

		// Insert at the beginning (after system message)
		if startIdx > 0 {
			result = append([]inference.Message{result[0], msg}, result[1:]...)
		} else {
			result = append([]inference.Message{msg}, result...)
		}
		currentTokens += tokens
	}

	return result, nil
}

// Ensure SummaryCompressor implements Compressor.
var _ Compressor = (*SummaryCompressor)(nil)
