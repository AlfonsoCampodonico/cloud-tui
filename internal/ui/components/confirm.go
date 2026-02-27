package components

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	dialogStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF2D20")).
			Padding(1, 2).
			Width(50)

	buttonStyle = lipgloss.NewStyle().
			Padding(0, 2)

	activeButtonStyle = buttonStyle.
				Background(lipgloss.Color("#FF2D20")).
				Foreground(lipgloss.Color("#f5f5f6"))

	inactiveButtonStyle = buttonStyle.
				Background(lipgloss.Color("#27272a")).
				Foreground(lipgloss.Color("#71717a"))
)

// ConfirmResult is sent when the user makes a choice.
type ConfirmResult struct {
	Confirmed bool
	Tag       string // identifies which action this confirmation is for
}

// Confirm is a yes/no confirmation dialog.
type Confirm struct {
	Message  string
	Tag      string
	focused  bool // true = Yes, false = No
	active   bool
}

// NewConfirm creates a new confirmation dialog.
func NewConfirm(message, tag string) Confirm {
	return Confirm{
		Message: message,
		Tag:     tag,
		focused: false, // default to No
		active:  true,
	}
}

// Active returns whether the dialog is shown.
func (c Confirm) Active() bool {
	return c.active
}

// Update handles key events.
func (c Confirm) Update(msg tea.Msg) (Confirm, tea.Cmd) {
	if !c.active {
		return c, nil
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left", "right", "h", "l", "tab":
			c.focused = !c.focused
		case "enter":
			c.active = false
			return c, func() tea.Msg {
				return ConfirmResult{Confirmed: c.focused, Tag: c.Tag}
			}
		case "esc":
			c.active = false
			return c, func() tea.Msg {
				return ConfirmResult{Confirmed: false, Tag: c.Tag}
			}
		case "y", "Y":
			c.active = false
			return c, func() tea.Msg {
				return ConfirmResult{Confirmed: true, Tag: c.Tag}
			}
		case "n", "N":
			c.active = false
			return c, func() tea.Msg {
				return ConfirmResult{Confirmed: false, Tag: c.Tag}
			}
		}
	}
	return c, nil
}

// View renders the confirmation dialog.
func (c Confirm) View() string {
	if !c.active {
		return ""
	}

	var yesBtn, noBtn string
	if c.focused {
		yesBtn = activeButtonStyle.Render(" Yes ")
		noBtn = inactiveButtonStyle.Render(" No ")
	} else {
		yesBtn = inactiveButtonStyle.Render(" Yes ")
		noBtn = activeButtonStyle.Render(" No ")
	}

	buttons := lipgloss.JoinHorizontal(lipgloss.Center, yesBtn, "  ", noBtn)
	content := fmt.Sprintf("%s\n\n%s", c.Message, buttons)
	return dialogStyle.Render(content)
}
