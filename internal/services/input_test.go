package services

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

func TestHandleKeyEventInput_Bindings(t *testing.T) {
	var triggered string
	action := func(name string) func() { return func() { triggered = name } }

	s := &InputService{
		layout: ui.NewLayout(theme.NewTheme()),
		keyActions: []*InputAction{
			{Key: tcell.KeyRune, Rune: '/', Action: action("search")},
			{Key: tcell.KeyRune, Rune: 'f', Action: action("installed")},
			{Key: tcell.KeyRune, Rune: 'F', Action: action("formulae")},
			{Key: tcell.KeyCtrlU, Action: action("update-all")},
			{Key: tcell.KeyEsc, Action: action("back")},
		},
	}

	tests := []struct {
		name  string
		event *tcell.EventKey
		want  string // empty: the event must be passed through untouched
	}{
		{"plain rune", tcell.NewEventKey(tcell.KeyRune, 'f', tcell.ModNone), "installed"},
		{"uppercase rune", tcell.NewEventKey(tcell.KeyRune, 'F', tcell.ModNone), "formulae"},
		{"uppercase rune with shift", tcell.NewEventKey(tcell.KeyRune, 'F', tcell.ModShift), "formulae"},
		{"ctrl key", tcell.NewEventKey(tcell.KeyCtrlU, 0, tcell.ModCtrl), "update-all"},
		{"esc", tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone), "back"},
		{"alt+bound rune", tcell.NewEventKey(tcell.KeyRune, 'f', tcell.ModAlt), ""},
		{"alt+unbound rune", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModAlt), ""},
		{"unbound rune", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			triggered = ""
			result := s.HandleKeyEventInput(tt.event)

			if triggered != tt.want {
				t.Errorf("triggered %q, want %q", triggered, tt.want)
			}
			if passedThrough := result != nil; passedThrough != (tt.want == "") {
				t.Errorf("event passed through = %v, want %v", passedThrough, tt.want == "")
			}
		})
	}
}

func TestIsCurrentRow(t *testing.T) {
	packages := []models.Package{
		{Name: "curl", FullName: "curl", Type: models.PackageTypeFormula},
		{Name: "consul-template", FullName: "hashicorp/tap/consul-template", Type: models.PackageTypeFormula},
		{Name: "firefox", FullName: "firefox", Type: models.PackageTypeCask},
	}
	layout := ui.NewLayout(theme.NewTheme())
	s := &InputService{
		layout:     layout,
		appService: &AppService{layout: layout, filteredPackages: &packages},
	}
	coreClash := models.Package{Name: "consul-template", FullName: "consul-template", Type: models.PackageTypeFormula}

	s.layout.GetTable().View().Select(2, 0) // row 0 is the header

	if !s.isCurrentRow(packages[1]) {
		t.Error("the package under the cursor is not reported as current")
	}
	if s.isCurrentRow(packages[0]) {
		t.Error("a package on another row is reported as current")
	}
	if s.isCurrentRow(coreClash) {
		t.Error("a core formula sharing the short name is reported as current")
	}

	s.layout.GetTable().View().Select(0, 0)
	if s.isCurrentRow(packages[0]) {
		t.Error("the header row is reported as a package")
	}
}

// "P" toggles the Flatpak filter, also when the terminal reports Shift.
func TestFlatpakFilterKey(t *testing.T) {
	packages := []models.Package{}
	layout := ui.NewLayout(theme.NewTheme())
	app := &AppService{layout: layout, packages: &packages, filteredPackages: &packages, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)

	for _, mod := range []tcell.ModMask{tcell.ModNone, tcell.ModShift} {
		app.activeFilter = FilterNone
		if s.HandleKeyEventInput(tcell.NewEventKey(tcell.KeyRune, 'P', mod)) != nil {
			t.Fatalf("P (mod %v) was not handled", mod)
		}
		if app.activeFilter != FilterFlatpaks {
			t.Fatalf("P (mod %v): filter = %v, want FilterFlatpaks", mod, app.activeFilter)
		}
	}
	if got := layout.GetSearch().Field().GetLabel(); got != "Search (Flatpaks): " {
		t.Errorf("search label = %q, want %q", got, "Search (Flatpaks): ")
	}

	// Lowercase "p" is the "this OS only" toggle: it must not touch the Flatpak filter.
	app.goos = "linux"
	s.HandleKeyEventInput(tcell.NewEventKey(tcell.KeyRune, 'p', tcell.ModNone))
	if !app.hideOtherOS || app.activeFilter != FilterFlatpaks {
		t.Errorf("after p: hideOtherOS = %v, filter = %v; want true and still FilterFlatpaks", app.hideOtherOS, app.activeFilter)
	}
	if got := layout.GetSearch().Field().GetLabel(); got != "Search (Flatpaks, Linux only): " {
		t.Errorf("search label = %q, want %q", got, "Search (Flatpaks, Linux only): ")
	}
}

// While the help is open, shortcuts must not run behind it: "f" used to toggle
// the installed filter unseen and "q" quit the app. The keys go to the help,
// which scrolls or closes.
func TestShortcutsDoNotRunWhileHelpIsOpen(t *testing.T) {
	packages := []models.Package{}
	layout := ui.NewLayout(theme.NewTheme())
	app := &AppService{app: tview.NewApplication(), layout: layout, packages: &packages, filteredPackages: &packages, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)

	s.HandleKeyEventInput(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	if !s.helpOpen {
		t.Fatal("setup: ? did not open the help")
	}

	for _, r := range []rune{'f', 'i', 's'} {
		if s.HandleKeyEventInput(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone)) == nil {
			t.Errorf("%q was consumed by a shortcut instead of reaching the help", r)
		}
	}
	if app.activeFilter != FilterNone || app.activeSort != models.SortNone {
		t.Errorf("shortcuts ran behind the help: filter=%v sort=%v", app.activeFilter, app.activeSort)
	}
}
