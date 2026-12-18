package components

import (
	"bbrew/internal/ui/theme"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// HelpScreen displays a modal overlay with all keyboard shortcuts
type HelpScreen struct {
	pages      *tview.Pages
	theme      *theme.Theme
	isBrewfile bool
}

// NewHelpScreen creates a new help screen component
func NewHelpScreen(theme *theme.Theme) *HelpScreen {
	return &HelpScreen{
		pages: tview.NewPages(),
		theme: theme,
	}
}

// View returns the help screen pages (for overlay functionality)
func (h *HelpScreen) View() *tview.Pages {
	return h.pages
}

// SetBrewfileMode sets whether Brewfile-specific commands should be shown
func (h *HelpScreen) SetBrewfileMode(enabled bool) {
	h.isBrewfile = enabled
}

// Build creates the help screen as an overlay on top of the main content
func (h *HelpScreen) Build(mainContent tview.Primitive) *tview.Pages {
	content := h.buildHelpContent()

	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetText(content).
		SetTextAlign(tview.AlignLeft)

	textView.SetBackgroundColor(h.theme.ModalBgColor)
	textView.SetTextColor(h.theme.DefaultTextColor)

	// Create a frame around the text
	frame := tview.NewFrame(textView).
		SetBorders(1, 1, 1, 1, 2, 2)
	frame.SetBackgroundColor(h.theme.ModalBgColor)
	frame.SetBorderColor(h.theme.BorderColor)
	frame.SetBorder(true).
		SetTitle(" Help ").
		SetTitleAlign(tview.AlignCenter)

	// Size the box to its content, so new shortcuts never fall off the bottom.
	boxHeight := helpBoxHeight(content)
	boxWidth := 55

	// Center the frame in a flex layout
	centered := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(frame, boxHeight, 0, true).
			AddItem(nil, 0, 1, false),
			boxWidth, 0, true).
		AddItem(nil, 0, 1, false)

	// Create pages with main content as background and help as overlay
	h.pages = tview.NewPages().
		AddPage("main", mainContent, true, true).
		AddPage("help", centered, true, true)

	return h.pages
}

// helpFrameRows is the space the frame takes around the text: the border
// (top and bottom) plus the one-row padding set by SetBorders.
const helpFrameRows = 4

// helpBoxHeight returns the box height that shows every line of content.
func helpBoxHeight(content string) int {
	return strings.Count(content, "\n") + 1 + helpFrameRows
}

// buildHelpContent generates the formatted help text
func (h *HelpScreen) buildHelpContent() string {
	var sb strings.Builder

	// Navigation section
	sb.WriteString(h.formatSection("NAVIGATION"))
	sb.WriteString(h.formatKey("↑/↓, j/k", "Navigate list"))
	sb.WriteString(h.formatKey("/", "Focus search"))
	sb.WriteString(h.formatKey("Esc", "Back / clear selection"))
	sb.WriteString(h.formatKey("q", "Quit"))
	sb.WriteString("\n")

	// Filters section
	sb.WriteString(h.formatSection("FILTERS"))
	sb.WriteString(h.formatKey("f", "Toggle installed"))
	sb.WriteString(h.formatKey("o", "Toggle outdated"))
	sb.WriteString(h.formatKey("l", "Toggle leaves"))
	sb.WriteString(h.formatKey("c", "Toggle casks"))
	sb.WriteString(h.formatKey("F", "Toggle formulae"))
	sb.WriteString(h.formatKey("P", "Toggle Flatpaks (Linux)"))
	sb.WriteString(h.formatKey("s", "Cycle sort mode"))
	sb.WriteString(h.formatKey("p", "Toggle this OS only"))
	sb.WriteString("\n")

	// Actions section
	sb.WriteString(h.formatSection("ACTIONS"))
	sb.WriteString(h.formatKey("Space", "Select/unselect (bulk i/u/r)"))
	sb.WriteString(h.formatKey("h", "Open homepage"))
	sb.WriteString(h.formatKey("i", "Install selected"))
	sb.WriteString(h.formatKey("u", "Update selected"))
	sb.WriteString(h.formatKey("r", "Remove selected"))
	sb.WriteString(h.formatKey("v", "Vulnerability scan"))
	sb.WriteString(h.formatKey("e", "Export Brewfile"))
	sb.WriteString(h.formatKey("Ctrl+U", "Update all"))

	// Brewfile section (only if in Brewfile mode)
	if h.isBrewfile {
		sb.WriteString("\n")
		sb.WriteString(h.formatSection("BREWFILE"))
		sb.WriteString(h.formatKey("Ctrl+A", "Install all"))
		sb.WriteString(h.formatKey("Ctrl+R", "Remove all"))
	}

	sb.WriteString("\n")
	fmt.Fprintf(&sb, "[%s]Press any key to close[-]", h.getColorTag(h.theme.LegendColor))

	return sb.String()
}

// formatSection formats a section header
func (h *HelpScreen) formatSection(title string) string {
	return fmt.Sprintf("[%s::b]%s[-:-:-]\n", h.getColorTag(h.theme.SuccessColor), title)
}

// formatKey formats a key-description pair
func (h *HelpScreen) formatKey(key, description string) string {
	return fmt.Sprintf("  [%s]%-12s[-] %s\n", h.getColorTag(h.theme.WarningColor), key, description)
}

// getColorTag converts a tcell.Color to a tview color tag.
// Palette colors keep their name (for example "olive") so the terminal theme
// decides the shade; a hex tag would force a fixed RGB value, and ColorDefault
// has no hex value at all.
func (h *HelpScreen) getColorTag(color tcell.Color) string {
	return color.String()
}
