package terminal

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
)

// InputKeyMap defines the key bindings for the input component.
type InputKeyMap struct {
	Submit    key.Binding
	NewLine   key.Binding
	Clear     key.Binding
	Quit      key.Binding
	ForceQuit key.Binding
}

// DefaultInputKeyMap returns the default key bindings.
func DefaultInputKeyMap() InputKeyMap {
	return InputKeyMap{
		Submit: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "send"),
		),
		NewLine: key.NewBinding(
			key.WithKeys("shift+enter"),
			key.WithHelp("shift+enter", "new line"),
		),
		Clear: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "clear"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+d"),
			key.WithHelp("ctrl+d", "quit"),
		),
		ForceQuit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "force quit"),
		),
	}
}

// InputModel wraps the textarea.Model with additional functionality.
type InputModel struct {
	textarea.Model
	keyMap InputKeyMap
}

// NewInputModel creates a new input model.
func NewInputModel() InputModel {
	ta := textarea.New()
	ta.Placeholder = "Type your message..."
	ta.Focus()
	ta.CharLimit = 0
	ta.SetWidth(80)
	ta.SetHeight(3)
	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false) // We handle this manually

	return InputModel{
		Model:  ta,
		keyMap: DefaultInputKeyMap(),
	}
}

// Value returns the trimmed input value.
func (m InputModel) Value() string {
	return strings.TrimSpace(m.Model.Value())
}

// Reset clears the input.
func (m *InputModel) Reset() {
	m.Model.Reset()
}

// SetWidth sets the input width.
func (m *InputModel) SetWidth(width int) {
	m.Model.SetWidth(width)
}

// SetHeight sets the input height.
func (m *InputModel) SetHeight(height int) {
	m.Model.SetHeight(height)
}

// InsertNewline inserts a newline at the cursor position.
func (m *InputModel) InsertNewline() {
	m.Model.InsertString("\n")
}
