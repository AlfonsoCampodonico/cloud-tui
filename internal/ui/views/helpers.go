package views

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// formatTime formats a timestamp string for display.
func formatTime(ts string) string {
	if ts == "" {
		return "-"
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		// Try alternate formats
		t, err = time.Parse("2006-01-02T15:04:05.000000Z", ts)
		if err != nil {
			return ts
		}
	}
	return t.Format("Jan 02 15:04")
}

// truncate shortens a string to maxLen visual characters.
// Uses ANSI-aware truncation so styled strings (e.g. colored status dots) are handled correctly.
func truncate(s string, maxLen int) string {
	if lipgloss.Width(s) <= maxLen {
		return s
	}
	return ansi.Truncate(s, maxLen-1, "…")
}

// shortHash returns first 7 characters of a hash.
func shortHash(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}

// firstLine returns the first line of a multi-line string.
func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return s[:idx]
	}
	return s
}

// dash returns "-" for empty strings, otherwise the original value.
func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// statusDot returns a colored bullet for the given status (k9s style).
// Use in non-table contexts (e.g. dashboard cards) where ANSI styling is safe.
func statusDot(status string) string {
	return lipgloss.NewStyle().Foreground(statusColor(status)).Render("*")
}

// plainStatusDot returns a plain "*" for use in table cells.
// Bubbles table cannot handle ANSI-styled content in cells — it breaks column alignment.
func plainStatusDot(status string) string {
	return "*"
}

// statusColor returns the color for a given status string.
func statusColor(status string) lipgloss.Color {
	switch status {
	case "running", "succeeded", "active", "available":
		return lipgloss.Color("#22c55e")
	case "deploying", "building":
		return lipgloss.Color("#a78bfa")
	case "pending", "provisioning":
		return lipgloss.Color("#eab308")
	case "failed":
		return lipgloss.Color("#ef4444")
	case "stopped", "hibernating", "cancelled", "deleting":
		return lipgloss.Color("#71717a")
	default:
		return lipgloss.Color("#71717a")
	}
}
