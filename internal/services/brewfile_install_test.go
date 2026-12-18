package services

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bbrew/internal/models"
)

// installFakeBrew records brew calls. The embedded interface panics on any other method.
type installFakeBrew struct {
	BrewServiceInterface
	taps      map[string]bool
	fail      map[string]bool
	installed []string
}

func (f *installFakeBrew) IsTapInstalled(tap string) bool { return f.taps[tap] }
func (f *installFakeBrew) InstallTap(tap string, _ io.Writer) error {
	f.installed = append(f.installed, "tap:"+tap)
	return nil
}
func (f *installFakeBrew) InstallPackage(info models.Package, out io.Writer) error {
	f.installed = append(f.installed, string(info.Type)+":"+info.BrewName())
	if f.fail[info.BrewName()] {
		_, _ = io.WriteString(out, "Error: no formula\n")
		return errors.New("exit status 1")
	}
	return nil
}

type installFakeFlatpak struct {
	FlatpakServiceInterface
	available bool
	installed map[string]bool
	ensured   int
	calls     []string
}

func (f *installFakeFlatpak) IsFlatpakInstalled() bool { return f.available }
func (f *installFakeFlatpak) GetInstalledPackages() (map[string]bool, error) {
	return f.installed, nil
}
func (f *installFakeFlatpak) EnsureFlathubRemote(io.Writer) error { f.ensured++; return nil }
func (f *installFakeFlatpak) InstallPackage(info models.Package, _ io.Writer) error {
	f.calls = append(f.calls, info.Name)
	return nil
}

type installFakeMas struct {
	MasServiceInterface
	available bool
}

func (f *installFakeMas) IsMasInstalled() bool { return f.available }

type installFakeNames struct{ formulae, casks map[string]bool }

func (f installFakeNames) FetchInstalledCaskNames() map[string]bool    { return f.casks }
func (f installFakeNames) FetchInstalledFormulaNames() map[string]bool { return f.formulae }

func writeBrewfile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBrewfileInstallerRun(t *testing.T) {
	path := writeBrewfile(t, `tap "hashicorp/tap"
tap "homebrew/core"
brew "git"
brew "jq"
brew "hashicorp/tap/terraform-ls"
brew "does-not-exist"
cask "firefox"
flatpak "org.gnome.Calculator"
flatpak "org.mozilla.firefox"
flatpak "io.github.flattool.Warehouse"
mas "Xcode", id: 497799835
`)
	parsed, err := parseBrewfileWithTaps(path)
	if err != nil {
		t.Fatal(err)
	}

	brew := &installFakeBrew{taps: map[string]bool{"homebrew/core": true}, fail: map[string]bool{"does-not-exist": true}}
	flatpak := &installFakeFlatpak{available: true, installed: map[string]bool{"org.mozilla.firefox": true}}
	var results, log bytes.Buffer
	in := &brewfileInstaller{
		brew:    brew,
		flatpak: flatpak,
		mas:     &installFakeMas{available: false},
		data:    installFakeNames{formulae: map[string]bool{"git": true}, casks: map[string]bool{}},
		results: &results,
		log:     &log,
	}
	in.run(parsed)

	want := strings.Join([]string{
		"ok\ttap\thashicorp/tap\t",
		"skipped\ttap\thomebrew/core\talready installed",
		"skipped\tformula\tgit\talready installed",
		"ok\tformula\tjq\t",
		"ok\tformula\thashicorp/tap/terraform-ls\t",
		"failed\tformula\tdoes-not-exist\texit status 1",
		"ok\tcask\tfirefox\t",
		"ok\tflatpak\torg.gnome.Calculator\t",
		"skipped\tflatpak\torg.mozilla.firefox\talready installed",
		"ok\tflatpak\tio.github.flattool.Warehouse\t",
		"skipped\tmas\tXcode\tmas not available",
	}, "\n") + "\n"
	if got := results.String(); got != want {
		t.Errorf("results:\n%s\nwant:\n%s", got, want)
	}

	if in.summary != (InstallSummary{Installed: 6, Skipped: 4, Failed: 1}) {
		t.Errorf("summary = %+v", in.summary)
	}

	// Taps go first, and a tap formula is installed by its tap-qualified name.
	wantCalls := []string{"tap:hashicorp/tap", "formula:jq", "formula:hashicorp/tap/terraform-ls", "formula:does-not-exist", "cask:firefox"}
	if strings.Join(brew.installed, ",") != strings.Join(wantCalls, ",") {
		t.Errorf("brew calls = %v, want %v", brew.installed, wantCalls)
	}
	if flatpak.ensured != 1 {
		t.Errorf("EnsureFlathubRemote called %d times, want 1", flatpak.ensured)
	}
	if !strings.Contains(log.String(), "Error: no formula") {
		t.Errorf("command output should go to the log writer, got %q", log.String())
	}
	if strings.Contains(results.String(), "Error: no formula") {
		t.Error("command output leaked into the results")
	}
}

func TestBrewfileInstallerSkipsFlatpakWithoutFlatpak(t *testing.T) {
	path := writeBrewfile(t, "flatpak \"org.gnome.Calculator\"\n")
	parsed, err := parseBrewfileWithTaps(path)
	if err != nil {
		t.Fatal(err)
	}
	var results bytes.Buffer
	in := &brewfileInstaller{
		brew:    &installFakeBrew{},
		flatpak: &installFakeFlatpak{available: false},
		mas:     &installFakeMas{},
		data:    installFakeNames{},
		results: &results,
		log:     io.Discard,
	}
	in.run(parsed)
	if got, want := results.String(), "skipped\tflatpak\torg.gnome.Calculator\tflatpak not available\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReportKeepsOneLinePerEntry(t *testing.T) {
	var results bytes.Buffer
	in := &brewfileInstaller{results: &results}
	in.report(InstallStatusFailed, "formula", "x", "line one\nline\ttwo")
	if got, want := results.String(), "failed\tformula\tx\tline one line two\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunBrewfileInstallMissingFile(t *testing.T) {
	if _, err := RunBrewfileInstall(filepath.Join(t.TempDir(), "nope"), io.Discard, io.Discard); err == nil {
		t.Fatal("expected an error for a missing Brewfile")
	}
}
