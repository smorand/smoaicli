// Package cli provides the CLI command definitions.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/smorand/smoaicli/internal/app"
	"github.com/smorand/smoaicli/internal/config"
	"github.com/smorand/smoaicli/internal/logging"
)

var (
	verbose bool
)

var rootCmd = &cobra.Command{
	Use:   "smoaicli",
	Short: "A local-first AI chat CLI using GGUF models",
	Long: `smoaicli is a command-line interface for interacting with local AI models.

It provides a rich terminal UI with Bubble Tea, conversation persistence,
and extensible tool support through MCP and Go plugins.

Features:
  - Local GGUF model inference via llama.cpp
  - Rich terminal UI with markdown rendering
  - Conversation history and session management
  - Context compression for long conversations
  - MCP tool integration (local and HTTP)
  - Go plugin support for custom tools`,
	RunE: runChat,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Flags per specifications (FR-001)
	rootCmd.Flags().StringP("model", "m", "", "model name in models cache directory")
	rootCmd.Flags().IntP("context", "C", 131072, "context window size in tokens")
	rootCmd.Flags().StringP("resume", "r", "", "resume session by datetime (format: YYYY-MM-DD_HH-MM-SS)")
	rootCmd.Flags().BoolP("continue", "c", false, "resume most recent session")
	rootCmd.Flags().StringP("system", "s", "AGENT.md", "system prompt file path")
	rootCmd.Flags().BoolP("tools", "t", true, "enable tool calling")
	rootCmd.Flags().Bool("no-tools", false, "disable tool calling")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable debug logging")

	// Bind flags to viper
	_ = viper.BindPFlag("model.path", rootCmd.Flags().Lookup("model"))
	_ = viper.BindPFlag("context", rootCmd.Flags().Lookup("context"))
	_ = viper.BindPFlag("resume", rootCmd.Flags().Lookup("resume"))
	_ = viper.BindPFlag("continue", rootCmd.Flags().Lookup("continue"))
	_ = viper.BindPFlag("system_prompt", rootCmd.Flags().Lookup("system"))
	_ = viper.BindPFlag("tools_enabled", rootCmd.Flags().Lookup("tools"))
	_ = viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
}

func initConfig() {
	// Config file in data directory (~/.local/share/smoaicli/ or SMOAICLI_DATA_DIR)
	dataDir := os.Getenv("SMOAICLI_DATA_DIR")
	if dataDir == "" {
		home, _ := os.UserHomeDir()
		dataDir = filepath.Join(home, ".local", "share", "smoaicli")
	}
	viper.AddConfigPath(dataDir)
	viper.SetConfigType("yaml")
	viper.SetConfigName("config")

	// Environment variables
	viper.SetEnvPrefix("SMOAI")
	viper.AutomaticEnv()

	// Set defaults
	home, _ := os.UserHomeDir()
	viper.SetDefault("models_cache", filepath.Join(home, ".cache", "models"))
	viper.SetDefault("context", 131072)
	viper.SetDefault("tools_enabled", true)
	viper.SetDefault("logging.level", "info")

	// Read config file if it exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Fprintln(os.Stderr, "Error reading config file:", err)
		}
	}
}

func runChat(cmd *cobra.Command, _ []string) error {
	// Check for conflicting flags
	resumeFlag, _ := cmd.Flags().GetString("resume")
	continueFlag, _ := cmd.Flags().GetBool("continue")
	if resumeFlag != "" && continueFlag {
		return fmt.Errorf("conflicting flags: -r/--resume and -c/--continue cannot be used together")
	}

	// Handle --no-tools flag
	noTools, _ := cmd.Flags().GetBool("no-tools")
	if noTools {
		viper.Set("tools_enabled", false)
	}

	// Setup context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	// Initialize logging
	var logLevel zerolog.Level
	if verbose {
		logLevel = zerolog.DebugLevel
	} else {
		logLevel = zerolog.WarnLevel
	}
	logger := logging.New(logLevel)

	// Load and validate configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Resolve model path
	cfg.Model.Path = resolveModelPath(cfg.Model.Path, cfg.ModelsCache)

	// Check model is specified
	if cfg.Model.Path == "" {
		return fmt.Errorf("no model specified: use -m flag or set 'model' in config")
	}

	if validateErr := config.Validate(cfg); validateErr != nil {
		return fmt.Errorf("invalid configuration: %w", validateErr)
	}

	// Create and run application
	application, err := app.New(cfg, logger)
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	return application.Run(ctx)
}

// resolveModelPath resolves a model name to a full path.
// If the input is already a path, it's returned as-is.
// Otherwise, it searches in the models cache directory.
func resolveModelPath(modelName, modelsCache string) string {
	if modelName == "" {
		return ""
	}

	// If it's already an absolute path, use as-is
	if filepath.IsAbs(modelName) {
		return modelName
	}

	// If it contains path separators, treat as relative path
	if strings.Contains(modelName, string(filepath.Separator)) {
		return modelName
	}

	// If the file exists in current directory, use it
	if _, err := os.Stat(modelName); err == nil {
		return modelName
	}

	// Expand modelsCache path
	if strings.HasPrefix(modelsCache, "~") {
		home, _ := os.UserHomeDir()
		modelsCache = filepath.Join(home, modelsCache[1:])
	}

	// Try exact match first
	exactPath := filepath.Join(modelsCache, modelName)
	if _, err := os.Stat(exactPath); err == nil {
		return exactPath
	}

	// Try with .gguf extension
	withExt := filepath.Join(modelsCache, modelName+".gguf")
	if _, err := os.Stat(withExt); err == nil {
		return withExt
	}

	// Try to find a file that starts with the model name
	entries, err := os.ReadDir(modelsCache)
	if err != nil {
		return modelName
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		// Match if the file starts with the model name (case-insensitive)
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(modelName)) {
			return filepath.Join(modelsCache, name)
		}
	}

	// Return original if nothing found
	return modelName
}
