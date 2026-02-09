package config

import (
	"errors"
	"fmt"
)

// ValidationError represents a configuration validation error.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("config validation error: %s - %s", e.Field, e.Message)
}

// Validate validates the configuration.
func Validate(cfg *Config) error {
	var errs []error

	// Validate model configuration
	if err := validateModel(&cfg.Model); err != nil {
		errs = append(errs, err)
	}

	// Validate inference configuration
	if err := validateInference(&cfg.Inference); err != nil {
		errs = append(errs, err)
	}

	// Validate session configuration
	if err := validateSession(&cfg.Session); err != nil {
		errs = append(errs, err)
	}

	// Validate conversation configuration
	if err := validateConversation(&cfg.Conversation); err != nil {
		errs = append(errs, err)
	}

	// Validate tools configuration
	if err := validateTools(&cfg.Tools); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func validateModel(cfg *ModelConfig) error {
	// Model path is optional - can be set later or use default.
	// The path may be just a model name to be resolved against models_cache,
	// so we don't validate file existence here. That happens at app startup.

	if cfg.ContextSize < 0 {
		return &ValidationError{
			Field:   "model.context_size",
			Message: "context size must be non-negative",
		}
	}

	return nil
}

func validateInference(cfg *InferenceConfig) error {
	validBackends := map[string]bool{
		"llamacpp": true,
	}

	if cfg.Backend != "" && !validBackends[cfg.Backend] {
		return &ValidationError{
			Field:   "inference.backend",
			Message: fmt.Sprintf("unsupported backend: %s", cfg.Backend),
		}
	}

	if cfg.Port < 0 || cfg.Port > 65535 {
		return &ValidationError{
			Field:   "inference.port",
			Message: "port must be between 0 and 65535",
		}
	}

	if cfg.BatchSize < 0 {
		return &ValidationError{
			Field:   "inference.batch_size",
			Message: "batch size must be non-negative",
		}
	}

	if cfg.Threads < 0 {
		return &ValidationError{
			Field:   "inference.threads",
			Message: "threads must be non-negative",
		}
	}

	return nil
}

func validateSession(cfg *SessionConfig) error {
	if cfg.MaxSessions < 0 {
		return &ValidationError{
			Field:   "session.max_sessions",
			Message: "max sessions must be non-negative",
		}
	}

	return nil
}

func validateConversation(cfg *ConversationConfig) error {
	if cfg.MaxContextTokens < 0 {
		return &ValidationError{
			Field:   "conversation.max_context_tokens",
			Message: "max context tokens must be non-negative",
		}
	}

	if cfg.CompressionThreshold < 0 || cfg.CompressionThreshold > 1 {
		return &ValidationError{
			Field:   "conversation.compression_threshold",
			Message: "compression threshold must be between 0 and 1",
		}
	}

	if cfg.Temperature < 0 || cfg.Temperature > 2 {
		return &ValidationError{
			Field:   "conversation.temperature",
			Message: "temperature must be between 0 and 2",
		}
	}

	if cfg.TopP < 0 || cfg.TopP > 1 {
		return &ValidationError{
			Field:   "conversation.top_p",
			Message: "top_p must be between 0 and 1",
		}
	}

	if cfg.RepeatPenalty < 0 {
		return &ValidationError{
			Field:   "conversation.repeat_penalty",
			Message: "repeat penalty must be non-negative",
		}
	}

	return nil
}

func validateTools(cfg *ToolsConfig) error {
	// Validate MCP local configurations
	for i, mcp := range cfg.MCPLocal {
		if mcp.Name == "" {
			return &ValidationError{
				Field:   fmt.Sprintf("tools.mcp_local[%d].name", i),
				Message: "MCP server name is required",
			}
		}
		if mcp.Command == "" {
			return &ValidationError{
				Field:   fmt.Sprintf("tools.mcp_local[%d].command", i),
				Message: "MCP server command is required",
			}
		}
	}

	// Validate MCP HTTP configurations
	for i, mcp := range cfg.MCPHTTP {
		if mcp.Name == "" {
			return &ValidationError{
				Field:   fmt.Sprintf("tools.mcp_http[%d].name", i),
				Message: "MCP server name is required",
			}
		}
		if mcp.URL == "" {
			return &ValidationError{
				Field:   fmt.Sprintf("tools.mcp_http[%d].url", i),
				Message: "MCP server URL is required",
			}
		}
	}

	// Validate plugin configurations
	for i, plugin := range cfg.Plugins {
		if plugin.Name == "" {
			return &ValidationError{
				Field:   fmt.Sprintf("tools.plugins[%d].name", i),
				Message: "plugin name is required",
			}
		}
		if plugin.Path == "" {
			return &ValidationError{
				Field:   fmt.Sprintf("tools.plugins[%d].path", i),
				Message: "plugin path is required",
			}
		}
	}

	return nil
}
