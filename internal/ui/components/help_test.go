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
		pages := h.Build(tview.NewBox())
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

		for _, want := range []string{"Update all", "Press any key to close"} {
			if !strings.Contains(drawn, want) {
				t.Errorf("brewfile=%v: %q is not visible in the help box", brewfile, want)
			}
		}
		if brewfile && !strings.Contains(drawn, "Remove all") {
			t.Error("brewfile=true: the Brewfile section is cut off")
		}
	}
}
