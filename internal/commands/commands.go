// Package commands handles CLI commands starting with "/".
package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/smorand/smoaicli/internal/config"
	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
)

// Result represents the result of a command execution.
type Result struct {
	Message       string // Message to display to user
	ClearScreen   bool   // Whether to clear the screen
	Reload        bool   // Whether to reload configuration
	Exit          bool   // Whether to exit the application
	CopyLast      bool   // Whether to copy the last assistant response
	CopyAll       bool   // Whether to copy entire conversation
	CopyUserIndex int    // Copy specific user message by index (-1 means not set)
}

// Handler handles command execution.
type Handler struct {
	cfg          *config.Config
	logger       *logging.Logger
	configDir    string // Path to config directory (~/.smoaicli)
	toolsManager *tools.Manager
}

// NewHandler creates a new command handler.
func NewHandler(cfg *config.Config, logger *logging.Logger, toolsManager *tools.Manager) *Handler {
	// Use SMOAICLI_DATA_DIR if set, otherwise ~/.local/share/smoaicli
	configDir := os.Getenv("SMOAICLI_DATA_DIR")
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".local", "share", "smoaicli")
	}
	return &Handler{
		cfg:          cfg,
		logger:       logger.WithComponent("commands"),
		configDir:    configDir,
		toolsManager: toolsManager,
	}
}

// IsCommand returns true if the input is a command.
func IsCommand(input string) bool {
	return strings.HasPrefix(strings.TrimSpace(input), "/")
}

// Execute executes a command and returns the result.
func (h *Handler) Execute(ctx context.Context, input string) (*Result, error) {
	input = strings.TrimSpace(input)
	if !IsCommand(input) {
		return nil, fmt.Errorf("not a command: %s", input)
	}

	// Parse command and arguments
	parts := strings.SplitN(input[1:], " ", 2)
	cmd := strings.ToLower(parts[0])
	args := ""
	if len(parts) > 1 {
		args = strings.TrimSpace(parts[1])
	}

	h.logger.Debug().Str("command", cmd).Str("args", args).Msg("Executing command")

	switch cmd {
	case "clear":
		return h.cmdClear()
	case "copy":
		return h.cmdCopy(args)
	case "mcp:add":
		return h.cmdMCPAdd(args)
	case "mcp:del":
		return h.cmdMCPDel(args)
	case "mcp:list":
		return h.cmdMCPList()
	case "plugin:add":
		return h.cmdPluginAdd(args)
	case "plugin:del":
		return h.cmdPluginDel(args)
	case "plugin:list":
		return h.cmdPluginList()
	case "tools:list":
		return h.cmdToolsList(ctx)
	case "model":
		return h.cmdModel(args)
	case "conf:write":
		return h.cmdConfWrite()
	case "conf:reload":
		return h.cmdConfReload()
	case "help":
		return h.cmdHelp()
	case "quit", "exit":
		return &Result{Message: "Goodbye!", Exit: true}, nil
	default:
		return nil, fmt.Errorf("unknown command: /%s (type /help for available commands)", cmd)
	}
}

// UpdateConfig updates the handler's config reference after reload.
func (h *Handler) UpdateConfig(cfg *config.Config) {
	h.cfg = cfg
}

// UpdateToolsManager updates the handler's tools manager reference after reload.
func (h *Handler) UpdateToolsManager(toolsManager *tools.Manager) {
	h.toolsManager = toolsManager
}

func (h *Handler) cmdClear() (*Result, error) {
	return &Result{ClearScreen: true}, nil
}

func (h *Handler) cmdHelp() (*Result, error) {
	help := `Available commands:
  /clear          - Clear the screen
  /copy           - Copy last assistant response to clipboard
  /copy all       - Copy entire conversation to clipboard
  /mcp:add <name> <command> [args...]  - Add a local MCP server
  /mcp:del <name> - Remove an MCP server
  /mcp:list       - List configured MCP servers
  /plugin:add <name> <path>  - Add a Go plugin
  /plugin:del <name>         - Remove a plugin
  /plugin:list    - List configured plugins
  /tools:list     - List all available tools by provider
  /model <name>   - Change the model and reload
  /conf:write     - Save current config to ~/.smoaicli/config.yaml
  /conf:reload    - Reload config from ~/.smoaicli/config.yaml
  /help           - Show this help
  /quit, /exit    - Exit the application

Keyboard shortcuts:
  Ctrl+Y          - Copy last assistant response to clipboard`
	return &Result{Message: help}, nil
}

func (h *Handler) cmdCopy(args string) (*Result, error) {
	args = strings.ToLower(strings.TrimSpace(args))

	switch args {
	case "", "last":
		return &Result{CopyLast: true, CopyUserIndex: -1}, nil
	case "all":
		return &Result{CopyAll: true, CopyUserIndex: -1}, nil
	default:
		return nil, fmt.Errorf("usage: /copy [last|all]")
	}
}

func (h *Handler) cmdMCPAdd(args string) (*Result, error) {
	if args == "" {
		return nil, fmt.Errorf("usage: /mcp:add <name> <command> [args...]\n  example: /mcp:add filesystem npx -y @anthropic/mcp-server-filesystem /tmp")
	}

	parts := strings.Fields(args)
	if len(parts) < 2 {
		return nil, fmt.Errorf("usage: /mcp:add <name> <command> [args...]")
	}

	name := parts[0]
	command := parts[1]
	cmdArgs := parts[2:]

	// Check if already exists
	for _, mcp := range h.cfg.Tools.MCPLocal {
		if mcp.Name == name {
			return nil, fmt.Errorf("MCP server '%s' already exists", name)
		}
	}

	// Add to config
	h.cfg.Tools.MCPLocal = append(h.cfg.Tools.MCPLocal, config.MCPLocalConfig{
		Name:    name,
		Command: command,
		Args:    cmdArgs,
	})

	return &Result{
		Message: fmt.Sprintf("Added MCP server '%s' (%s). Reloading tools...", name, command),
		Reload:  true,
	}, nil
}

func (h *Handler) cmdMCPDel(args string) (*Result, error) {
	if args == "" {
		// List available MCPs to help user
		if len(h.cfg.Tools.MCPLocal) == 0 {
			return nil, fmt.Errorf("no MCP servers configured")
		}
		var names []string
		for _, mcp := range h.cfg.Tools.MCPLocal {
			names = append(names, mcp.Name)
		}
		return nil, fmt.Errorf("usage: /mcp:del <name>\n  available: %s", strings.Join(names, ", "))
	}

	name := strings.TrimSpace(args)
	found := false
	var newList []config.MCPLocalConfig
	for _, mcp := range h.cfg.Tools.MCPLocal {
		if mcp.Name == name {
			found = true
		} else {
			newList = append(newList, mcp)
		}
	}

	if !found {
		return nil, fmt.Errorf("MCP server '%s' not found", name)
	}

	h.cfg.Tools.MCPLocal = newList
	return &Result{
		Message: fmt.Sprintf("Removed MCP server '%s'. Reloading tools...", name),
		Reload:  true,
	}, nil
}

func (h *Handler) cmdMCPList() (*Result, error) {
	if len(h.cfg.Tools.MCPLocal) == 0 && len(h.cfg.Tools.MCPHTTP) == 0 {
		return &Result{Message: "No MCP servers configured."}, nil
	}

	var sb strings.Builder
	sb.WriteString("MCP Servers:\n")

	if len(h.cfg.Tools.MCPLocal) > 0 {
		sb.WriteString("\nLocal (stdio):\n")
		for _, mcp := range h.cfg.Tools.MCPLocal {
			args := ""
			if len(mcp.Args) > 0 {
				args = " " + strings.Join(mcp.Args, " ")
			}
			fmt.Fprintf(&sb, "  - %s: %s%s\n", mcp.Name, mcp.Command, args)
		}
	}

	if len(h.cfg.Tools.MCPHTTP) > 0 {
		sb.WriteString("\nHTTP:\n")
		for _, mcp := range h.cfg.Tools.MCPHTTP {
			fmt.Fprintf(&sb, "  - %s: %s\n", mcp.Name, mcp.URL)
		}
	}

	return &Result{Message: sb.String()}, nil
}

func (h *Handler) cmdPluginAdd(args string) (*Result, error) {
	if args == "" {
		return nil, fmt.Errorf("usage: /plugin:add <name> <path>\n  example: /plugin:add myplugin /path/to/plugin.so")
	}

	parts := strings.Fields(args)
	if len(parts) < 2 {
		return nil, fmt.Errorf("usage: /plugin:add <name> <path>")
	}

	name := parts[0]
	path := parts[1]

	// Check if file exists
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("plugin file not found: %s", path)
	}

	// Check if already exists
	for _, plugin := range h.cfg.Tools.Plugins {
		if plugin.Name == name {
			return nil, fmt.Errorf("plugin '%s' already exists", name)
		}
	}

	// Add to config
	h.cfg.Tools.Plugins = append(h.cfg.Tools.Plugins, config.PluginConfig{
		Name: name,
		Path: path,
	})

	return &Result{
		Message: fmt.Sprintf("Added plugin '%s' from %s. Reloading tools...", name, path),
		Reload:  true,
	}, nil
}

func (h *Handler) cmdPluginDel(args string) (*Result, error) {
	if args == "" {
		if len(h.cfg.Tools.Plugins) == 0 {
			return nil, fmt.Errorf("no plugins configured")
		}
		var names []string
		for _, plugin := range h.cfg.Tools.Plugins {
			names = append(names, plugin.Name)
		}
		return nil, fmt.Errorf("usage: /plugin:del <name>\n  available: %s", strings.Join(names, ", "))
	}

	name := strings.TrimSpace(args)
	found := false
	var newList []config.PluginConfig
	for _, plugin := range h.cfg.Tools.Plugins {
		if plugin.Name == name {
			found = true
		} else {
			newList = append(newList, plugin)
		}
	}

	if !found {
		return nil, fmt.Errorf("plugin '%s' not found", name)
	}

	h.cfg.Tools.Plugins = newList
	return &Result{
		Message: fmt.Sprintf("Removed plugin '%s'. Reloading tools...", name),
		Reload:  true,
	}, nil
}

func (h *Handler) cmdPluginList() (*Result, error) {
	if len(h.cfg.Tools.Plugins) == 0 {
		return &Result{Message: "No plugins configured."}, nil
	}

	var sb strings.Builder
	sb.WriteString("Plugins:\n")
	for _, plugin := range h.cfg.Tools.Plugins {
		fmt.Fprintf(&sb, "  - %s: %s\n", plugin.Name, plugin.Path)
	}

	return &Result{Message: sb.String()}, nil
}

func (h *Handler) cmdToolsList(ctx context.Context) (*Result, error) {
	if h.toolsManager == nil {
		return &Result{Message: "Tools are not enabled."}, nil
	}

	providers := h.toolsManager.GetProviders(ctx)
	if len(providers) == 0 {
		return &Result{Message: "No tool providers registered."}, nil
	}

	var sb strings.Builder
	sb.WriteString("Available Tools:\n")

	totalTools := 0
	for _, provider := range providers {
		fmt.Fprintf(&sb, "\n[%s] (%d tools):\n", provider.Name, len(provider.Tools))
		for _, tool := range provider.Tools {
			fmt.Fprintf(&sb, "  • %s - %s\n", tool.Name, tool.Description)
			totalTools++
		}
	}

	fmt.Fprintf(&sb, "\nTotal: %d providers, %d tools", len(providers), totalTools)
	return &Result{Message: sb.String()}, nil
}

func (h *Handler) cmdModel(args string) (*Result, error) {
	if args == "" {
		return nil, fmt.Errorf("usage: /model <name>\n  current model: %s", h.cfg.Model.Path)
	}

	modelName := strings.TrimSpace(args)
	h.cfg.Model.Path = modelName

	return &Result{
		Message: fmt.Sprintf("Changing model to '%s'. Reloading backend...", modelName),
		Reload:  true,
	}, nil
}

func (h *Handler) cmdConfWrite() (*Result, error) {
	configPath := filepath.Join(h.configDir, "config.yaml")

	// Read existing config file if it exists
	existingData := make(map[string]any)
	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, &existingData); err != nil {
			h.logger.Warn().Err(err).Msg("Failed to parse existing config, will overwrite")
		}
	}

	// Update only the fields we manage
	if existingData["model"] == nil {
		existingData["model"] = make(map[string]any)
	}
	modelMap := existingData["model"].(map[string]any)
	modelMap["path"] = h.cfg.Model.Path
	modelMap["context_size"] = h.cfg.Model.ContextSize
	modelMap["gpu_layers"] = h.cfg.Model.GPULayers

	// Update tools config
	if existingData["tools"] == nil {
		existingData["tools"] = make(map[string]any)
	}
	toolsMap := existingData["tools"].(map[string]any)
	toolsMap["enabled"] = h.cfg.Tools.Enabled

	// MCP Local
	mcpLocalList := make([]map[string]any, 0, len(h.cfg.Tools.MCPLocal))
	for _, mcp := range h.cfg.Tools.MCPLocal {
		mcpLocalList = append(mcpLocalList, map[string]any{
			"name":    mcp.Name,
			"command": mcp.Command,
			"args":    mcp.Args,
		})
	}
	toolsMap["mcp_local"] = mcpLocalList

	// Plugins
	pluginList := make([]map[string]any, 0, len(h.cfg.Tools.Plugins))
	for _, plugin := range h.cfg.Tools.Plugins {
		pluginList = append(pluginList, map[string]any{
			"name": plugin.Name,
			"path": plugin.Path,
		})
	}
	toolsMap["plugins"] = pluginList

	// Ensure directory exists
	if err := os.MkdirAll(h.configDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write config
	data, err := yaml.Marshal(existingData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		return nil, fmt.Errorf("failed to write config: %w", err)
	}

	return &Result{Message: fmt.Sprintf("Configuration saved to %s", configPath)}, nil
}

func (h *Handler) cmdConfReload() (*Result, error) {
	return &Result{
		Message: "Reloading configuration from file...",
		Reload:  true,
	}, nil
}
