// Package config provides configuration management using Viper.
package config

import (
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
)

// Config represents the application configuration.
type Config struct {
	// ModelsCache is the directory containing GGUF model files
	ModelsCache string `mapstructure:"models_cache"`

	// Model configuration
	Model ModelConfig `mapstructure:"model"`

	// Context window size
	Context int `mapstructure:"context"`

	// System prompt file path
	SystemPrompt string `mapstructure:"system_prompt"`

	// Resume session by datetime
	Resume string `mapstructure:"resume"`

	// Continue most recent session
	Continue bool `mapstructure:"continue"`

	// Tools enabled
	ToolsEnabled bool `mapstructure:"tools_enabled"`

	// Verbose logging
	Verbose bool `mapstructure:"verbose"`

	// Inference backend settings
	Inference InferenceConfig `mapstructure:"inference"`

	// Session settings
	Session SessionConfig `mapstructure:"session"`

	// Conversation settings
	Conversation ConversationConfig `mapstructure:"conversation"`

	// Tools configuration
	Tools ToolsConfig `mapstructure:"tools"`

	// Compression settings
	Compression CompressionConfig `mapstructure:"compression"`

	// UI settings
	UI UIConfig `mapstructure:"ui"`

	// Logging settings
	Logging LoggingConfig `mapstructure:"logging"`
}

// ModelConfig holds model-related settings.
type ModelConfig struct {
	Path        string `mapstructure:"path"`
	ContextSize int    `mapstructure:"context_size"`
	GPULayers   int    `mapstructure:"gpu_layers"`
}

// InferenceConfig holds inference backend settings.
type InferenceConfig struct {
	Backend        string        `mapstructure:"backend"`
	ServerPath     string        `mapstructure:"server_path"`
	Host           string        `mapstructure:"host"`
	Port           int           `mapstructure:"port"`
	StartTimeout   time.Duration `mapstructure:"start_timeout"`
	RequestTimeout time.Duration `mapstructure:"request_timeout"`
	BatchSize      int           `mapstructure:"batch_size"`
	Threads        int           `mapstructure:"threads"`
}

// SessionConfig holds session management settings.
type SessionConfig struct {
	Name        string `mapstructure:"name"`
	NoHistory   bool   `mapstructure:"no_history"`
	DataDir     string `mapstructure:"data_dir"`
	AutoSave    bool   `mapstructure:"auto_save"`
	MaxSessions int    `mapstructure:"max_sessions"`
}

// ConversationConfig holds conversation settings.
type ConversationConfig struct {
	SystemPrompt         string  `mapstructure:"system_prompt"`
	MaxContextTokens     int     `mapstructure:"max_context_tokens"`
	CompressionThreshold float64 `mapstructure:"compression_threshold"`
	Temperature          float64 `mapstructure:"temperature"`
	TopP                 float64 `mapstructure:"top_p"`
	RepeatPenalty        float64 `mapstructure:"repeat_penalty"`
}

// ToolsConfig holds tool system settings.
type ToolsConfig struct {
	Enabled     bool             `mapstructure:"enabled"`
	PluginPath  string           `mapstructure:"plugin_path"` // Directory for plugins (default: ~/.local/smoaicli/plugins/)
	AutoApprove []string         `mapstructure:"auto_approve"`
	MCPLocal    []MCPLocalConfig `mapstructure:"mcp_local"`
	MCPHTTP     []MCPHTTPConfig  `mapstructure:"mcp_http"`
	Plugins     []PluginConfig   `mapstructure:"plugins"`
}

// MCPLocalConfig holds local MCP server settings.
type MCPLocalConfig struct {
	Name            string        `mapstructure:"name"`
	Command         string        `mapstructure:"command"`
	Args            []string      `mapstructure:"args"`
	Env             []string      `mapstructure:"env"`
	RequireApproval bool          `mapstructure:"require_approval"`
	Timeout         time.Duration `mapstructure:"timeout"`
}

// MCPHTTPConfig holds HTTP MCP server settings.
type MCPHTTPConfig struct {
	Name            string            `mapstructure:"name"`
	URL             string            `mapstructure:"url"`
	Auth            *AuthConfig       `mapstructure:"auth"`
	OAuth2          *OAuth2Config     `mapstructure:"oauth2"`
	Headers         map[string]string `mapstructure:"headers"`
	RequireApproval bool              `mapstructure:"require_approval"`
	Timeout         time.Duration     `mapstructure:"timeout"`
	Retry           *RetryConfig      `mapstructure:"retry"`
}

// OAuth2Config holds OAuth2 authentication settings.
type OAuth2Config struct {
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	TokenURL     string   `mapstructure:"token_url"`
	Scopes       []string `mapstructure:"scopes"`
}

// RetryConfig holds retry settings.
type RetryConfig struct {
	MaxAttempts  int           `mapstructure:"max_attempts"`
	Backoff      string        `mapstructure:"backoff"`
	InitialDelay time.Duration `mapstructure:"initial_delay"`
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	Type         string   `mapstructure:"type"` // "oauth2", "api_key", "bearer"
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	TokenURL     string   `mapstructure:"token_url"`
	Scopes       []string `mapstructure:"scopes"`
	APIKey       string   `mapstructure:"api_key"`
	BearerToken  string   `mapstructure:"bearer_token"`
}

// PluginConfig holds Go plugin settings.
type PluginConfig struct {
	Name            string `mapstructure:"name"`
	Path            string `mapstructure:"path"`
	RequireApproval bool   `mapstructure:"require_approval"`
}

// CompressionConfig holds context compression settings.
type CompressionConfig struct {
	Enabled    bool    `mapstructure:"enabled"`
	Threshold  float64 `mapstructure:"threshold"`
	KeepRecent int     `mapstructure:"keep_recent"`
}

// UIConfig holds UI settings.
type UIConfig struct {
	Theme           string `mapstructure:"theme"`
	MarkdownEnabled bool   `mapstructure:"markdown_enabled"`
	ShowTimestamps  bool   `mapstructure:"show_timestamps"`
	ShowTokens      bool   `mapstructure:"show_tokens"`
	MaxWidth        int    `mapstructure:"max_width"`
}

// LoggingConfig holds logging settings.
type LoggingConfig struct {
	Level string `mapstructure:"level"`
	Dir   string `mapstructure:"dir"`
}

// stringToModelConfigHookFunc returns a decode hook that converts
// a string model value to a ModelConfig struct.
func stringToModelConfigHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data any) (any, error) {
		// Only apply when decoding into ModelConfig
		if t != reflect.TypeOf(ModelConfig{}) {
			return data, nil
		}

		// If the source is a string, convert it to a ModelConfig with Path set
		if f.Kind() == reflect.String {
			return ModelConfig{Path: data.(string)}, nil
		}

		return data, nil
	}
}

// Load loads the configuration from viper.
func Load() (*Config, error) {
	cfg := &Config{}

	// Set defaults
	setDefaults()

	// Unmarshal configuration with custom decode hook to handle string model values
	// while preserving default hooks (time.Duration, etc.)
	decoderOption := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
		stringToModelConfigHookFunc(),
	))

	if err := viper.Unmarshal(cfg, decoderOption); err != nil {
		return nil, err
	}

	// Map top-level model name to Model.Path if Model.Path is empty
	// This handles the case where model is specified as a simple string at top level
	if cfg.Model.Path == "" {
		cfg.Model.Path = viper.GetString("model")
	}

	// Map context to Model.ContextSize
	if cfg.Context > 0 {
		cfg.Model.ContextSize = cfg.Context
	}

	// Tools.Enabled defaults from tools_enabled if not explicitly set
	if !viper.IsSet("tools.enabled") {
		cfg.Tools.Enabled = cfg.ToolsEnabled
	}

	// Map system_prompt to Conversation.SystemPrompt if not set
	if cfg.Conversation.SystemPrompt == "" && cfg.SystemPrompt != "" {
		cfg.Conversation.SystemPrompt = cfg.SystemPrompt
	}

	// Expand tilde (~) in paths
	cfg.expandPaths()

	return cfg, nil
}

// expandPaths expands ~ to home directory in all path fields.
func (c *Config) expandPaths() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}

	expandPath := func(path string) string {
		if len(path) > 0 && path[0] == '~' {
			return filepath.Join(home, path[1:])
		}
		return path
	}

	c.ModelsCache = expandPath(c.ModelsCache)
	c.Model.Path = expandPath(c.Model.Path)
	c.Session.DataDir = expandPath(c.Session.DataDir)
	c.Tools.PluginPath = expandPath(c.Tools.PluginPath)
	c.Logging.Dir = expandPath(c.Logging.Dir)
}

// dataDir returns the application data directory.
// Uses SMOAICLI_DATA_DIR env var if set, otherwise ~/.local/share/smoaicli.
func dataDir() string {
	if dir := os.Getenv("SMOAICLI_DATA_DIR"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "smoaicli")
}

// cacheDir returns the application cache directory.
// Uses SMOAICLI_CACHE_DIR env var if set, otherwise ~/.cache/smoaicli.
func cacheDir() string {
	if dir := os.Getenv("SMOAICLI_CACHE_DIR"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "smoaicli")
}

// setDefaults sets default configuration values.
func setDefaults() {
	home, _ := os.UserHomeDir()
	data := dataDir()
	cache := cacheDir()

	// Models cache default
	viper.SetDefault("models_cache", filepath.Join(home, ".cache", "models"))

	// Model defaults
	viper.SetDefault("context", 131072)
	viper.SetDefault("model.context_size", 131072)
	viper.SetDefault("model.gpu_layers", -1)

	// Inference defaults
	viper.SetDefault("inference.backend", "llamacpp")
	viper.SetDefault("inference.server_path", "llama-server")
	viper.SetDefault("inference.host", "127.0.0.1")
	viper.SetDefault("inference.port", 8080)
	viper.SetDefault("inference.start_timeout", "5m")
	viper.SetDefault("inference.request_timeout", "5m")
	viper.SetDefault("inference.batch_size", 512)
	viper.SetDefault("inference.threads", 0)

	// Session defaults (ephemeral → cache dir)
	viper.SetDefault("session.data_dir", filepath.Join(cache, "sessions"))
	viper.SetDefault("session.auto_save", true)
	viper.SetDefault("session.max_sessions", 100)

	// Conversation defaults
	viper.SetDefault("conversation.system_prompt", "")
	viper.SetDefault("conversation.max_context_tokens", 0)
	viper.SetDefault("conversation.compression_threshold", 0.9)
	viper.SetDefault("conversation.temperature", 0.7)
	viper.SetDefault("conversation.top_p", 0.9)
	viper.SetDefault("conversation.repeat_penalty", 1.1)

	// Tools defaults (persistent → data dir)
	viper.SetDefault("tools_enabled", true)
	viper.SetDefault("tools.enabled", true)
	viper.SetDefault("tools.plugin_path", filepath.Join(data, "plugins"))
	viper.SetDefault("tools.auto_approve", []string{})

	// Compression defaults
	viper.SetDefault("compression.enabled", true)
	viper.SetDefault("compression.threshold", 0.9)
	viper.SetDefault("compression.keep_recent", 10)

	// UI defaults
	viper.SetDefault("ui.theme", "auto")
	viper.SetDefault("ui.markdown_enabled", true)
	viper.SetDefault("ui.show_timestamps", true)
	viper.SetDefault("ui.show_tokens", true)
	viper.SetDefault("ui.max_width", 120)

	// Logging defaults (ephemeral → cache dir)
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.dir", filepath.Join(cache, "logs"))
}
