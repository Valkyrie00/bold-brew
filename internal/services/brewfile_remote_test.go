package services

import (
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

func TestParseBrewfileOptionsAndQuotes(t *testing.T) {
	path := writeBrewfile(t, strings.Join([]string{
		`tap "acme/tools", "https://git.example.com/acme/homebrew-tools.git", trusted: true`,
		`tap 'other/tap'`,
		`brew 'jq'`,
		`brew "--with-bad-option"`,
		`cask "-x"`,
		`flatpak "--from=https://evil.example/app.flatpakref"`,
		`mas "Squid: id: Notes", id: 1234567`,
		`mas 'Xcode', id: 497799835`,
	}, "\n"))

	result, err := parseBrewfileWithTaps(path)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(result.Taps, []string{"acme/tools", "other/tap"}) {
		t.Errorf("taps = %v", result.Taps)
	}
	if opts := result.TapOptions["acme/tools"]; opts.URL != "https://git.example.com/acme/homebrew-tools.git" || !opts.Trusted {
		t.Errorf("acme/tools options = %+v, want the URL and trusted", opts)
	}
	if opts := result.TapOptions["other/tap"]; opts.URL != "" || opts.Trusted {
		t.Errorf("other/tap options = %+v, want none", opts)
	}

	var names []string
	ids := map[string]string{}
	for _, p := range result.Packages {
		names = append(names, p.Name)
		if p.IsMas {
			ids[p.Name] = p.MasID
		}
	}
	if !slices.Equal(names, []string{"jq", "Squid: id: Notes", "Xcode"}) {
		t.Errorf("packages = %v, want jq and the two mas apps (names starting with - skipped)", names)
	}
	if ids["Squid: id: Notes"] != "1234567" || ids["Xcode"] != "497799835" {
		t.Errorf("mas IDs = %v (an id: inside the app name must not count)", ids)
	}
}

func TestResolveBrewfilePathRejectsPlainHTTP(t *testing.T) {
	_, _, err := ResolveBrewfilePath("http://example.com/Brewfile")
	if err == nil || !strings.Contains(err.Error(), "only https://") {
		t.Errorf("err = %v, want an https-only error", err)
	}
}

type tapRecorder struct {
	BrewServiceInterface
	installed map[string]bool
	calls     []string
}

func (r *tapRecorder) IsTapInstalled(tap string) bool { return r.installed[tap] }
func (r *tapRecorder) InstallTap(tap, url string, _ io.Writer) error {
	r.calls = append(r.calls, strings.TrimSpace("tap "+tap+" "+url))
	return nil
}
func (r *tapRecorder) TrustTap(tap string, _ io.Writer) error {
	r.calls = append(r.calls, "trust "+tap)
	return nil
}

type answerConfirm struct {
	InputServiceInterface
	answer bool
	asked  []string
}

func (a *answerConfirm) Confirm(text string) bool {
	a.asked = append(a.asked, text)
	return a.answer
}

func newTapTestApp(brew BrewServiceInterface, input InputServiceInterface, source string) *AppService {
	return &AppService{
		app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()),
		brewService: brew, inputService: input, brewfileSource: source,
		brewfileTaps: []string{"homebrew/core", "acme/tools", "other/tap", "done/tap"},
		brewfileTapOptions: map[string]models.TapOptions{
			"acme/tools": {URL: "https://git.example.com/acme/homebrew-tools.git", Trusted: true},
		},
	}
}

// Built-in taps are skipped (tapping them clones the whole repository), the
// tap URL is passed on, and trusted: true trusts the tap like brew bundle does.
func TestInstallBrewfileTaps(t *testing.T) {
	brew := &tapRecorder{installed: map[string]bool{"done/tap": true}}
	input := &answerConfirm{answer: true}
	s := newTapTestApp(brew, input, "")

	runUI(t, s.app, s.installBrewfileTapsAtStartup)

	want := []string{"tap acme/tools https://git.example.com/acme/homebrew-tools.git", "trust acme/tools", "tap other/tap"}
	if !slices.Equal(brew.calls, want) {
		t.Errorf("brew calls = %v, want %v", brew.calls, want)
	}
	if len(input.asked) != 0 {
		t.Error("a local Brewfile asked for confirmation")
	}
}

// Taps run their own code: a downloaded Brewfile asks first, and a "no" adds nothing.
func TestRemoteBrewfileTapsNeedConfirmation(t *testing.T) {
	brew := &tapRecorder{installed: map[string]bool{}}
	input := &answerConfirm{answer: false}
	s := newTapTestApp(brew, input, "https://example.com/Brewfile")

	runUI(t, s.app, s.installBrewfileTapsAtStartup)

	if len(input.asked) != 1 || !strings.Contains(input.asked[0], "https://example.com/Brewfile") || !strings.Contains(input.asked[0], "acme/tools") {
		t.Fatalf("confirmation = %q, want one naming the URL and the taps", input.asked)
	}
	if strings.Contains(input.asked[0], "homebrew/core") {
		t.Error("the confirmation lists a built-in tap")
	}
	if len(brew.calls) != 0 {
		t.Errorf("taps were added after the user declined: %v", brew.calls)
	}
}

// Confirm waits for the answer from a background goroutine; Esc must answer
// "no" instead of leaving it waiting forever.
func TestConfirmAnswersNoOnEsc(t *testing.T) {
	packages := []models.Package{}
	app := &AppService{app: tview.NewApplication(), layout: ui.NewLayout(theme.NewTheme()), packages: &packages, filteredPackages: &packages, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)

	var answer bool
	runUI(t, app.app, func() {
		got := make(chan bool, 1)
		go func() { got <- s.Confirm("Add these taps?") }()

		// Wait for the dialog, then press Esc on the UI goroutine
		for open := false; !open; {
			opened := make(chan bool, 1)
			app.app.QueueUpdate(func() { opened <- s.modalOpen })
			open = <-opened
		}
		app.app.QueueUpdate(func() { s.HandleKeyEventInput(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone)) })

		select {
		case answer = <-got:
		case <-time.After(3 * time.Second):
			t.Error("Confirm still waiting after Esc")
		}
	})
	if answer {
		t.Error("Esc answered yes")
	}
}
