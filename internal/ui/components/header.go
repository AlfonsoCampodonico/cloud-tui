package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Breadcrumb trail
	crumbStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#a1a1aa"))

	crumbActiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#f5f5f6")).
				Bold(true)

	crumbSepStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#52525b"))

	borderColor = lipgloss.Color("#27272a")

	brandStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF2D20"))

	dotStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF2D20"))
)

// Header renders the top bar with brand title and breadcrumbs.
type Header struct {
	Width int
}

// NewHeader creates a new Header component.
func NewHeader() Header {
	return Header{}
}

// SetWidth updates the header width.
func (h *Header) SetWidth(w int) {
	h.Width = w
}

// ASCII art logo lines (figlet "standard" style)
var logoLines = []string{
	` _                           _    ____ _                 _ `,
	`| |    __ _ _ __ __ ___   _____| |  / ___| | ___  _   _  __| |`,
	`| |   / _' | '__/ _' \ \ / / _ \ | | |   | |/ _ \| | | |/ _' |`,
	`| |__| (_| | | | (_| |\ V /  __/ | | |___| | (_) | |_| | (_| |`,
	`|_____\__,_|_|  \__,_| \_/ \___|_|  \____|_|\___/ \__,_|\__,_|`,
}

var logoStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#FF2D20"))

// View renders the header with brand and breadcrumbs.
func (h Header) View(crumbs []string) string {
	w := h.Width
	if w < 40 {
		w = 40
	}

	// Render ASCII logo right-aligned, line by line
	var logoRendered []string
	for _, line := range logoLines {
		styled := logoStyle.Render(line)
		pad := w - lipgloss.Width(styled)
		if pad < 0 {
			pad = 0
		}
		logoRendered = append(logoRendered, strings.Repeat(" ", pad)+styled)
	}
	logo := strings.Join(logoRendered, "\n")

	// Breadcrumb trail
	var trail string
	if len(crumbs) > 0 {
		parts := make([]string, len(crumbs))
		for i, c := range crumbs {
			if i == len(crumbs)-1 {
				parts[i] = crumbActiveStyle.Render(c)
			} else {
				parts[i] = crumbStyle.Render(c)
			}
		}
		sep := crumbSepStyle.Render(" > ")
		trail = strings.Join(parts, sep)
	}

	crumbLine := "  " + trail

	// Build a plain horizontal rule
	rule := lipgloss.NewStyle().
		Foreground(borderColor).
		Render(strings.Repeat("─", w))

	return logo + "\n" + crumbLine + "\n" + rule
}

// ViewWithContext renders the header with additional context key-values.
func (h Header) ViewWithContext(crumbs []string, context map[string]string) string {
	return h.View(crumbs)
}
