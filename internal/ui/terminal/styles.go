package terminal

import (
	"github.com/charmbracelet/lipgloss"
)

// Styles holds all the UI styles.
type Styles struct {
	// Message styles
	UserStyle      lipgloss.Style
	AssistantStyle lipgloss.Style
	SystemStyle    lipgloss.Style
	ErrorStyle     lipgloss.Style
	TimestampStyle lipgloss.Style

	// UI component styles
	HeaderStyle    lipgloss.Style
	StatusBarStyle lipgloss.Style
	HelpStyle      lipgloss.Style
	CursorStyle    lipgloss.Style

	// Tool styles
	ToolNameStyle lipgloss.Style
	ToolArgsStyle lipgloss.Style

	// Input styles
	InputStyle       lipgloss.Style
	PlaceholderStyle lipgloss.Style
}

// NewStyles creates a new Styles instance for the given theme.
func NewStyles(theme string) *Styles {
	switch theme {
	case "dark":
		return newDarkStyles()
	case "light":
		return newLightStyles()
	default:
		return newDefaultStyles()
	}
}

func newDefaultStyles() *Styles {
	return &Styles{
		UserStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true),

		AssistantStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true),

		SystemStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true),

		ErrorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true),

		TimestampStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Faint(true),

		HeaderStyle: lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Bold(true).
			Padding(0, 1),

		StatusBarStyle: lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1),

		HelpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Faint(true),

		CursorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Blink(true),

		ToolNameStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true),

		ToolArgsStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),

		InputStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1),

		PlaceholderStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")),
	}
}

func newDarkStyles() *Styles {
	s := newDefaultStyles()
	// Adjust for dark theme
	s.HeaderStyle = s.HeaderStyle.
		Background(lipgloss.Color("235")).
		Foreground(lipgloss.Color("252"))
	return s
}

func newLightStyles() *Styles {
	return &Styles{
		UserStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("27")).
			Bold(true),

		AssistantStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("92")).
			Bold(true),

		SystemStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")).
			Italic(true),

		ErrorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("160")).
			Bold(true),

		TimestampStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")).
			Faint(true),

		HeaderStyle: lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("255")).
			Bold(true).
			Padding(0, 1),

		StatusBarStyle: lipgloss.NewStyle().
			Background(lipgloss.Color("254")).
			Foreground(lipgloss.Color("236")).
			Padding(0, 1),

		HelpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")).
			Faint(true),

		CursorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("92")).
			Blink(true),

		ToolNameStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("166")).
			Bold(true),

		ToolArgsStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")),

		InputStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1),

		PlaceholderStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("242")),
	}
}
