// Package conversation manages the chat conversation history.
package conversation

import (
	"github.com/smorand/smoaicli/internal/inference"
	"github.com/smorand/smoaicli/internal/logging"
)

// Config holds conversation configuration.
type Config struct {
	SystemPrompt     string
	MaxContextTokens int
}

// Conversation manages the message history for a chat session.
type Conversation struct {
	cfg      *Config
	logger   *logging.Logger
	messages []inference.Message
}

// New creates a new conversation.
func New(cfg *Config, logger *logging.Logger) *Conversation {
	conv := &Conversation{
		cfg:      cfg,
		logger:   logger.WithComponent("conversation"),
		messages: make([]inference.Message, 0),
	}

	// Add system prompt if configured
	if cfg.SystemPrompt != "" {
		conv.messages = append(conv.messages, inference.NewSystemMessage(cfg.SystemPrompt))
	}

	return conv
}

// AddUserMessage adds a user message to the conversation.
func (c *Conversation) AddUserMessage(content string) {
	c.messages = append(c.messages, inference.NewUserMessage(content))
	c.logger.Debug().Int("count", len(c.messages)).Msg("Added user message")
}

// AddAssistantMessage adds an assistant message to the conversation.
func (c *Conversation) AddAssistantMessage(content string) {
	c.messages = append(c.messages, inference.NewAssistantMessage(content))
	c.logger.Debug().Int("count", len(c.messages)).Msg("Added assistant message")
}

// AddAssistantMessageWithToolCalls adds an assistant message with tool calls to the conversation.
func (c *Conversation) AddAssistantMessageWithToolCalls(content string, toolCalls []inference.ToolCall) {
	c.messages = append(c.messages, inference.NewAssistantMessageWithToolCalls(content, toolCalls))
	c.logger.Debug().Int("count", len(c.messages)).Int("tool_calls", len(toolCalls)).Msg("Added assistant message with tool calls")
}

// AddToolResult adds a tool result message to the conversation.
func (c *Conversation) AddToolResult(toolCallID, content string) {
	c.messages = append(c.messages, inference.NewToolResultMessage(toolCallID, content))
	c.logger.Debug().Str("tool_call_id", toolCallID).Msg("Added tool result")
}

// Messages returns all messages in the conversation.
func (c *Conversation) Messages() []inference.Message {
	result := make([]inference.Message, len(c.messages))
	copy(result, c.messages)
	return result
}

// LoadMessages loads messages from a saved session.
func (c *Conversation) LoadMessages(messages []inference.Message) {
	c.messages = make([]inference.Message, len(messages))
	copy(c.messages, messages)
	c.logger.Debug().Int("count", len(messages)).Msg("Loaded messages")
}

// Clear removes all messages except the system prompt.
func (c *Conversation) Clear() {
	if c.cfg.SystemPrompt != "" {
		c.messages = []inference.Message{inference.NewSystemMessage(c.cfg.SystemPrompt)}
	} else {
		c.messages = make([]inference.Message, 0)
	}
	c.logger.Debug().Msg("Cleared conversation")
}

// MessageCount returns the number of messages.
func (c *Conversation) MessageCount() int {
	return len(c.messages)
}

// LastMessage returns the last message, if any.
func (c *Conversation) LastMessage() *inference.Message {
	if len(c.messages) == 0 {
		return nil
	}
	msg := c.messages[len(c.messages)-1]
	return &msg
}

// SetSystemPrompt updates the system prompt.
func (c *Conversation) SetSystemPrompt(prompt string) {
	c.cfg.SystemPrompt = prompt

	// Update or add system message at the beginning
	if len(c.messages) > 0 && c.messages[0].Role == inference.RoleSystem {
		c.messages[0].Content = prompt
	} else if prompt != "" {
		c.messages = append([]inference.Message{inference.NewSystemMessage(prompt)}, c.messages...)
	}
}
