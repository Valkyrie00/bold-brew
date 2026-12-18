package components

import (
	"bbrew/internal/models"
	"bbrew/internal/ui/theme"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// Bright yellow (SGR 93) is unreadable on light terminal backgrounds, so the UI
// uses ANSI yellow (ColorOlive, SGR 33), which terminal themes adapt.
func TestThemeWarningColorIsANSIYellow(t *testing.T) {
	if got := theme.NewTheme().WarningColor; got != tcell.ColorOlive {
		t.Fatalf("WarningColor = %v, want olive (ANSI yellow)", got)
	}
}

// The help screen must pass palette colors through as names, not as fixed RGB
// values, so the terminal theme picks the shade.
func TestHelpColorTagsKeepPaletteColors(t *testing.T) {
	th := theme.NewTheme()
	h := NewHelpScreen(th)
	for _, c := range []tcell.Color{th.WarningColor, th.SuccessColor, th.ErrorColor, th.LegendColor, tcell.ColorDefault} {
		tag := h.getColorTag(c)
		if strings.HasPrefix(tag, "#") {
			t.Errorf("getColorTag(%v) = %q, want a palette name", c, tag)
		}
		if back := tcell.GetColor(tag); back != c {
			t.Errorf("getColorTag(%v) = %q, which tview reads back as %v", c, tag, back)
		}
	}
}

func TestDetailsUseNoBrightYellowOrWhite(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{
		Name:       "pkg",
		Type:       models.PackageTypeFormula,
		Deprecated: true,
		Formula:    &models.Formula{Name: "pkg"},
	}, []models.Vulnerability{{ID: "CVE-1", Severity: "LOW"}, {ID: "CVE-2", Severity: "UNKNOWN"}})

	text := d.View().GetText(false)
	for _, tag := range []string{"[yellow", "[white"} {
		if strings.Contains(text, tag) {
			t.Errorf("details text contains %s tag:\n%s", tag, text)
		}
	}
}

func TestActiveLegendEntryUsesANSIYellow(t *testing.T) {
	got := NewLegend(theme.NewTheme()).GetFormattedLabel("f", "Installed", true)
	if !strings.HasPrefix(got, "[olive::b]") {
		t.Fatalf("active legend label = %q, want an [olive::b] tag", got)
	}
}
