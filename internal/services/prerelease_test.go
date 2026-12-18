package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

func newKeyTestService(t *testing.T, packages []models.Package) (*InputService, *AppService) {
	t.Helper()
	layout := ui.NewLayout(theme.NewTheme())
	filtered := append([]models.Package(nil), packages...)
	app := &AppService{app: tview.NewApplication(), layout: layout, packages: &packages, filteredPackages: &filtered, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)
	app.search("", true)
	return s, app
}

func pressKey(s *InputService, key tcell.Key, r rune) *tcell.EventKey {
	return s.HandleKeyEventInput(tcell.NewEventKey(key, r, tcell.ModNone))
}

func notifierText(app *AppService) string {
	return strings.TrimSpace(app.layout.GetNotifier().View().GetText(true))
}

// With a confirmation open, q used to quit the app and i/r stacked another
// dialog. Only Esc (cancel) and the dialog's own keys apply now.
func TestShortcutsDoNotRunWhileAConfirmationIsOpen(t *testing.T) {
	s, app := newKeyTestService(t, []models.Package{{Name: "wget", Type: models.PackageTypeFormula}})

	pressKey(s, tcell.KeyRune, 'i') // opens the install confirmation
	if !s.modalOpen {
		t.Fatal("setup: i did not open a confirmation")
	}
	for _, r := range []rune{'q', 'f', 'i', 's'} {
		if pressKey(s, tcell.KeyRune, r) == nil {
			t.Errorf("%q ran a shortcut behind the confirmation", r)
		}
	}
	if app.activeFilter != FilterNone || app.activeSort != models.SortNone {
		t.Errorf("shortcuts ran behind the confirmation: filter=%v sort=%v", app.activeFilter, app.activeSort)
	}

	if pressKey(s, tcell.KeyEsc, 0) != nil || s.modalOpen {
		t.Error("Esc did not cancel the confirmation")
	}
	pressKey(s, tcell.KeyRune, 'f')
	if app.activeFilter != FilterInstalled {
		t.Error("shortcuts do not work again after the confirmation is closed")
	}
}

// brew vulns scans formulae only; a cask used to fail with "no JSON output".
func TestVulnScanIsFormulaOnly(t *testing.T) {
	s, app := newKeyTestService(t, []models.Package{{Name: "firefox", Type: models.PackageTypeCask, LocallyInstalled: true}})
	avail := true
	app.vulnsService.(*VulnsService).available = &avail

	pressKey(s, tcell.KeyRune, 'v')
	if got := notifierText(app); got != "Vulnerability scan is only available for Homebrew formulae" {
		t.Errorf("notifier = %q", got)
	}
}

// u on a Mac App Store app used to report "Updated" without running anything.
func TestUpdateOnMasAppExplainsInsteadOfFakingSuccess(t *testing.T) {
	s, app := newKeyTestService(t, []models.Package{{Name: "497799835", DisplayName: "Xcode", Type: models.PackageTypeMas, LocallyInstalled: true}})

	pressKey(s, tcell.KeyRune, 'u')
	if s.modalOpen {
		t.Error("u on a Mac App Store app opened a confirmation")
	}
	if got := notifierText(app); got != "Mac App Store apps are updated through the App Store" {
		t.Errorf("notifier = %q", got)
	}
}

// Export used to overwrite ~/Brewfile silently, including the Brewfile loaded with -f.
func TestExportAsksBeforeOverwriting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	packages := []models.Package{{Name: "wget", Type: models.PackageTypeFormula, LocallyInstalled: true}}

	// No file yet: exported right away
	s, app := newKeyTestService(t, packages)
	pressKey(s, tcell.KeyRune, 'e')
	if s.modalOpen {
		t.Fatal("export asked for confirmation with nothing to overwrite")
	}
	brewfile := filepath.Join(home, "Brewfile")
	if _, err := os.Stat(brewfile); err != nil {
		t.Fatalf("export did not write %s: %v", brewfile, err)
	}

	// Existing file: confirmation first, nothing written yet
	if err := os.WriteFile(brewfile, []byte("# hand-written\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pressKey(s, tcell.KeyRune, 'e')
	if !s.modalOpen {
		t.Fatal("export overwrote an existing Brewfile without asking")
	}
	if data, _ := os.ReadFile(brewfile); string(data) != "# hand-written\n" {
		t.Fatal("the file was overwritten before confirming")
	}
	pressKey(s, tcell.KeyEsc, 0) // cancel
	if data, _ := os.ReadFile(brewfile); string(data) != "# hand-written\n" {
		t.Error("cancelling still overwrote the file")
	}

	// The loaded Brewfile gets a specific warning
	app.brewfilePath = brewfile
	pressKey(s, tcell.KeyRune, 'e')
	if text := app.layout.GetModal().View(); text == nil || !s.modalOpen {
		t.Fatal("no confirmation for the loaded Brewfile")
	}
}

// A pinned package is held at its installed version, so that's the one shown.
func TestPinnedPackageShowsInstalledVersion(t *testing.T) {
	f := &models.Formula{Name: "hello", Versions: models.Versions{Stable: "2.13"}, LinkedKeg: "2.12.3",
		Installed: []models.Installed{{Version: "2.12.3", InstalledOnRequest: true}}, Pinned: true}
	pkg := models.NewPackageFromFormula(f)
	pkg.LocallyInstalled, pkg.Outdated = true, true

	_, app := newKeyTestService(t, []models.Package{pkg})
	if got := app.layout.GetTable().View().GetCell(1, 2).Text; got != "2.12.3 (pinned)" {
		t.Errorf("version cell = %q, want %q", got, "2.12.3 (pinned)")
	}
}

// Table cells parse color tags: the [DISABLED]/[DEPRECATED] prefixes and text
// from taps or Flathub must show as typed.
func TestTableCellsShowBracketsAsText(t *testing.T) {
	_, app := newKeyTestService(t, []models.Package{
		{Name: "old", Type: models.PackageTypeFormula, Disabled: true, Description: "Some tool"},
		{Name: "org.example.App", DisplayName: "App [beta]", Type: models.PackageTypeFlatpak, Description: "Uses [red]tags"},
	})
	table := app.layout.GetTable().View()
	// What tview shows for a cell's text: render it through a tag-parsing view
	visible := func(row, col int) string {
		view := tview.NewTextView().SetDynamicColors(true).SetText(table.GetCell(row, col).Text)
		return strings.TrimSpace(view.GetText(true))
	}

	if got := visible(2, 3); got != "Uses [red]tags" {
		t.Errorf("description = %q", got)
	}
	if got := visible(2, 1); got != "App [beta]" {
		t.Errorf("name = %q", got)
	}
	if got := visible(1, 3); got != "[DISABLED] Some tool" {
		t.Errorf("disabled description = %q", got)
	}
}

func TestHasRemoteMatchesExactName(t *testing.T) {
	if hasRemote("flathub-beta\n", "flathub") {
		t.Error("flathub-beta counted as flathub")
	}
	if !hasRemote("fedora\nflathub\n", "flathub") {
		t.Error("flathub not found")
	}
}

// The header used to offer an "update" whenever the versions differed, even to
// an older one (homebrew/core lags a few hours behind a release).
func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"2.4.0", "2.3.3", true},
		{"2.3.3", "2.4.0", false},
		{"2.4.0", "2.4.0", false},
		{"2.10.0", "2.9.1", true},
		{"2.4.1", "2.4", true},
		{"2.4", "2.4.0", false},
		{"2.4.0", "2.4.0-SNAPSHOT-abc123", false},
		{"2.5.0", "2.4.0-3-gabcdef-dirty", true},
		{"2.4.0", "0.0.1-local", true},
		{"HEAD", "2.4.0", false},
		{"2.4.0", "", false},
	}
	for _, tt := range tests {
		if got := isNewerVersion(tt.a, tt.b); got != tt.want {
			t.Errorf("isNewerVersion(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
