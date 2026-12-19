package components

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/ui/theme"
)

// The help box used a fixed height, so shortcuts added later (i, u, r, v, e,
// Ctrl+U) fell off the bottom. Draw it on a tall screen and check that the
// last line of the help is visible, in both modes.
func TestHelpShowsEveryLine(t *testing.T) {
	for _, brewfile := range []bool{false, true} {
		h := NewHelpScreen(theme.NewTheme())
		h.SetBrewfileMode(brewfile)

		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatal(err)
		}
		screen.SetSize(120, 60)
		pages := h.Build(tview.NewBox(), func() {})
		pages.SetRect(0, 0, 120, 60)
		pages.Draw(screen)
		screen.Show()

		cells, width, height := screen.GetContents()
		var sb strings.Builder
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if r := cells[y*width+x].Runes; len(r) > 0 {
					sb.WriteRune(r[0])
				}
			}
			sb.WriteByte('\n')
		}
		drawn := sb.String()

		for _, want := range []string{"Update all", "Press any key or click to close"} {
			if !strings.Contains(drawn, want) {
				t.Errorf("brewfile=%v: %q is not visible in the help box", brewfile, want)
			}
		}
		if brewfile && !strings.Contains(drawn, "Remove all") {
			t.Error("brewfile=true: the Brewfile section is cut off")
		}
	}
}

// drawHelp draws pages on a simulation screen and returns the visible text, one
// line per row.
func drawHelp(t *testing.T, pages *tview.Pages, width, height int) string {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(width, height)
	pages.SetRect(0, 0, width, height)
	pages.Draw(screen)
	screen.Show()

	cells, w, h := screen.GetContents()
	var sb strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if r := cells[y*w+x].Runes; len(r) > 0 {
				sb.WriteRune(r[0])
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// On a terminal shorter than the help (macOS Terminal opens at 80×24), the box
// must stay on screen with both borders, and the scroll keys must reveal the
// last lines without closing it. Any other key closes it.
func TestHelpScrollsOnShortTerminal(t *testing.T) {
	closed := 0
	h := NewHelpScreen(theme.NewTheme())
	pages := h.Build(tview.NewBox(), func() { closed++ })

	var setFocus func(p tview.Primitive)
	setFocus = func(p tview.Primitive) { p.Focus(setFocus) }
	setFocus(pages)
	press := func(key tcell.Key, r rune) {
		pages.InputHandler()(tcell.NewEventKey(key, r, tcell.ModNone), setFocus)
	}

	drawn := drawHelp(t, pages, 80, 24)
	// Both border corners (double lines when focused, as in the app)
	if !strings.ContainsAny(drawn, "┌╔") || !strings.ContainsAny(drawn, "└╚") {
		t.Fatalf("the box does not fit on an 80×24 screen:\n%s", drawn)
	}
	if strings.Contains(drawn, "Press any key or click to close") {
		t.Fatalf("setup: the whole help fits on 24 rows, nothing to scroll:\n%s", drawn)
	}

	for i := 0; i < 20; i++ {
		press(tcell.KeyDown, 0)
	}
	press(tcell.KeyRune, 'j')
	if drawn := drawHelp(t, pages, 80, 24); !strings.Contains(drawn, "Press any key or click to close") {
		t.Errorf("scrolling down did not reveal the last line:\n%s", drawn)
	}
	if closed != 0 {
		t.Fatalf("a scroll key closed the help (%d times)", closed)
	}

	press(tcell.KeyRune, 'f')
	if closed != 1 {
		t.Errorf("another key did not close the help: onClose called %d times, want 1", closed)
	}
}
