package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	// k9s-style key hint: <key> action
	hintKeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF2D20")).
			Bold(true)

	hintDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#a1a1aa"))

	hintSepStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3f3f46"))

	statusBarBorder = lipgloss.NewStyle().
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#27272a")).
			PaddingLeft(1).
			PaddingTop(0).
			MarginTop(1).
			Foreground(lipgloss.Color("#a1a1aa"))
)

// KeyHint represents a keybinding hint shown in the status bar.
type KeyHint struct {
	Key  string
	Desc string
}

// StatusBar renders the bottom bar with keybinding hints.
type StatusBar struct {
	Width int
}

// NewStatusBar creates a new StatusBar.
func NewStatusBar() StatusBar {
	return StatusBar{}
}

// SetWidth updates the status bar width.
func (s *StatusBar) SetWidth(w int) {
	s.Width = w
}

// View renders the status bar with k9s-style key hints: <key> desc
func (s StatusBar) View(hints []KeyHint) string {
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = hintKeyStyle.Render("<"+h.Key+">") + " " + hintDescStyle.Render(h.Desc)
	}
	sep := hintSepStyle.Render(" │ ")
	content := strings.Join(parts, sep)
	return statusBarBorder.Width(s.Width).Render(content)
}
