package components

import (
	"bbrew/internal/models"
	"bbrew/internal/ui/theme"
	"slices"
	"strings"
	"testing"
)

func TestDetailsShowVulnerabilitySeverity(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Formula: &models.Formula{Name: "pkg"}},
		[]models.Vulnerability{
			{ID: "CVE-2026-0001", Severity: "CRITICAL"},
			{ID: "CVE-2026-0002", Severity: "HIGH"},
			{ID: "CVE-2026-0003", Severity: "MEDIUM"},
			{ID: "GHSA-xxxx", Severity: "LOW"},
		})

	shown := d.View().GetText(true) // text as rendered, without color tags
	for _, want := range []string{"[CRITICAL] CVE-2026-0001", "[HIGH] CVE-2026-0002", "[MEDIUM] CVE-2026-0003", "[LOW] GHSA-xxxx"} {
		if !strings.Contains(shown, want) {
			t.Errorf("details do not show %q:\n%s", want, shown)
		}
	}
}

func TestDetailsSortVulnerabilitiesBySeverity(t *testing.T) {
	vulns := []models.Vulnerability{
		{ID: "low-1", Severity: "LOW"},
		{ID: "unknown-1", Severity: ""},
		{ID: "critical-1", Severity: "CRITICAL"},
		{ID: "medium-1", Severity: "MEDIUM"},
		{ID: "high-1", Severity: "HIGH"},
		{ID: "moderate-1", Severity: "MODERATE"},
		{ID: "critical-2", Severity: "critical"},
	}
	original := slices.Clone(vulns)

	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Formula: &models.Formula{Name: "pkg"}}, vulns)
	shown := d.View().GetText(true)

	want := []string{"critical-1", "critical-2", "high-1", "medium-1", "moderate-1", "low-1", "unknown-1"}
	last := -1
	for _, id := range want {
		i := strings.Index(shown, id)
		if i < last {
			t.Fatalf("%s is out of order, want %v:\n%s", id, want, shown)
		}
		last = i
	}

	if !slices.Equal(vulns, original) {
		t.Error("SetContent reordered the caller's slice, which is shared with the vulns cache")
	}
}

func TestDetailsEscapeVulnerabilityText(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Formula: &models.Formula{Name: "pkg"}},
		[]models.Vulnerability{{ID: "CVE-2026-0001", Severity: "HIGH", Summary: "Overflow in [parser] when [red]reading"}})

	shown := d.View().GetText(true)
	if !strings.Contains(shown, "Overflow in [parser] when [red]reading") {
		t.Errorf("summary brackets were dropped:\n%s", shown)
	}
}

// Text from Homebrew, Flathub, mas or taps is shown as typed, not read as tags.
func TestDetailsEscapeExternalText(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{
		Name: "org.example.App", DisplayName: "App [beta]", Type: models.PackageTypeFlatpak,
		Description: "Desc [red]x [::b]y", Homepage: "https://example.com/[path]",
	}, nil)

	shown := d.View().GetText(true)
	for _, want := range []string{"App [beta]", "Desc [red]x [::b]y", "https://example.com/[path]"} {
		if !strings.Contains(shown, want) {
			t.Errorf("details do not show %q:\n%s", want, shown)
		}
	}
}

// The replacement comes from *_replacement_formula / *_replacement_cask, and the
// migration hint only appears when there is one.
func TestDetailsShowReplacement(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "aftman", Type: models.PackageTypeFormula, Deprecated: true,
		Formula: &models.Formula{Name: "aftman", Deprecated: true, DeprecationReplacementFormula: "mise"}}, nil)
	if shown := d.View().GetText(true); !strings.Contains(shown, "Replacement: mise") || !strings.Contains(shown, "Consider migrating") {
		t.Errorf("formula replacement missing:\n%s", shown)
	}

	d.SetContent(&models.Package{Name: "affinity-designer", Type: models.PackageTypeCask, Disabled: true,
		Cask: &models.Cask{Token: "affinity-designer", Disabled: true, DisableReplacementCask: "affinity"}}, nil)
	if shown := d.View().GetText(true); !strings.Contains(shown, "Replacement: affinity (cask)") {
		t.Errorf("cask replacement missing:\n%s", shown)
	}

	d.SetContent(&models.Package{Name: "old", Type: models.PackageTypeFormula, Deprecated: true,
		Formula: &models.Formula{Name: "old", Deprecated: true}}, nil)
	if shown := d.View().GetText(true); strings.Contains(shown, "Consider migrating") {
		t.Errorf("migration hint shown without a replacement:\n%s", shown)
	}
}

// Installed details describe the linked keg, not the oldest one kept around.
func TestDetailsInstallationUsesLinkedKeg(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "ffmpeg", Type: models.PackageTypeFormula, LocallyInstalled: true,
		Formula: &models.Formula{Name: "ffmpeg", LinkedKeg: "9.1_1", Installed: []models.Installed{
			{Version: "8.1", InstalledOnRequest: false},
			{Version: "9.1_1", InstalledOnRequest: true},
		}}}, nil)

	shown := d.View().GetText(true)
	for _, want := range []string{"Installed version: 9.1_1", "Installed on request: Yes", "Installed as dependency: No"} {
		if !strings.Contains(shown, want) {
			t.Errorf("details do not show %q:\n%s", want, shown)
		}
	}
}

// [-] only resets the color, so bold leaked into the rest of the panel, and
// [dim] is not a tview tag.
func TestDetailsStylesDoNotLeak(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Deprecated: true,
		Formula: &models.Formula{Name: "pkg", Deprecated: true}}, []models.Vulnerability{{ID: "CVE-1", Severity: "CRITICAL"}})

	raw := d.View().GetText(false)
	if strings.Contains(raw, "[dim]") {
		t.Error("details use the invalid [dim] tag")
	}
	if strings.Contains(raw, "[-]") {
		t.Error("details close a style with [-], which keeps bold on")
	}
}

// The output panel shows brew output and the [SKIP]/[ERROR] labels as typed.
func TestOutputShowsBracketLabels(t *testing.T) {
	o := NewOutput(theme.NewTheme())
	_, _ = o.View().Write([]byte("[SKIP] foo (already installed)\n[ERROR] bar"))
	if shown := o.View().GetText(true); !strings.Contains(shown, "[SKIP] foo") || !strings.Contains(shown, "[ERROR] bar") {
		t.Errorf("output panel = %q", shown)
	}
}

func TestNotifierShowsBracketsAsText(t *testing.T) {
	n := NewNotifier(theme.NewTheme())
	n.ShowError("Failed to install App [beta]")
	if shown := strings.TrimSpace(n.View().GetText(true)); shown != "Failed to install App [beta]" {
		t.Errorf("notifier = %q", shown)
	}
}

// The active legend entry is bold: closing it with [-] kept the entries after it bold.
func TestActiveLegendEntryResetsBold(t *testing.T) {
	got := NewLegend(theme.NewTheme()).GetFormattedLabel("f", "Installed", true)
	if !strings.HasSuffix(got, "[-::-]") {
		t.Errorf("active legend label = %q, want it to end with [-::-]", got)
	}
}
