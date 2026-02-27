package ui

import "github.com/charmbracelet/lipgloss"

// Laravel Cloud design tokens adapted for terminal.
var (
	// Brand
	BrandRed = lipgloss.Color("#FF2D20")

	// Text hierarchy
	TextPrimary   = lipgloss.Color("#f5f5f6")
	TextSecondary = lipgloss.Color("#a1a1aa")
	TextTertiary  = lipgloss.Color("#71717a")
	TextMuted     = lipgloss.Color("#52525b")

	// Backgrounds
	BgSurface       = lipgloss.Color("#141417")
	BgSurfaceRaised = lipgloss.Color("#1a1a1f")
	BgOverlay       = lipgloss.Color("#1e1e24")

	// Borders
	BorderDefault = lipgloss.Color("#27272a")
	BorderSubtle  = lipgloss.Color("#1f1f23")
	BorderStrong  = lipgloss.Color("#3f3f46")

	// Status colors (from Laravel Cloud design guidelines)
	ColorRunning     = lipgloss.Color("#22c55e")
	ColorDeploying   = lipgloss.Color("#a78bfa")
	ColorFailed      = lipgloss.Color("#ef4444")
	ColorStopped     = lipgloss.Color("#71717a")
	ColorHibernating = lipgloss.Color("#71717a")
	ColorPending     = lipgloss.Color("#eab308")
	ColorSucceeded   = lipgloss.Color("#22c55e")
	ColorCancelled   = lipgloss.Color("#71717a")
	ColorInfo        = lipgloss.Color("#3b82f6")
	ColorWarning     = lipgloss.Color("#eab308")

	// UI chrome
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(TextPrimary)

	BreadcrumbStyle = lipgloss.NewStyle().
			Foreground(TextTertiary)

	BreadcrumbSep = lipgloss.NewStyle().
			Foreground(TextMuted)

	StatusBarStyle = lipgloss.NewStyle().
			Foreground(TextSecondary).
			PaddingLeft(1)

	KeyHintStyle = lipgloss.NewStyle().
			Foreground(TextTertiary)

	KeyStyle = lipgloss.NewStyle().
			Foreground(BrandRed).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorFailed).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorRunning).
			Bold(true)

	// Table styles
	TableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(TextSecondary).
				BorderBottom(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(BorderDefault)

	SelectedRowStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("#27272a")).
				Foreground(TextPrimary).
				Bold(true)
)

// StatusStyle returns a styled string for the given status.
func StatusStyle(status string) string {
	var color lipgloss.Color
	switch status {
	case "running", "succeeded", "active":
		color = ColorRunning
	case "deploying", "building":
		color = ColorDeploying
	case "pending", "provisioning":
		color = ColorPending
	case "failed":
		color = ColorFailed
	case "stopped":
		color = ColorStopped
	case "hibernating":
		color = ColorHibernating
	case "cancelled":
		color = ColorCancelled
	default:
		color = TextTertiary
	}
	return lipgloss.NewStyle().Foreground(color).Render(status)
}

// TableStyles returns configured table styles using design tokens.
func TableStyles() (headerStyle lipgloss.Style, selectedStyle lipgloss.Style) {
	headerStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(BorderDefault).
		BorderBottom(true).
		Bold(true).
		Foreground(TextSecondary)
	selectedStyle = lipgloss.NewStyle().
		Foreground(TextPrimary).
		Background(lipgloss.Color("#27272a")).
		Bold(true)
	return
}

// SpinnerStyle returns the brand-colored spinner style.
var SpinnerStyle = lipgloss.NewStyle().Foreground(BrandRed)

// DetailKeyStyle is used for detail view labels.
var DetailKeyStyle = lipgloss.NewStyle().
	Foreground(BrandRed).
	Bold(true).
	Width(18).
	Align(lipgloss.Right).
	PaddingRight(2)

// DetailValueStyle is used for detail view values.
var DetailValueStyle = lipgloss.NewStyle().
	Foreground(TextPrimary)

// StatusDot returns a colored bullet for the given status (k9s style).
func StatusDot(status string) string {
	var color lipgloss.Color
	switch status {
	case "running", "succeeded", "active":
		color = ColorRunning
	case "deploying", "building":
		color = ColorDeploying
	case "pending", "provisioning":
		color = ColorPending
	case "failed":
		color = ColorFailed
	case "stopped":
		color = ColorStopped
	case "hibernating":
		color = ColorHibernating
	case "cancelled":
		color = ColorCancelled
	default:
		color = TextTertiary
	}
	return lipgloss.NewStyle().Foreground(color).Render("●")
}
