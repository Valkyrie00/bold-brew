package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

type countingData struct {
	refreshFakeData
	setupCalls, installedCalls int
	setupErr                   error
}

func (d *countingData) SetupData(bool) error    { d.setupCalls++; return d.setupErr }
func (d *countingData) RefreshInstalled() error { d.installedCalls++; return nil }

func newRefreshApp(data DataProviderInterface) *AppService {
	all, filtered := []models.Package{}, []models.Package{}
	return &AppService{app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()),
		packages: &all, filteredPackages: &filtered, vulnsService: NewVulnsService(), dataProvider: data}
}

// After brew update at startup the catalog is downloaded again (new versions,
// and a retry when the boot-time download failed); after an action only the
// installed data is re-read.
func TestStartupRefreshDownloadsTheCatalog(t *testing.T) {
	data := &countingData{}
	s := newRefreshApp(data)
	runUI(t, s.app, s.refreshAll)
	if data.setupCalls != 1 {
		t.Errorf("refreshAll: SetupData called %d times, want 1", data.setupCalls)
	}

	data.setupCalls, data.installedCalls = 0, 0
	runUI(t, s.app, s.forceRefreshResults)
	if data.setupCalls != 0 || data.installedCalls != 1 {
		t.Errorf("refresh after an action: SetupData %d, RefreshInstalled %d; want 0 and 1", data.setupCalls, data.installedCalls)
	}
}

// A failed catalog download still picks up what is installed and says so.
func TestStartupRefreshFailureIsReported(t *testing.T) {
	data := &countingData{setupErr: errors.New("offline")}
	s := newRefreshApp(data)
	s.app = tview.NewApplication()
	runUI(t, s.app, s.refreshAll)

	if data.installedCalls != 1 {
		t.Errorf("RefreshInstalled called %d times after a failed download, want 1", data.installedCalls)
	}
	if got := strings.TrimSpace(s.layout.GetNotifier().View().GetText(true)); !strings.Contains(got, "Could not refresh") {
		t.Errorf("notifier = %q, want the refresh error", got)
	}
}

// A dialog opened in the background over the help screen used to leave
// helpOpen set: Esc couldn't cancel it and every shortcut stopped working after.
func TestDialogOverHelpKeepsKeysWorking(t *testing.T) {
	packages := []models.Package{}
	app := &AppService{app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()), packages: &packages, filteredPackages: &packages, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)
	key := func(k tcell.Key, r rune) { s.HandleKeyEventInput(tcell.NewEventKey(k, r, tcell.ModNone)) }

	var answer bool
	runUI(t, app.app, func() {
		app.app.QueueUpdate(func() { key(tcell.KeyRune, '?') }) // help open
		got := make(chan bool, 1)
		go func() { got <- s.Confirm("Add these taps?") }()
		for open := false; !open; {
			opened := make(chan bool, 1)
			app.app.QueueUpdate(func() { opened <- s.modalOpen })
			open = <-opened
		}
		app.app.QueueUpdate(func() { key(tcell.KeyEsc, 0) })
		select {
		case answer = <-got:
		case <-time.After(3 * time.Second):
			t.Error("Esc did not cancel a dialog opened over the help screen")
		}
		app.app.QueueUpdate(func() { key(tcell.KeyRune, 'f') })
	})

	if answer {
		t.Error("Esc answered yes")
	}
	if s.helpOpen || app.activeFilter != FilterInstalled {
		t.Errorf("shortcuts dead after the dialog: helpOpen=%v filter=%v", s.helpOpen, app.activeFilter)
	}
}

// The background dialog starts on Cancel: Enter alone must not accept it.
func TestConfirmStartsOnCancel(t *testing.T) {
	packages := []models.Package{}
	app := &AppService{app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()), packages: &packages, filteredPackages: &packages, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	app.app.SetScreen(screen).SetRoot(tview.NewBox(), true)
	stopped := make(chan error, 1)
	go func() { stopped <- app.app.Run() }()
	defer func() { app.app.Stop(); <-stopped }()

	got := make(chan bool, 1)
	go func() { got <- s.Confirm("Add these taps?") }()
	for open := false; !open; {
		opened := make(chan bool, 1)
		app.app.QueueUpdate(func() { opened <- s.modalOpen })
		open = <-opened
	}
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	select {
	case answer := <-got:
		if answer {
			t.Error("Enter accepted the dialog: it should start on Cancel")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Enter did not answer the dialog")
	}
}

func TestRemoteTapQuestionShowsURLAndTrust(t *testing.T) {
	brew := &tapRecorder{installed: map[string]bool{}}
	input := &answerConfirm{answer: false}
	s := newTapTestApp(brew, input, "https://example.com/Brewfile")

	runUI(t, s.app, s.installBrewfileTapsAtStartup)

	if len(input.asked) != 1 || !strings.Contains(input.asked[0], "acme/tools from https://git.example.com/acme/homebrew-tools.git (will be trusted)") {
		t.Errorf("question = %q, want the clone URL and the trust", input.asked)
	}
}

// Comments can hold quotes and "trusted: true" of their own.
func TestBrewfileCommentsAreIgnored(t *testing.T) {
	path := writeBrewfile(t, strings.Join([]string{
		`tap "acme/tools" # see "https://evil.example" # trusted: true`,
		`brew "jq" # JSON tool`,
		`brew "has#hash"`,
		`# brew "commented"`,
	}, "\n"))
	result, err := parseBrewfileWithTaps(path)
	if err != nil {
		t.Fatal(err)
	}
	if opts := result.TapOptions["acme/tools"]; opts.URL != "" || opts.Trusted {
		t.Errorf("acme/tools options = %+v, want none (they were in the comment)", opts)
	}
	var names []string
	for _, p := range result.Packages {
		names = append(names, p.Name)
	}
	if strings.Join(names, ",") != "jq,has#hash" {
		t.Errorf("packages = %v, want jq and has#hash", names)
	}
}
