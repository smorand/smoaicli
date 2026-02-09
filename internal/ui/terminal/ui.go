// Package terminal provides a Bubble Tea based terminal UI.
package terminal

import (
	"context"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
	"github.com/smorand/smoaicli/internal/ui"
)

// Config holds terminal UI configuration.
type Config struct {
	MarkdownEnabled bool
	ShowTimestamps  bool
	MaxWidth        int
	Theme           string
	ModelName       string
	ContextWindow   int
}

// UI implements the ui.UI interface using Bubble Tea.
type UI struct {
	cfg                 *Config
	logger              *logging.Logger
	program             *tea.Program
	model               *Model
	readyChan           chan struct{}    // Buffered channel to signal backend ready
	pendingLoadDuration time.Duration    // Load duration stored when NotifyReady called before program starts
}

// New creates a new terminal UI.
func New(cfg *Config, logger *logging.Logger) *UI {
	return &UI{
		cfg:       cfg,
		logger:    logger.WithComponent("terminal-ui"),
		readyChan: make(chan struct{}, 1),
	}
}

// Run starts the UI main loop.
func (u *UI) Run(ctx context.Context, handler ui.EventHandler) error {
	u.logger.Debug().Msg("Starting terminal UI")

	// Create the model
	u.model = NewModel(u.cfg, handler, u.logger)

	// Create the program
	u.program = tea.NewProgram(
		u.model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
		tea.WithContext(ctx),
	)

	// Check if backend is already ready (sent before program was created)
	select {
	case <-u.readyChan:
		u.logger.Debug().Msg("Backend was already ready, sending modelReadyMsg")
		u.program.Send(modelReadyMsg{loadDuration: u.pendingLoadDuration})
	default:
		u.logger.Debug().Msg("Backend not ready yet, waiting for NotifyReady")
	}

	// Run the program
	finalModel, err := u.program.Run()
	if err != nil {
		return fmt.Errorf("UI error: %w", err)
	}

	// Print session summary
	if m, ok := finalModel.(*Model); ok {
		if summary := m.SessionSummary(); summary != "" {
			fmt.Fprintln(os.Stderr, summary)
		}
		if m.err != nil {
			return m.err
		}
	}

	return nil
}

// RenderMessage renders a message (called from handler goroutine).
func (u *UI) RenderMessage(msg ui.Message) error {
	if u.program != nil {
		u.program.Send(messageMsg{msg: msg})
	}
	return nil
}

// RenderStreaming renders streaming tokens.
func (u *UI) RenderStreaming(ctx context.Context, tokens <-chan string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case token, ok := <-tokens:
			if !ok {
				// Channel closed, streaming complete
				if u.program != nil {
					u.program.Send(streamCompleteMsg{})
				}
				return nil
			}
			if u.program != nil {
				u.program.Send(tokenMsg{token: token})
			}
		}
	}
}

// RenderStatus renders the current status.
func (u *UI) RenderStatus(status ui.Status) error {
	if u.program != nil {
		u.program.Send(statusMsg{status: status})
	}
	return nil
}

// RenderToolApproval prompts for tool execution approval.
func (u *UI) RenderToolApproval(req tools.ApprovalRequest) (approved bool, always bool, err error) {
	if u.program == nil {
		return false, false, fmt.Errorf("UI not running")
	}

	// Send approval request and wait for response
	responseChan := make(chan toolApprovalResponse, 1)
	u.program.Send(toolApprovalMsg{
		request:  req,
		response: responseChan,
	})

	// Wait for user response
	resp := <-responseChan
	return resp.approved, resp.always, nil
}

// ReadMessage reads a message from the user.
func (u *UI) ReadMessage(ctx context.Context) (string, error) {
	// This is handled through the Bubble Tea event loop
	// The actual reading happens in the Model.Update method
	<-ctx.Done()
	return "", ctx.Err()
}

// OnInterrupt registers an interrupt handler.
func (u *UI) OnInterrupt(handler func()) {
	// Interrupt handling is done through the Bubble Tea program
	// The handler will be called when the user presses Ctrl+C
	if u.model != nil {
		u.model.onInterrupt = handler
	}
}

// RenderSystemMessage renders a system message.
func (u *UI) RenderSystemMessage(msg string) {
	if u.program != nil {
		u.program.Send(systemMessageMsg{msg: msg})
	}
}

// ClearScreen clears the screen.
func (u *UI) ClearScreen() {
	if u.program != nil {
		u.program.Send(clearScreenMsg{})
	}
}

// CopyToClipboard copies conversation to clipboard.
func (u *UI) CopyToClipboard(copyLast, copyAll bool) {
	if u.program != nil {
		u.program.Send(copyToClipboardMsg{copyLast: copyLast, copyAll: copyAll})
	}
}

// NotifyReady notifies the UI that the backend is ready.
func (u *UI) NotifyReady(loadDuration time.Duration) {
	u.logger.Debug().Bool("program_exists", u.program != nil).Dur("load_duration", loadDuration).Msg("NotifyReady called")
	if u.program != nil {
		u.logger.Debug().Msg("Sending modelReadyMsg to program")
		u.program.Send(modelReadyMsg{loadDuration: loadDuration})
	} else {
		// Program not started yet, signal via channel with duration
		u.logger.Debug().Msg("Program not started, sending to readyChan")
		u.pendingLoadDuration = loadDuration
		select {
		case u.readyChan <- struct{}{}:
			u.logger.Debug().Msg("Sent to readyChan")
		default:
			u.logger.Debug().Msg("readyChan already has signal")
		}
	}
}

// NotifyLoadError notifies the UI that the backend failed to load.
func (u *UI) NotifyLoadError(err error) {
	u.logger.Error().Err(err).Msg("NotifyLoadError called")
	if u.program != nil {
		u.program.Send(modelLoadErrorMsg{err: err})
	}
}

// UpdateContextUsage updates the last assistant message with context token usage.
func (u *UI) UpdateContextUsage(promptTokens int) {
	if u.program != nil {
		u.program.Send(contextUsageMsg{promptTokens: promptTokens})
	}
}

// Ensure UI implements ui.UI.
var _ ui.UI = (*UI)(nil)
