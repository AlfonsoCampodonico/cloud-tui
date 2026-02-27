package components

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	errorToastStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ef4444")).
			Bold(true).
			PaddingLeft(1)

	successToastStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#22c55e")).
				Bold(true).
				PaddingLeft(1)
)

// ToastDismissMsg is sent when the toast should disappear.
type ToastDismissMsg struct{}

// Toast displays ephemeral messages.
type Toast struct {
	message string
	isError bool
	visible bool
}

// NewToast creates an empty toast.
func NewToast() Toast {
	return Toast{}
}

// ShowError displays an error toast for 3 seconds.
func (t *Toast) ShowError(msg string) tea.Cmd {
	t.message = msg
	t.isError = true
	t.visible = true
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return ToastDismissMsg{}
	})
}

// ShowSuccess displays a success toast for 3 seconds.
func (t *Toast) ShowSuccess(msg string) tea.Cmd {
	t.message = msg
	t.isError = false
	t.visible = true
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return ToastDismissMsg{}
	})
}

// Dismiss hides the toast.
func (t *Toast) Dismiss() {
	t.visible = false
}

// View renders the toast if visible.
func (t Toast) View() string {
	if !t.visible {
		return ""
	}
	if t.isError {
		return errorToastStyle.Render("Error: " + t.message)
	}
	return successToastStyle.Render(t.message)
}
