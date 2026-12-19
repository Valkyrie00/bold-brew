package services

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

// mouseTestApp runs the real app loop (mouse enabled, the global key capture
// installed) on a 120x40 simulation screen.
func mouseTestApp(t *testing.T) (*InputService, *AppService, tcell.SimulationScreen, func()) {
	t.Helper()
	packages := []models.Package{{Name: "wget", Type: models.PackageTypeFormula}}
	filtered := append([]models.Package(nil), packages...)
	layout := ui.NewLayout(theme.NewTheme())
	app := &AppService{app: tview.NewApplication().EnableMouse(true), layout: layout,
		packages: &packages, filteredPackages: &filtered, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)
	app.search("", true)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(120, 40)
	app.app.SetScreen(screen).SetRoot(layout.Root(), true).SetInputCapture(s.HandleKeyEventInput)
	app.app.SetFocus(layout.GetTable().View())
	stopped := make(chan error, 1)
	go func() { stopped <- app.app.Run() }()
	return s, app, screen, func() { app.app.Stop(); <-stopped }
}

// settle waits until the app loop has handled the injected events.
func settle(app *AppService) {
	time.Sleep(80 * time.Millisecond)
	done := make(chan struct{})
	app.app.QueueUpdate(func() { close(done) })
	<-done
}

func onUI[T any](app *AppService, read func() T) T {
	got := make(chan T, 1)
	app.app.QueueUpdate(func() { got <- read() })
	return <-got
}

func clickAt(screen tcell.SimulationScreen, x, y int) {
	screen.InjectMouse(x, y, tcell.Button1, tcell.ModNone)
	time.Sleep(30 * time.Millisecond)
	screen.InjectMouse(x, y, tcell.ButtonNone, tcell.ModNone)
}

// A click while the help was open moved the focus to a bare Box: tview then
// stopped passing keys to the help, which could no longer be closed.
func TestHelpClosesOnClickAndKeysKeepWorking(t *testing.T) {
	for _, where := range []struct {
		name string
		x, y int
	}{{"inside the box", 60, 20}, {"outside the box", 2, 2}} {
		t.Run(where.name, func(t *testing.T) {
			s, app, screen, stop := mouseTestApp(t)
			defer stop()

			screen.InjectKey(tcell.KeyRune, '?', tcell.ModNone)
			settle(app)
			clickAt(screen, where.x, where.y)
			settle(app)
			if onUI(app, func() bool { return s.helpOpen }) {
				t.Fatal("a click did not close the help")
			}

			screen.InjectKey(tcell.KeyRune, 'f', tcell.ModNone)
			settle(app)
			if onUI(app, func() FilterType { return app.activeFilter }) != FilterInstalled {
				t.Error("shortcuts do not work after closing the help with a click")
			}
		})
	}
}

// The wheel scrolls the help instead of closing it, and keys still close it after.
func TestHelpWheelScrollsAndKeysStillClose(t *testing.T) {
	s, app, screen, stop := mouseTestApp(t)
	defer stop()

	screen.InjectKey(tcell.KeyRune, '?', tcell.ModNone)
	settle(app)
	screen.InjectMouse(60, 20, tcell.WheelDown, tcell.ModNone)
	settle(app)
	if !onUI(app, func() bool { return s.helpOpen }) {
		t.Fatal("the wheel closed the help")
	}

	screen.InjectKey(tcell.KeyRune, 'x', tcell.ModNone)
	settle(app)
	if onUI(app, func() bool { return s.helpOpen }) {
		t.Error("a key did not close the help after scrolling with the wheel")
	}
}
