package components

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// CellStyleFunc is called for each data cell to determine its style.
// row is the data row index (0-based), col is the column index.
// value is the cell content string.
type CellStyleFunc func(row, col int, value string) lipgloss.Style

// StyledTable is an interactive table component backed by lipgloss/table.
// It supports per-cell styling via CellStyleFunc, cursor navigation, and scrolling.
type StyledTable struct {
	headers       []string
	rows          [][]string
	widths        []int
	cursor        int
	offset        int
	height        int // visible data rows
	width         int
	focused       bool
	CellStyleFunc CellStyleFunc

	headerStyle   lipgloss.Style
	selectedStyle lipgloss.Style
	borderStyle   lipgloss.Style
}

// NewStyledTable creates a new StyledTable with the given headers and column widths.
func NewStyledTable(headers []string, widths []int) *StyledTable {
	return &StyledTable{
		headers: headers,
		widths:  widths,
		focused: true,
		height:  10,
		headerStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#a1a1aa")).
			Padding(0, 1),
		selectedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f5f5f6")).
			Background(lipgloss.Color("#27272a")).
			Bold(true),
		borderStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#27272a")),
	}
}

// SetRows replaces the table data.
func (t *StyledTable) SetRows(rows [][]string) {
	t.rows = rows
	if t.cursor >= len(rows) {
		t.cursor = max(0, len(rows)-1)
	}
	t.clampOffset()
}

// SetSize sets the visible area.
func (t *StyledTable) SetSize(width, height int) {
	t.width = width
	// height is the total view height; subtract 4 for borders + header + header separator
	t.height = height - 4
	if t.height < 1 {
		t.height = 1
	}
	t.clampOffset()
}

// Cursor returns the current cursor index.
func (t *StyledTable) Cursor() int {
	return t.cursor
}

// SetCursor sets the cursor position.
func (t *StyledTable) SetCursor(idx int) {
	if idx >= 0 && idx < len(t.rows) {
		t.cursor = idx
		t.clampOffset()
	}
}

// Focused returns whether the table is focused.
func (t *StyledTable) Focused() bool {
	return t.focused
}

// SetFocused sets focus state.
func (t *StyledTable) SetFocused(f bool) {
	t.focused = f
}

// Update handles keyboard input for navigation.
func (t *StyledTable) Update(msg tea.Msg) (*StyledTable, tea.Cmd) {
	if !t.focused || len(t.rows) == 0 {
		return t, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if t.cursor > 0 {
				t.cursor--
			}
		case "down", "j":
			if t.cursor < len(t.rows)-1 {
				t.cursor++
			}
		case "pgup":
			t.cursor -= t.height
			if t.cursor < 0 {
				t.cursor = 0
			}
		case "pgdown":
			t.cursor += t.height
			if t.cursor >= len(t.rows) {
				t.cursor = len(t.rows) - 1
			}
		case "home", "g":
			t.cursor = 0
		case "end", "G":
			t.cursor = len(t.rows) - 1
		}
		t.clampOffset()
	}

	return t, nil
}

// View renders the table.
func (t *StyledTable) View() string {
	if len(t.rows) == 0 {
		return ""
	}

	visibleCount := t.height
	if visibleCount > len(t.rows) {
		visibleCount = len(t.rows)
	}

	end := t.offset + visibleCount
	if end > len(t.rows) {
		end = len(t.rows)
	}
	visible := t.rows[t.offset:end]

	cursorInView := t.cursor - t.offset

	lt := table.New().
		Headers(t.headers...).
		Rows(visible...).
		Border(lipgloss.NormalBorder()).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(false).
		BorderRight(false).
		BorderHeader(true).
		BorderColumn(false).
		BorderStyle(t.borderStyle).
		StyleFunc(func(row, col int) lipgloss.Style {
			// Header row
			if row == table.HeaderRow {
				return t.headerStyle
			}

			baseStyle := lipgloss.NewStyle().Padding(0, 1)

			// Apply cell style from callback
			if t.CellStyleFunc != nil {
				actualRow := row + t.offset
				if actualRow < len(t.rows) && col < len(t.rows[actualRow]) {
					baseStyle = t.CellStyleFunc(actualRow, col, t.rows[actualRow][col])
					if baseStyle.GetPaddingLeft() == 0 && baseStyle.GetPaddingRight() == 0 {
						baseStyle = baseStyle.Padding(0, 1)
					}
				}
			}

			// Highlight selected row
			if t.focused && row == cursorInView {
				baseStyle = baseStyle.
					Foreground(t.selectedStyle.GetForeground()).
					Background(t.selectedStyle.GetBackground()).
					Bold(true)
			}

			return baseStyle
		})

	if t.width > 0 {
		lt = lt.Width(t.width)
	}

	return lt.Render()
}

func (t *StyledTable) clampOffset() {
	if len(t.rows) == 0 {
		t.offset = 0
		return
	}
	// Ensure cursor is visible
	if t.cursor < t.offset {
		t.offset = t.cursor
	}
	if t.cursor >= t.offset+t.height {
		t.offset = t.cursor - t.height + 1
	}
	if t.offset < 0 {
		t.offset = 0
	}
	maxOffset := len(t.rows) - t.height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if t.offset > maxOffset {
		t.offset = maxOffset
	}
}
