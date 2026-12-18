package services

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

// runUI runs the tview event loop on a simulation screen while fn runs in the
// background, the way background refreshes run in the app. It returns once fn
// has finished and every update it queued has been applied, then stops the app.
func runUI(t *testing.T, app *tview.Application, fn func()) {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	app.SetScreen(screen).SetRoot(tview.NewBox(), true)
	stopped := make(chan error, 1)
	go func() { stopped <- app.Run() }()

	done := make(chan struct{})
	go func() {
		fn()
		app.QueueUpdate(func() {}) // queued after fn's updates: all applied once it runs
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the background work did not finish: blocked on the UI?")
	}
	app.Stop()
	<-stopped
}

type refreshFakeData struct {
	DataProviderInterface
	packages []models.Package
}

func (d *refreshFakeData) RefreshInstalled() error { return nil }
func (d *refreshFakeData) GetPackages() *[]models.Package {
	list := append([]models.Package(nil), d.packages...)
	return &list
}
func (d *refreshFakeData) FetchInstalledCaskNames() map[string]bool    { return map[string]bool{} }
func (d *refreshFakeData) FetchInstalledFormulaNames() map[string]bool { return map[string]bool{} }
func (d *refreshFakeData) GetFlatpakPackages([]models.BrewfileEntry, map[string]bool, map[string]models.Package) ([]models.Package, error) {
	return nil, nil
}

// After an install, removal or update, the cursor used to jump to another
// package: the refresh replaced filteredPackages before search() looked up the
// package under the cursor in it.
func TestRefreshKeepsCursorOnItsPackage(t *testing.T) {
	base := []models.Package{
		{Name: "a", Type: models.PackageTypeFormula, Analytics90dDownloads: 1},
		{Name: "b", Type: models.PackageTypeFormula, Analytics90dDownloads: 4},
		{Name: "c", Type: models.PackageTypeFormula, Analytics90dDownloads: 2},
		{Name: "d", Type: models.PackageTypeFormula, Analytics90dDownloads: 3},
	}
	all := append([]models.Package(nil), base...)
	filtered := []models.Package{}
	s := &AppService{
		app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()),
		packages: &all, filteredPackages: &filtered, vulnsService: NewVulnsService(),
		dataProvider: &refreshFakeData{packages: base}, activeSort: models.SortByDownloads,
	}
	s.search("", true) // b d c a
	s.layout.GetTable().View().Select(2, 0)

	runUI(t, s.app, s.forceRefreshResults)

	if got, _ := s.packageAtCursor(); got.Name != "d" {
		t.Errorf("cursor on %q after the refresh, want d", got.Name)
	}
}

type chattyFlatpak struct {
	FlatpakServiceInterface
}

func (chattyFlatpak) IsFlatpakInstalled() bool { return true }
func (chattyFlatpak) EnsureFlathubRemote(w io.Writer) error {
	_, err := w.Write([]byte("Note: the remote was added\n"))
	return err
}
func (chattyFlatpak) GetInstalledPackages() (map[string]bool, error) { return map[string]bool{}, nil }
func (chattyFlatpak) GetRemoteMetadata() (map[string]models.Package, error) {
	return map[string]models.Package{}, nil
}

// Loading a Brewfile at startup runs before the UI: a write to the output panel
// (here, flatpak remote-add printing a note) waited for the UI loop forever.
func TestBrewfileLoadDoesNotBlockBeforeTheUIStarts(t *testing.T) {
	brewfile := writeBrewfile(t, "flatpak \"org.example.App\"\n")
	packages := []models.Package{}
	s := &AppService{
		app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()),
		brewfilePath: brewfile, packages: &packages, brewfilePackages: &[]models.Package{},
		flatpakService: chattyFlatpak{}, masService: noMas{},
		dataProvider: &refreshFakeData{},
	}

	done := make(chan error, 1)
	go func() { done <- s.loadBrewfilePackages(false) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("loading the Brewfile blocked on a UI write before the UI started")
	}
}

// GetPackages used to return the provider's own slice, rewritten by the next
// call while the UI was still reading it.
func TestGetPackagesReturnsANewList(t *testing.T) {
	d := NewDataProvider()
	*d.remoteFormulae = []models.Formula{{Name: "wget", FullName: "wget"}, {Name: "curl", FullName: "curl"}}

	first := d.GetPackages()
	(*first)[0].Name = "changed"
	if second := d.GetPackages(); (*second)[0].Name == "changed" {
		t.Error("GetPackages returned the same backing array twice")
	}
}

func writeBrewfile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
