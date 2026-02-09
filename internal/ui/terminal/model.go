package terminal

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"golang.design/x/clipboard"

	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
	"github.com/smorand/smoaicli/internal/ui"
)

// Message types for the Bubble Tea program.
type (
	messageMsg struct {
		msg ui.Message
	}

	tokenMsg struct {
		token string
	}

	streamCompleteMsg struct{}

	statusMsg struct {
		status ui.Status
	}

	toolApprovalMsg struct {
		request  tools.ApprovalRequest
		response chan<- toolApprovalResponse
	}

	toolApprovalResponse struct {
		approved bool
		always   bool
	}

	submitMsg struct {
		content string
	}

	errMsg struct {
		err error
	}

	responseMsg struct {
		err error
	}

	systemMessageMsg struct {
		msg string
	}

	clearScreenMsg struct{}

	copyToClipboardMsg struct {
		copyLast bool
		copyAll  bool
	}

	modelReadyMsg struct {
		loadDuration time.Duration
	}

	modelLoadErrorMsg struct {
		err error
	}

	contextUsageMsg struct {
		promptTokens int
	}
)

// Model is the Bubble Tea model for the terminal UI.
type Model struct {
	cfg         *Config
	handler     ui.EventHandler
	logger      *logging.Logger
	onInterrupt func()
	err         error

	// UI components
	viewport viewport.Model
	textarea textarea.Model
	spinner  spinner.Model
	styles   *Styles

	// State
	status          ui.Status
	messages        []ui.Message
	streamingBuffer strings.Builder
	isStreaming     bool
	isProcessing    bool // True while HandleMessage is running (prevents concurrent submissions)
	ready           bool
	width           int
	height          int
	loadDuration    string // Message showing model load time
	loadError       string // Error message if model failed to load

	// Response stats tracking
	streamStartTime  time.Time
	streamTokenCount int

	// Session stats
	sessionTokens        int
	sessionResponseTimes []time.Duration

	// Tool approval state
	pendingApproval *toolApprovalMsg

	// Input history
	history      []string
	historyIndex int
	savedInput   string // Current input saved when navigating history
}

// NewModel creates a new terminal UI model.
func NewModel(cfg *Config, handler ui.EventHandler, logger *logging.Logger) *Model {
	ta := textarea.New()
	ta.Placeholder = "Type your message... (Enter to send, Shift+Enter for newline)"
	ta.Focus()
	ta.CharLimit = 0 // No limit
	ta.SetWidth(80)
	ta.SetHeight(3)
	ta.ShowLineNumbers = false

	s := spinner.New()
	s.Spinner = spinner.Dot

	return &Model{
		cfg:          cfg,
		handler:      handler,
		logger:       logger,
		textarea:     ta,
		spinner:      s,
		styles:       NewStyles(cfg.Theme),
		status:       ui.StatusLoading,
		messages:     make([]ui.Message, 0),
		history:      make([]string, 0),
		historyIndex: -1,
	}
}

// Init initializes the model.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		m.spinner.Tick,
	)
}

// Update handles messages.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle special keys first
		if cmd, handled := m.handleSpecialKey(msg); handled {
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			return m, tea.Batch(cmds...)
		}
		// Fall through for regular keys - textarea will handle them below

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Chrome lines: header(1) + gap(1) + gap-after-viewport(1) + status(1) +
		// textarea(3) + help(1) + margin(1) = 9
		viewportHeight := max(msg.Height-9, 1)

		if !m.ready {
			m.viewport = viewport.New(msg.Width, viewportHeight)
			m.viewport.YPosition = 0
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = viewportHeight
		}

		m.textarea.SetWidth(msg.Width - 4)
		m.updateViewport()

	case messageMsg:
		m.messages = append(m.messages, msg.msg)
		m.updateViewport()

	case tokenMsg:
		m.streamingBuffer.WriteString(msg.token)
		m.streamTokenCount++
		m.updateViewport()

	case streamCompleteMsg:
		if m.streamingBuffer.Len() > 0 {
			responseTime := time.Since(m.streamStartTime)
			m.messages = append(m.messages, ui.Message{
				Role:         "assistant",
				Content:      m.streamingBuffer.String(),
				Timestamp:    time.Now().Format(time.RFC3339),
				ResponseTime: responseTime,
				TokenCount:   m.streamTokenCount,
			})
			// Track session stats
			m.sessionTokens += m.streamTokenCount
			m.sessionResponseTimes = append(m.sessionResponseTimes, responseTime)
			m.streamingBuffer.Reset()
		}
		m.isStreaming = false
		m.streamTokenCount = 0
		m.status = ui.StatusIdle
		m.updateViewport()

	case statusMsg:
		m.status = msg.status
		if msg.status == ui.StatusGenerating {
			m.isStreaming = true
			m.streamingBuffer.Reset()
			m.streamStartTime = time.Now()
			m.streamTokenCount = 0
		}

	case toolApprovalMsg:
		m.pendingApproval = &msg
		m.status = ui.StatusToolCall

	case submitMsg:
		// Add user message to display
		m.messages = append(m.messages, ui.Message{
			Role:      "user",
			Content:   msg.content,
			Timestamp: time.Now().Format(time.RFC3339),
		})
		m.updateViewport()
		m.status = ui.StatusThinking
		m.isProcessing = true // Block new submissions until HandleMessage completes

		// Process message asynchronously
		cmds = append(cmds, m.processMessage(msg.content))

	case responseMsg:
		m.status = ui.StatusIdle
		m.isProcessing = false // Allow new submissions now that HandleMessage is done
		if msg.err != nil {
			// Check for exit request
			if msg.err == ui.ErrExit {
				return m, tea.Quit
			}
			m.messages = append(m.messages, ui.Message{
				Role:    "error",
				Content: msg.err.Error(),
			})
			m.updateViewport()
		}

	case errMsg:
		m.err = msg.err
		return m, tea.Quit

	case systemMessageMsg:
		m.messages = append(m.messages, ui.Message{
			Role:      "system",
			Content:   msg.msg,
			Timestamp: time.Now().Format(time.RFC3339),
		})
		m.updateViewport()

	case clearScreenMsg:
		m.messages = make([]ui.Message, 0)
		m.streamingBuffer.Reset()
		m.updateViewport()

	case copyToClipboardMsg:
		text := m.getTextToCopy(msg.copyLast, msg.copyAll)
		if text != "" {
			if err := clipboard.Init(); err == nil {
				clipboard.Write(clipboard.FmtText, []byte(text))
				m.messages = append(m.messages, ui.Message{
					Role:      "system",
					Content:   "Copied to clipboard!",
					Timestamp: time.Now().Format(time.RFC3339),
				})
			} else {
				m.messages = append(m.messages, ui.Message{
					Role:      "system",
					Content:   "Failed to access clipboard",
					Timestamp: time.Now().Format(time.RFC3339),
				})
			}
		} else {
			m.messages = append(m.messages, ui.Message{
				Role:      "system",
				Content:   "Nothing to copy",
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
		m.updateViewport()

	case contextUsageMsg:
		// Update the last assistant message with context token usage
		for i := len(m.messages) - 1; i >= 0; i-- {
			if m.messages[i].Role == "assistant" {
				m.messages[i].ContextTokens = msg.promptTokens
				m.updateViewport()
				break
			}
		}

	case modelReadyMsg:
		m.logger.Debug().Msg("Received modelReadyMsg, transitioning to Idle")
		m.status = ui.StatusIdle
		if msg.loadDuration > 0 {
			m.loadDuration = fmt.Sprintf("Model loaded in %.1fs", msg.loadDuration.Seconds())
		}
		m.updateViewport()

	case modelLoadErrorMsg:
		m.logger.Error().Err(msg.err).Msg("Model load failed")
		m.status = ui.StatusError
		m.loadError = fmt.Sprintf("Failed to load model: %v", msg.err)
		m.updateViewport()

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Update textarea (this processes regular key input)
	var taCmd tea.Cmd
	m.textarea, taCmd = m.textarea.Update(msg)
	cmds = append(cmds, taCmd)

	// Update viewport
	var vpCmd tea.Cmd
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmds = append(cmds, vpCmd)

	return m, tea.Batch(cmds...)
}

// handleSpecialKey handles special key combinations.
// Returns (cmd, true) if the key was handled and should not be passed to textarea.
// Returns (nil, false) if the key should be passed to textarea.
func (m *Model) handleSpecialKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	// Handle tool approval if pending
	if m.pendingApproval != nil {
		switch msg.String() {
		case "y", "Y":
			m.pendingApproval.response <- toolApprovalResponse{approved: true, always: false}
			m.pendingApproval = nil
			m.status = ui.StatusGenerating
			return nil, true
		case "a", "A":
			m.pendingApproval.response <- toolApprovalResponse{approved: true, always: true}
			m.pendingApproval = nil
			m.status = ui.StatusGenerating
			return nil, true
		case "n", "N", "esc":
			m.pendingApproval.response <- toolApprovalResponse{approved: false, always: false}
			m.pendingApproval = nil
			m.status = ui.StatusIdle
			return nil, true
		}
		return nil, true // Block all keys during approval
	}

	// Allow quit commands always
	switch msg.String() {
	case "ctrl+c":
		if m.onInterrupt != nil {
			m.onInterrupt()
		}
		return tea.Quit, true

	case "ctrl+d":
		return tea.Quit, true
	}

	// Block all other input while model is loading
	if m.status == ui.StatusLoading {
		return nil, true
	}

	switch msg.String() {

	case "ctrl+y":
		// Copy last assistant response to clipboard
		return func() tea.Msg {
			return copyToClipboardMsg{copyLast: true}
		}, true

	case "enter":
		// Submit on Enter (use Shift+Enter for newline)
		// Block submission if we're already processing (prevents race conditions with tool calls)
		if !m.isProcessing && strings.TrimSpace(m.textarea.Value()) != "" {
			content := strings.TrimSpace(m.textarea.Value())
			// Add to history
			m.history = append(m.history, content)
			m.historyIndex = -1
			m.savedInput = ""
			m.textarea.Reset()
			return func() tea.Msg {
				return submitMsg{content: content}
			}, true
		}
		return nil, true // Don't pass Enter to textarea

	case "up":
		// Navigate history backwards
		if len(m.history) > 0 {
			if m.historyIndex == -1 {
				// Save current input before navigating
				m.savedInput = m.textarea.Value()
				m.historyIndex = len(m.history) - 1
			} else if m.historyIndex > 0 {
				m.historyIndex--
			}
			m.textarea.SetValue(m.history[m.historyIndex])
			m.textarea.CursorEnd()
		}
		return nil, true

	case "down":
		// Navigate history forwards
		if m.historyIndex >= 0 {
			if m.historyIndex < len(m.history)-1 {
				m.historyIndex++
				m.textarea.SetValue(m.history[m.historyIndex])
			} else {
				// Restore saved input
				m.historyIndex = -1
				m.textarea.SetValue(m.savedInput)
			}
			m.textarea.CursorEnd()
		}
		return nil, true

	case "esc":
		// Clear input and reset history navigation
		m.textarea.Reset()
		m.historyIndex = -1
		m.savedInput = ""
		return nil, true
	}

	// Let textarea handle all other keys
	return nil, false
}

// processMessage processes a user message asynchronously.
func (m *Model) processMessage(content string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := m.handler.HandleMessage(ctx, content)
		return responseMsg{err: err}
	}
}

// getTextToCopy returns text to copy based on the options.
func (m *Model) getTextToCopy(copyLast, copyAll bool) string {
	if copyAll {
		var sb strings.Builder
		for _, msg := range m.messages {
			if msg.Role == "system" && (msg.Content == "Copied to clipboard!" || msg.Content == "Nothing to copy") {
				continue
			}
			sb.WriteString(msg.Role)
			sb.WriteString(": ")
			sb.WriteString(msg.Content)
			sb.WriteString("\n\n")
		}
		return strings.TrimSpace(sb.String())
	}

	if copyLast {
		// Find the last assistant message
		for i := len(m.messages) - 1; i >= 0; i-- {
			if m.messages[i].Role == "assistant" {
				return m.messages[i].Content
			}
		}
	}

	return ""
}

// updateViewport updates the viewport content.
func (m *Model) updateViewport() {
	if !m.ready {
		return
	}

	var content strings.Builder

	for _, msg := range m.messages {
		content.WriteString(m.formatMessage(msg))
		content.WriteString("\n\n")
	}

	// Add streaming content if any
	if m.isStreaming && m.streamingBuffer.Len() > 0 {
		content.WriteString(m.styles.AssistantStyle.Render("Assistant: "))
		content.WriteString(m.streamingBuffer.String())
		content.WriteString(m.styles.CursorStyle.Render("▌"))
		content.WriteString("\n")
	}

	m.viewport.SetContent(content.String())
	m.viewport.GotoBottom()
}

// formatMessage formats a message for display.
func (m *Model) formatMessage(msg ui.Message) string {
	var styledPrefix string

	switch msg.Role {
	case "user":
		styledPrefix = m.styles.UserStyle.Render("You: ")
	case "assistant":
		styledPrefix = m.styles.AssistantStyle.Render("Assistant: ")
	case "system":
		styledPrefix = m.styles.SystemStyle.Render("System: ")
	case "error":
		styledPrefix = m.styles.ErrorStyle.Render("Error: ")
	default:
		styledPrefix = msg.Role + ": "
	}

	content := msg.Content
	if m.cfg.MarkdownEnabled {
		// Render markdown (simplified for now)
		content = msg.Content
	}

	var result string
	if m.cfg.ShowTimestamps && msg.Timestamp != "" {
		result = styledPrefix + content + m.styles.TimestampStyle.Render(" ["+msg.Timestamp+"]")
	} else {
		result = styledPrefix + content
	}

	// Add response stats for assistant messages
	if msg.Role == "assistant" && (msg.ResponseTime > 0 || msg.TokenCount > 0) {
		var stats []string
		if msg.ResponseTime > 0 {
			stats = append(stats, fmt.Sprintf("%.1fs", msg.ResponseTime.Seconds()))
		}
		if msg.TokenCount > 0 {
			stats = append(stats, fmt.Sprintf("%d tokens", msg.TokenCount))
		}
		if msg.ContextTokens > 0 && m.cfg.ContextWindow > 0 {
			stats = append(stats, fmt.Sprintf("ctx: %s/%s",
				formatTokenCount(msg.ContextTokens),
				formatTokenCount(m.cfg.ContextWindow)))
		}
		if len(stats) > 0 {
			result += "\n" + m.styles.HelpStyle.Render("  "+strings.Join(stats, " · "))
		}
	}

	return result
}

// View renders the UI.
func (m *Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	var b strings.Builder

	// Header with model name, context window, and load duration
	header := " smoaicli"
	if m.cfg.ModelName != "" {
		header += " - " + m.cfg.ModelName
	}
	if m.cfg.ContextWindow > 0 {
		header += fmt.Sprintf(" (ctx: %dk)", m.cfg.ContextWindow/1024)
	}
	if m.loadDuration != "" {
		header += " · " + m.loadDuration
	}
	header += " "
	b.WriteString(m.styles.HeaderStyle.Width(m.width).Render(header))
	b.WriteString("\n\n")

	// Messages viewport
	b.WriteString(m.viewport.View())
	b.WriteString("\n\n")

	// Status bar
	b.WriteString(m.renderStatusBar())
	b.WriteString("\n")

	// Input area
	if m.status == ui.StatusLoading {
		b.WriteString(m.styles.HelpStyle.Render("Please wait for the model to load..."))
	} else if m.status == ui.StatusError && m.loadError != "" {
		b.WriteString(m.styles.ErrorStyle.Render(m.loadError))
	} else if m.pendingApproval != nil {
		b.WriteString(m.renderToolApproval())
	} else {
		b.WriteString(m.textarea.View())
	}

	// Help
	b.WriteString("\n")
	if m.status == ui.StatusLoading || (m.status == ui.StatusError && m.loadError != "") {
		b.WriteString(m.styles.HelpStyle.Render("Ctrl+C: quit"))
	} else {
		b.WriteString(m.styles.HelpStyle.Render("Enter: send | /help: commands | Shift+Enter: newline | Ctrl+C: quit | Esc: clear"))
	}

	return b.String()
}

// renderStatusBar renders the status bar.
func (m *Model) renderStatusBar() string {
	var status string

	switch m.status {
	case ui.StatusLoading:
		status = m.spinner.View() + " Model Loading..."
	case ui.StatusIdle:
		// Show "Processing..." if HandleMessage is still running (e.g., during tool execution)
		if m.isProcessing {
			status = m.spinner.View() + " Processing..."
		} else {
			status = "Ready"
		}
	case ui.StatusThinking:
		status = m.spinner.View() + " Thinking..."
	case ui.StatusGenerating:
		status = m.spinner.View() + " Generating..."
	case ui.StatusToolCall:
		status = "Tool approval required"
	case ui.StatusError:
		status = "Error"
	}

	return m.styles.StatusBarStyle.Render(status)
}

// renderToolApproval renders the tool approval prompt.
func (m *Model) renderToolApproval() string {
	if m.pendingApproval == nil {
		return ""
	}

	req := m.pendingApproval.request
	var b strings.Builder

	b.WriteString(m.styles.ToolNameStyle.Render("Tool: " + req.ToolName))
	b.WriteString("\n")
	b.WriteString("Arguments: ")
	b.WriteString(req.Arguments)
	b.WriteString("\n\n")
	b.WriteString(m.styles.HelpStyle.Render("[Y]es | [A]lways | [N]o"))

	return b.String()
}

// SessionSummary returns a summary of the session stats.
func (m *Model) SessionSummary() string {
	if m.sessionTokens == 0 && len(m.sessionResponseTimes) == 0 {
		return ""
	}

	var parts []string

	// Total tokens
	if m.sessionTokens > 0 {
		parts = append(parts, fmt.Sprintf("Tokens: %d", m.sessionTokens))
	}

	// Response time stats
	if len(m.sessionResponseTimes) > 0 {
		var minTime, maxTime, totalTime time.Duration
		minTime = m.sessionResponseTimes[0]
		maxTime = m.sessionResponseTimes[0]

		for _, t := range m.sessionResponseTimes {
			totalTime += t
			if t < minTime {
				minTime = t
			}
			if t > maxTime {
				maxTime = t
			}
		}

		avgTime := totalTime / time.Duration(len(m.sessionResponseTimes))

		if len(m.sessionResponseTimes) == 1 {
			parts = append(parts, fmt.Sprintf("Response time: %.1fs", avgTime.Seconds()))
		} else {
			parts = append(parts, fmt.Sprintf("Response times: min=%.1fs, max=%.1fs, avg=%.1fs",
				minTime.Seconds(), maxTime.Seconds(), avgTime.Seconds()))
		}
	}

	if len(parts) == 0 {
		return ""
	}

	return "\nSession summary: " + strings.Join(parts, " | ")
}

// formatTokenCount formats a token count in human-readable form (e.g., 1234 → "1.2k").
func formatTokenCount(count int) string {
	if count >= 1000 {
		return fmt.Sprintf("%.1fk", float64(count)/1000)
	}
	return fmt.Sprintf("%d", count)
}
