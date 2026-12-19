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

// Build creates the help screen as an overlay on top of the main content.
// While it is open it handles every key itself: the scroll keys move the text
// (for terminals shorter than the box) and any other key calls onClose.
func (h *HelpScreen) Build(mainContent tview.Primitive, onClose func()) *tview.Pages {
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

	// Size the box to its content, so new shortcuts never fall off the bottom,
	// and keep it on screen so short terminals can scroll it.
	centered := &helpBox{
		Box:     tview.NewBox(),
		frame:   frame,
		width:   55,
		height:  helpBoxHeight(content),
		onClose: onClose,
	}

	// Create pages with main content as background and help as overlay
	h.pages = tview.NewPages().
		AddPage("main", mainContent, true, true).
		AddPage("help", centered, true, true)

	h.pages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if isHelpScrollKey(event) {
			return event // handled by the text view
		}
		onClose()
		return nil
	})

	return h.pages
}

// isHelpScrollKey reports whether the key scrolls the help text (tview's
// TextView handles these) instead of closing it.
func isHelpScrollKey(event *tcell.EventKey) bool {
	switch event.Key() {
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyPgUp, tcell.KeyPgDn, tcell.KeyHome, tcell.KeyEnd:
		return true
	case tcell.KeyRune:
		switch event.Rune() {
		case 'j', 'k', 'g', 'G':
			return true
		}
	}
	return false
}

// helpBox centers the help frame on screen at its preferred size, shrunk to
// fit the screen. A fixed-size Flex item would overflow a short terminal
// instead, and the text view, unaware of the clipped rows, could not scroll.
type helpBox struct {
	*tview.Box
	frame         tview.Primitive
	width, height int
	onClose       func()
}

func (b *helpBox) Draw(screen tcell.Screen) {
	x, y, width, height := b.GetRect()
	w, h := min(b.width, width), min(b.height, height)
	b.frame.SetRect(x+(width-w)/2, y+(height-h)/2, w, h)
	b.frame.Draw(screen)
}

func (b *helpBox) Focus(delegate func(p tview.Primitive)) { delegate(b.frame) }

// HasFocus also counts the box itself: tview only passes keys to the root when
// it reports focus, so losing it here would leave the help unable to close.
func (b *helpBox) HasFocus() bool { return b.frame.HasFocus() || b.Box.HasFocus() }

// MouseHandler keeps the mouse inside the help: the wheel scrolls the text and a
// click closes it. Box's default handler moved the focus to the bare Box on a
// click, after which no key reached the help any more.
func (b *helpBox) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
	return b.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
		switch action {
		case tview.MouseScrollUp, tview.MouseScrollDown:
			if handler := b.frame.MouseHandler(); handler != nil {
				handler(action, event, setFocus)
			}
		case tview.MouseLeftClick, tview.MouseRightClick, tview.MouseMiddleClick:
			b.onClose()
		}
		// Consumed either way: nothing reaches the list behind the help
		return true, nil
	})
}

func (b *helpBox) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	return b.WrapInputHandler(func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if handler := b.frame.InputHandler(); handler != nil {
			handler(event, setFocus)
		}
	})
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
	sb.WriteString(h.formatKey("p", "Toggle this OS only"))
	sb.WriteString(h.formatKey("s", "Cycle sort mode"))
	sb.WriteString("\n")

	// Actions section
	sb.WriteString(h.formatSection("ACTIONS"))
	sb.WriteString(h.formatKey("Space", "Select/unselect (bulk i/u/r)"))
	sb.WriteString(h.formatKey("h", "Open homepage"))
	sb.WriteString(h.formatKey("i", "Install selected"))
	sb.WriteString(h.formatKey("u", "Update selected"))
	sb.WriteString(h.formatKey("r", "Remove selected"))
	sb.WriteString(h.formatKey("t", "Pin/unpin (updates skip pinned)"))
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
	fmt.Fprintf(&sb, "[%s]Press any key or click to close (↑/↓ to scroll)[-]", h.getColorTag(h.theme.LegendColor))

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
