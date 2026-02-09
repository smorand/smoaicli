// Package app provides the main application orchestration.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/smorand/smoaicli/internal/commands"
	"github.com/smorand/smoaicli/internal/config"
	"github.com/smorand/smoaicli/internal/conversation"
	"github.com/smorand/smoaicli/internal/inference"
	"github.com/smorand/smoaicli/internal/inference/llamacpp"
	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/session"
	"github.com/smorand/smoaicli/internal/tools"
	"github.com/smorand/smoaicli/internal/tools/mcp/http"
	"github.com/smorand/smoaicli/internal/tools/mcp/local"
	"github.com/smorand/smoaicli/internal/tools/plugin"
	"github.com/smorand/smoaicli/internal/ui"
	"github.com/smorand/smoaicli/internal/ui/terminal"
)

// App represents the main application.
type App struct {
	cfg      *config.Config
	logger   *logging.Logger
	backend  inference.Backend
	ui       ui.UI
	session  *session.Session
	conv     *conversation.Conversation
	tools    *tools.Manager
	commands *commands.Handler
	logFile  *os.File // App log file handle
}

// New creates a new application instance.
func New(cfg *config.Config, logger *logging.Logger) (*App, error) {
	app := &App{
		cfg:    cfg,
		logger: logger.WithComponent("app"),
	}

	return app, nil
}

// Run starts the application main loop.
func (a *App) Run(ctx context.Context) error {
	a.logger.Info().Msg("Starting smoaicli")

	// Initialize components (except starting the backend)
	if err := a.initialize(ctx); err != nil {
		return fmt.Errorf("initialization failed: %w", err)
	}

	// Create a cancellable context for the backend
	backendCtx, cancelBackend := context.WithCancel(ctx)
	defer cancelBackend()

	// Run cleanup on exit
	defer a.cleanup(ctx)

	// Start backend asynchronously and notify UI when ready
	backendErrChan := make(chan error, 1)
	go func() {
		startTime := time.Now()
		a.logger.Debug().Msg("Starting backend in goroutine")
		if err := a.backend.Start(backendCtx); err != nil {
			a.logger.Error().Err(err).Msg("Backend start failed")
			// Don't report context cancelled as an error
			if backendCtx.Err() == nil {
				a.ui.NotifyLoadError(err)
				backendErrChan <- err
			}
			return
		}
		loadDuration := time.Since(startTime)
		a.logger.Info().Dur("load_duration", loadDuration).Msg("Inference backend started")
		a.ui.NotifyReady(loadDuration)
		backendErrChan <- nil
	}()

	// Run the main loop (blocks until exit)
	uiErr := a.runMainLoop(ctx)

	// Cancel backend context to stop any pending operations
	cancelBackend()

	// Check for backend startup errors
	select {
	case backendErr := <-backendErrChan:
		if backendErr != nil && uiErr == nil {
			return fmt.Errorf("backend startup failed: %w", backendErr)
		}
	default:
		// Backend not yet started or already done
	}

	return uiErr
}

// initialize sets up all application components.
func (a *App) initialize(ctx context.Context) error {
	var err error

	// Initialize session first (needed for log file naming)
	if err = a.initSession(ctx); err != nil {
		return fmt.Errorf("failed to initialize session: %w", err)
	}

	// Initialize inference backend (with session ID for log file)
	if err = a.initBackend(ctx, a.session.ID); err != nil {
		return fmt.Errorf("failed to initialize backend: %w", err)
	}

	// Initialize conversation
	if err = a.initConversation(ctx); err != nil {
		return fmt.Errorf("failed to initialize conversation: %w", err)
	}

	// Initialize tool manager
	if err = a.initTools(ctx); err != nil {
		return fmt.Errorf("failed to initialize tools: %w", err)
	}

	// Initialize command handler (needs tools manager for /tools:list)
	a.commands = commands.NewHandler(a.cfg, a.logger, a.tools)

	// Initialize UI (must be last)
	if err = a.initUI(ctx); err != nil {
		return fmt.Errorf("failed to initialize UI: %w", err)
	}

	return nil
}

func (a *App) initBackend(_ context.Context, sessionID string) error {
	a.logger.Debug().Msg("Initializing inference backend")

	// Create llama.cpp backend with log directory (don't start yet)
	a.backend = llamacpp.New(&llamacpp.Config{
		ModelPath:      a.cfg.Model.Path,
		ContextSize:    a.cfg.Model.ContextSize,
		GPULayers:      a.cfg.Model.GPULayers,
		ServerPath:     a.cfg.Inference.ServerPath,
		Host:           a.cfg.Inference.Host,
		Port:           a.cfg.Inference.Port,
		StartTimeout:   a.cfg.Inference.StartTimeout,
		RequestTimeout: a.cfg.Inference.RequestTimeout,
		BatchSize:      a.cfg.Inference.BatchSize,
		Threads:        a.cfg.Inference.Threads,
		LogDir:         a.cfg.Logging.Dir,
		SessionID:      sessionID,
	}, a.logger.WithComponent("llamacpp"))

	a.logger.Debug().Msg("Inference backend created (not started yet)")
	return nil
}

func (a *App) initSession(ctx context.Context) error {
	a.logger.Debug().Msg("Initializing session")

	mgr := session.NewManager(a.cfg.Session.DataDir, a.logger.WithComponent("session"))

	// Load or create session
	var err error
	if a.cfg.Session.Name != "" {
		a.session, err = mgr.Load(ctx, a.cfg.Session.Name)
		if err != nil {
			if errors.Is(err, session.ErrNotFound) {
				// Create new session if not found
				a.session, err = mgr.Create(ctx, a.cfg.Session.Name)
				if err != nil {
					return err
				}
			} else {
				return err
			}
		}
	} else {
		// Create anonymous session
		a.session, err = mgr.CreateAnonymous(ctx)
		if err != nil {
			return err
		}
	}

	// Enable file logging with session ID
	if a.cfg.Logging.Dir != "" {
		logPath := filepath.Join(a.cfg.Logging.Dir, a.session.ID+"-app.log")
		logFile, err := a.logger.EnableFileLogging(logPath)
		if err != nil {
			a.logger.Warn().Err(err).Str("path", logPath).Msg("Failed to enable file logging")
		} else {
			a.logFile = logFile
			a.logger.Debug().Str("path", logPath).Msg("File logging enabled")
		}
	}

	a.logger.Info().Str("session_id", a.session.ID).Msg("Session initialized")
	return nil
}

func (a *App) initConversation(_ context.Context) error {
	a.logger.Debug().Msg("Initializing conversation")

	a.conv = conversation.New(&conversation.Config{
		SystemPrompt:     a.cfg.Conversation.SystemPrompt,
		MaxContextTokens: a.cfg.Conversation.MaxContextTokens,
	}, a.logger.WithComponent("conversation"))

	// Load messages from session if available
	if a.session != nil && len(a.session.Messages) > 0 {
		a.conv.LoadMessages(a.session.Messages)
	}

	return nil
}

func (a *App) initTools(ctx context.Context) error {
	if !a.cfg.Tools.Enabled {
		a.logger.Debug().Msg("Tools disabled")
		return nil
	}

	a.logger.Debug().Msg("Initializing tool manager")

	a.tools = tools.NewManager(a.logger.WithComponent("tools"))

	// Register auto-approve patterns
	for _, pattern := range a.cfg.Tools.AutoApprove {
		a.tools.AutoApprove(pattern)
	}

	// Initialize MCP local providers
	for _, mcpCfg := range a.cfg.Tools.MCPLocal {
		provider := local.NewProvider(mcpCfg.Name, mcpCfg.Command, mcpCfg.Args, mcpCfg.Env, a.logger)
		if err := a.tools.RegisterProvider(ctx, provider); err != nil {
			a.logger.Warn().Err(err).Str("name", mcpCfg.Name).Msg("Failed to initialize MCP local provider")
		}
	}

	// Initialize MCP HTTP providers
	for _, mcpCfg := range a.cfg.Tools.MCPHTTP {
		provider := http.NewProvider(mcpCfg.Name, mcpCfg.URL, mcpCfg.Auth, a.logger)
		if err := a.tools.RegisterProvider(ctx, provider); err != nil {
			a.logger.Warn().Err(err).Str("name", mcpCfg.Name).Msg("Failed to initialize MCP HTTP provider")
		}
	}

	// Initialize plugin providers
	a.logger.Debug().Int("count", len(a.cfg.Tools.Plugins)).Str("plugin_path", a.cfg.Tools.PluginPath).Msg("Loading plugins")
	for _, pluginCfg := range a.cfg.Tools.Plugins {
		pluginPath := pluginCfg.Path
		// If path is not absolute, resolve relative to plugin_path
		if !filepath.IsAbs(pluginPath) {
			pluginPath = filepath.Join(a.cfg.Tools.PluginPath, pluginPath)
		}
		a.logger.Debug().Str("name", pluginCfg.Name).Str("path", pluginPath).Bool("require_approval", pluginCfg.RequireApproval).Msg("Loading plugin")
		provider, err := plugin.LoadProvider(pluginCfg.Name, pluginPath, pluginCfg.RequireApproval, a.logger)
		if err != nil {
			a.logger.Warn().Err(err).Str("name", pluginCfg.Name).Str("path", pluginPath).Msg("Failed to load plugin")
			continue
		}
		if err := a.tools.RegisterProvider(ctx, provider); err != nil {
			a.logger.Warn().Err(err).Str("name", pluginCfg.Name).Msg("Failed to initialize plugin provider")
		} else {
			a.logger.Info().Str("name", pluginCfg.Name).Msg("Plugin loaded successfully")
		}
	}

	a.logger.Info().Int("tools", a.tools.ToolCount()).Msg("Tool manager initialized")
	return nil
}

func (a *App) initUI(_ context.Context) error {
	a.logger.Debug().Msg("Initializing UI")

	a.ui = terminal.New(&terminal.Config{
		MarkdownEnabled: a.cfg.UI.MarkdownEnabled,
		ShowTimestamps:  a.cfg.UI.ShowTimestamps,
		MaxWidth:        a.cfg.UI.MaxWidth,
		Theme:           a.cfg.UI.Theme,
		ModelName:       strings.TrimSuffix(filepath.Base(a.cfg.Model.Path), filepath.Ext(a.cfg.Model.Path)),
		ContextWindow:   a.cfg.Model.ContextSize,
	}, a.logger.WithComponent("ui"))

	return nil
}

// runMainLoop runs the main chat loop.
func (a *App) runMainLoop(ctx context.Context) error {
	// Run the UI (this blocks until exit)
	return a.ui.Run(ctx, &uiHandler{app: a})
}

// cleanup performs cleanup on application exit.
func (a *App) cleanup(ctx context.Context) {
	a.logger.Debug().Msg("Cleaning up")

	// Save session if enabled
	if a.cfg.Session.AutoSave && a.session != nil && !a.cfg.Session.NoHistory {
		a.session.Messages = a.conv.Messages()
		mgr := session.NewManager(a.cfg.Session.DataDir, a.logger.WithComponent("session"))
		if err := mgr.Save(ctx, a.session); err != nil {
			a.logger.Error().Err(err).Msg("Failed to save session")
		}
	}

	// Stop inference backend
	if a.backend != nil {
		if err := a.backend.Stop(ctx); err != nil {
			a.logger.Error().Err(err).Msg("Failed to stop backend")
		}
	}

	// Close tools
	if a.tools != nil {
		if err := a.tools.Close(ctx); err != nil {
			a.logger.Error().Err(err).Msg("Failed to close tools")
		}
	}

	a.logger.Info().Msg("Cleanup complete")

	// Close log file (after final log message)
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
}

// reloadTools reinitializes the tool manager with current config.
func (a *App) reloadTools(ctx context.Context) error {
	a.logger.Info().Msg("Reloading tools...")

	// Close existing tools
	if a.tools != nil {
		if err := a.tools.Close(ctx); err != nil {
			a.logger.Warn().Err(err).Msg("Error closing existing tools")
		}
	}

	// Reinitialize tools
	return a.initTools(ctx)
}

// reloadBackend reinitializes the inference backend with current config.
func (a *App) reloadBackend(ctx context.Context) error {
	a.logger.Info().Msg("Reloading backend...")

	// Stop existing backend
	if a.backend != nil {
		if err := a.backend.Stop(ctx); err != nil {
			a.logger.Warn().Err(err).Msg("Error stopping existing backend")
		}
	}

	// Reinitialize backend
	return a.initBackend(ctx, a.session.ID)
}

// reload reinitializes tools and backend as needed.
func (a *App) reload(ctx context.Context, reloadBackend bool) error {
	// Always reload tools
	if err := a.reloadTools(ctx); err != nil {
		return fmt.Errorf("failed to reload tools: %w", err)
	}

	// Optionally reload backend (for model changes)
	if reloadBackend {
		if err := a.reloadBackend(ctx); err != nil {
			return fmt.Errorf("failed to reload backend: %w", err)
		}
	}

	// Update command handler references
	a.commands.UpdateConfig(a.cfg)
	a.commands.UpdateToolsManager(a.tools)

	return nil
}

// uiHandler implements the UI event handler.
type uiHandler struct {
	app *App
}

// HandleMessage processes a user message or command.
func (h *uiHandler) HandleMessage(ctx context.Context, userMsg string) error {
	// Check if it's a command
	if commands.IsCommand(userMsg) {
		return h.handleCommand(ctx, userMsg)
	}

	// Add user message to conversation
	h.app.conv.AddUserMessage(userMsg)

	// Loop until no more tool calls (model may call tools multiple times)
	for {
		// Build request with current conversation
		messages := h.app.conv.Messages()
		req := inference.GenerateRequest{
			Messages:      messages,
			Temperature:   h.app.cfg.Conversation.Temperature,
			TopP:          h.app.cfg.Conversation.TopP,
			RepeatPenalty: h.app.cfg.Conversation.RepeatPenalty,
		}

		// Add tools if available
		if h.app.tools != nil {
			toolDefs, err := h.app.tools.Tools(ctx)
			if err != nil {
				h.app.logger.Warn().Err(err).Msg("Failed to get tools")
			} else {
				// Convert tools.ToolDefinition to inference.ToolDefinition
				req.Tools = make([]inference.ToolDefinition, len(toolDefs))
				for i, td := range toolDefs {
					req.Tools[i] = inference.ToolDefinition{
						Name:        td.Name,
						Description: td.Description,
						Parameters:  td.Parameters,
					}
				}
			}
		}

		// Start streaming response
		tokenChan := make(chan string, 100)
		errChan := make(chan error, 1)
		var resp *inference.GenerateResponse

		// Signal UI to enter streaming mode (sets streamStartTime, enables live display)
		_ = h.app.ui.RenderStatus(ui.StatusGenerating)

		go func() {
			var err error
			resp, err = h.app.backend.GenerateStream(ctx, req, tokenChan)
			errChan <- err
		}()

		// Render streaming tokens
		if err := h.app.ui.RenderStreaming(ctx, tokenChan); err != nil {
			return err
		}

		// Wait for generation to complete
		if err := <-errChan; err != nil {
			return err
		}

		// Update context usage in UI
		if resp.TokensUsed.PromptTokens > 0 {
			h.app.ui.UpdateContextUsage(resp.TokensUsed.PromptTokens)
		}

		// Handle tool calls if any
		if len(resp.ToolCalls) > 0 {
			// Add assistant message with tool calls to conversation
			h.app.conv.AddAssistantMessageWithToolCalls(resp.Content, resp.ToolCalls)

			if err := h.handleToolCalls(ctx, resp.ToolCalls); err != nil {
				return err
			}
			// Continue loop to get model's response with tool results
			continue
		}

		// No tool calls - add final assistant message and exit loop
		h.app.conv.AddAssistantMessage(resp.Content)
		break
	}

	return nil
}

// handleCommand processes a command.
func (h *uiHandler) handleCommand(ctx context.Context, input string) error {
	result, err := h.app.commands.Execute(ctx, input)
	if err != nil {
		h.app.ui.RenderSystemMessage(fmt.Sprintf("Error: %v", err))
		return nil // Don't propagate command errors
	}

	// Handle clear screen
	if result.ClearScreen {
		h.app.ui.ClearScreen()
		return nil
	}

	// Handle copy commands
	if result.CopyLast || result.CopyAll {
		h.app.ui.CopyToClipboard(result.CopyLast, result.CopyAll)
		return nil
	}

	// Handle exit
	if result.Exit {
		if result.Message != "" {
			h.app.ui.RenderSystemMessage(result.Message)
		}
		return ui.ErrExit
	}

	// Display message if any
	if result.Message != "" {
		h.app.ui.RenderSystemMessage(result.Message)
	}

	// Handle reload
	if result.Reload {
		// Check if this is a model change (needs backend reload)
		needsBackendReload := false
		if h.app.backend != nil {
			// Model command triggers backend reload
			needsBackendReload = true
		}

		if err := h.app.reload(ctx, needsBackendReload); err != nil {
			h.app.ui.RenderSystemMessage(fmt.Sprintf("Reload error: %v", err))
		} else {
			h.app.ui.RenderSystemMessage("Reload complete.")
		}
	}

	return nil
}

// handleToolCalls processes tool calls from the model.
func (h *uiHandler) handleToolCalls(ctx context.Context, calls []inference.ToolCall) error {
	for _, call := range calls {
		// Check if approval is required
		approved := true
		if h.app.tools.RequiresApproval(call.Name) {
			var always bool
			var err error
			approved, always, err = h.app.ui.RenderToolApproval(tools.ApprovalRequest{
				ToolName:  call.Name,
				Arguments: call.Arguments,
			})
			if err != nil {
				return err
			}

			if always {
				h.app.tools.AutoApprove(call.Name)
			}
		}

		if !approved {
			h.app.conv.AddToolResult(call.ID, "Tool execution declined by user")
			continue
		}

		// Execute tool
		result, err := h.app.tools.Execute(ctx, call.Name, call.Arguments)
		if err != nil {
			h.app.conv.AddToolResult(call.ID, fmt.Sprintf("Error: %v", err))
			continue
		}

		h.app.conv.AddToolResult(call.ID, result.Content)
	}

	return nil
}
