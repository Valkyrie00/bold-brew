package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"bbrew/internal/models"
)

// cliBrew is a BrewServiceInterface that records the commands it would run.
type cliBrew struct {
	calls   []string
	fail    map[string]bool // package or tap names whose command fails
	taps    map[string]bool
	noBrew  bool
	updated bool
}

func (b *cliBrew) GetBrewVersion() (string, error) {
	if b.noBrew {
		return "", errors.New("exec: \"brew\": executable file not found in $PATH")
	}
	return "Homebrew 5.0.0", nil
}
func (b *cliBrew) UpdateHomebrew() error { b.updated = true; return nil }
func (b *cliBrew) UpdateAllPackages(io.Writer) error {
	b.calls = append(b.calls, "upgrade")
	return nil
}
func (b *cliBrew) IsTapInstalled(tap string) bool           { return b.taps[tap] }
func (b *cliBrew) InstallTap(tap string, w io.Writer) error { return b.run("tap "+tap, tap, w) }
func (b *cliBrew) UpdatePackage(p models.Package, w io.Writer) error {
	return b.run(strings.Join(packageArgs("upgrade", p), " "), p.BrewName(), w)
}
func (b *cliBrew) RemovePackage(p models.Package, w io.Writer) error {
	return b.run(strings.Join(packageArgs("uninstall", p), " "), p.BrewName(), w)
}
func (b *cliBrew) InstallPackage(p models.Package, w io.Writer) error {
	return b.run(strings.Join(packageArgs("install", p), " "), p.BrewName(), w)
}

func (b *cliBrew) run(call, name string, w io.Writer) error {
	b.calls = append(b.calls, call)
	fmt.Fprintf(w, "brew output for %s\n", call) // must land on stderr, never stdout
	if b.fail[name] {
		return errors.New("exit status 1")
	}
	return nil
}

// cliData is a DataProviderInterface with a fixed catalog.
type cliData struct {
	DataProviderInterface
	packages []models.Package
	setupErr error
	formulae map[string]bool
	casks    map[string]bool
}

func (d *cliData) SetupData(bool) error                        { return d.setupErr }
func (d *cliData) GetPackages() *[]models.Package              { p := d.packages; return &p }
func (d *cliData) FetchInstalledCaskNames() map[string]bool    { return d.casks }
func (d *cliData) FetchInstalledFormulaNames() map[string]bool { return d.formulae }

// cliFlatpak records Flatpak actions on top of fakeFlatpak.
type cliFlatpak struct {
	fakeFlatpak
	calls []string
}

func (f *cliFlatpak) InstallPackage(p models.Package, _ io.Writer) error {
	f.calls = append(f.calls, "install "+p.Name)
	return nil
}
func (f *cliFlatpak) UpdateAllPackages(io.Writer) error {
	f.calls = append(f.calls, "update --all")
	return nil
}

var cliCatalog = []models.Package{
	{Name: "wget", FullName: "wget", Type: models.PackageTypeFormula, Version: "1.25.0", LocallyInstalled: true},
	{Name: "jq", FullName: "jq", Type: models.PackageTypeFormula, Version: "1.8.1", LocallyInstalled: true, Outdated: true},
	{Name: "ripgrep", FullName: "ripgrep", Type: models.PackageTypeFormula, Version: "15.1.0"},
	{Name: "firefox", FullName: "firefox", Type: models.PackageTypeCask, Version: "146.0"},
	{Name: "consul-template", FullName: "hashicorp/tap/consul-template", Type: models.PackageTypeFormula, LocallyInstalled: true},
}

type cliEnv struct {
	brew    *cliBrew
	data    *cliData
	flatpak *cliFlatpak
}

// withCLIApp makes RunCLI use fakes for the duration of the test.
func withCLIApp(t *testing.T) *cliEnv {
	t.Helper()
	env := &cliEnv{
		brew: &cliBrew{fail: map[string]bool{}, taps: map[string]bool{}},
		data: &cliData{packages: cliCatalog, formulae: map[string]bool{}, casks: map[string]bool{}},
		flatpak: &cliFlatpak{fakeFlatpak: fakeFlatpak{
			available: true,
			catalog:   map[string]models.Package{"org.gnome.Calculator": flathubApp("org.gnome.Calculator", "Calculator")},
			installed: map[string]bool{},
		}},
	}
	orig := newCLIApp
	newCLIApp = func(diag io.Writer) *AppService {
		return &AppService{
			packages:       new([]models.Package),
			dataProvider:   env.data,
			brewService:    env.brew,
			flatpakService: env.flatpak,
			masService:     noMas{},
			diag:           diag,
		}
	}
	t.Cleanup(func() { newCLIApp = orig })
	return env
}

func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = RunCLI(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func decodeReport(t *testing.T, stdout string) CLIReport {
	t.Helper()
	var r CLIReport
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("stdout is not one JSON report: %v\n%s", err, stdout)
	}
	return r
}

func TestIsCLICommand(t *testing.T) {
	for _, arg := range []string{"list", "install", "remove", "update"} {
		if !IsCLICommand(arg) {
			t.Errorf("IsCLICommand(%q) = false", arg)
		}
	}
	for _, arg := range []string{"", "-f", "--version", "wget", "upgrade", "brewfile"} {
		if IsCLICommand(arg) {
			t.Errorf("IsCLICommand(%q) = true, want the TUI to handle it", arg)
		}
	}
}

func TestListJSONFiltersAndIncludesFlatpaks(t *testing.T) {
	env := withCLIApp(t)
	env.flatpak.installed["org.gnome.Calculator"] = true

	code, stdout, _ := runCLI("list", "--json", "--installed")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	var got CLIList
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, stdout)
	}
	var names []string
	for _, p := range got.Packages {
		names = append(names, string(p.Type)+":"+p.Name)
	}
	want := []string{"formula:consul-template", "formula:jq", "flatpak:org.gnome.Calculator", "formula:wget"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("installed = %v, want %v", names, want)
	}
	if !got.OK || got.Command != "list" {
		t.Fatalf("report header = %+v", got)
	}
	if got.Packages[0].FullName != "hashicorp/tap/consul-template" {
		t.Fatalf("full_name = %q, want the tap-qualified name", got.Packages[0].FullName)
	}
}

func TestListOutdatedAndTypeFilter(t *testing.T) {
	withCLIApp(t)
	code, stdout, _ := runCLI("list", "--outdated")
	if code != ExitOK || stdout != "jq\tformula\t1.8.1\toutdated\n" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}

	code, stdout, _ = runCLI("list", "--type", "cask")
	if code != ExitOK || stdout != "firefox\tcask\t146.0\t-\n" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
}

func TestListFlatpakTypeDoesNotNeedHomebrew(t *testing.T) {
	env := withCLIApp(t)
	env.brew.noBrew = true
	code, stdout, _ := runCLI("list", "--type", "flatpak")
	if code != ExitOK || !strings.HasPrefix(stdout, "org.gnome.Calculator\tflatpak") {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
}

func TestInstallRoutesAndSkips(t *testing.T) {
	env := withCLIApp(t)
	code, stdout, stderr := runCLI("install", "ripgrep", "wget", "firefox", "org.gnome.Calculator", "--json")
	if code != ExitOK {
		t.Fatalf("exit %d, stderr:\n%s", code, stderr)
	}
	r := decodeReport(t, stdout)
	want := []CLIResult{
		{Name: "ripgrep", Type: "formula", Status: StatusOK},
		{Name: "wget", Type: "formula", Status: StatusSkipped, Reason: skipReasonInstalled},
		{Name: "firefox", Type: "cask", Status: StatusOK},
		{Name: "org.gnome.Calculator", Type: "flatpak", Status: StatusOK},
	}
	if !r.OK || !reflect.DeepEqual(r.Results, want) {
		t.Fatalf("results = %+v, want %+v", r.Results, want)
	}
	if want := []string{"install ripgrep", "install --cask firefox"}; !reflect.DeepEqual(env.brew.calls, want) {
		t.Fatalf("brew calls = %v, want %v", env.brew.calls, want)
	}
	if want := []string{"install org.gnome.Calculator"}; !reflect.DeepEqual(env.flatpak.calls, want) {
		t.Fatalf("flatpak calls = %v, want %v", env.flatpak.calls, want)
	}
	if !strings.Contains(stderr, "brew output for install ripgrep") {
		t.Fatalf("brew output missing from stderr:\n%s", stderr)
	}
	if env.brew.updated {
		t.Fatal("the CLI ran brew update; only the TUI should")
	}
}

func TestInstallFailureAndNotFoundExitOne(t *testing.T) {
	env := withCLIApp(t)
	env.brew.fail["ripgrep"] = true
	code, stdout, _ := runCLI("install", "--json", "ripgrep", "no-such-package")
	if code != ExitFailure {
		t.Fatalf("exit %d, want %d", code, ExitFailure)
	}
	r := decodeReport(t, stdout)
	if r.OK || len(r.Results) != 2 {
		t.Fatalf("report = %+v", r)
	}
	if r.Results[0].Status != StatusFailed || r.Results[1].Status != StatusNotFound {
		t.Fatalf("statuses = %s, %s", r.Results[0].Status, r.Results[1].Status)
	}
}

func TestTypeFlagPassesUnlistedNamesToBrew(t *testing.T) {
	env := withCLIApp(t)
	// "docker" is both a formula and a cask; the catalog keeps one of them.
	env.data.casks["docker"] = true
	code, stdout, _ := runCLI("remove", "--type", "cask", "docker")
	if code != ExitOK || stdout != "ok\tcask\tdocker\n" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if want := []string{"uninstall --cask docker"}; !reflect.DeepEqual(env.brew.calls, want) {
		t.Fatalf("brew calls = %v, want %v", env.brew.calls, want)
	}
}

func TestTapQualifiedNamesUseTheFullName(t *testing.T) {
	env := withCLIApp(t)
	// Listed tap package: the action must not fall back to a core formula.
	if code, _, _ := runCLI("update", "hashicorp/tap/consul-template"); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	// Unlisted tap package: brew taps it on install.
	if code, _, _ := runCLI("install", "someone/tools/thing"); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	want := []string{"upgrade hashicorp/tap/consul-template", "install someone/tools/thing"}
	if !reflect.DeepEqual(env.brew.calls, want) {
		t.Fatalf("brew calls = %v, want %v", env.brew.calls, want)
	}
}

func TestUpdateAllUpdatesOutdatedOneByOne(t *testing.T) {
	env := withCLIApp(t)
	code, stdout, _ := runCLI("update", "--all", "--json")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	r := decodeReport(t, stdout)
	want := []CLIResult{
		{Name: "jq", Type: "formula", Status: StatusOK},
		{Name: "all", Type: "flatpak", Status: StatusOK},
	}
	if !reflect.DeepEqual(r.Results, want) {
		t.Fatalf("results = %+v, want %+v", r.Results, want)
	}
	if want := []string{"upgrade jq"}; !reflect.DeepEqual(env.brew.calls, want) {
		t.Fatalf("brew calls = %v, want %v", env.brew.calls, want)
	}

	env.flatpak.calls = nil
	if code, _, _ := runCLI("update", "--all", "--type", "formula"); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	if len(env.flatpak.calls) != 0 {
		t.Fatalf("--type formula updated Flatpaks: %v", env.flatpak.calls)
	}
}

func TestUsageErrors(t *testing.T) {
	withCLIApp(t)
	cases := [][]string{
		{"install"},
		{"install", "--bogus", "wget"},
		{"install", "--type", "snap", "wget"},
		{"update", "--all", "wget"},
		{"list", "extra"},
		{"remove", "--json"},
	}
	for _, args := range cases {
		code, stdout, stderr := runCLI(args...)
		if code != ExitUsage {
			t.Errorf("%v: exit %d, want %d", args, code, ExitUsage)
		}
		if stderr == "" {
			t.Errorf("%v: no message on stderr", args)
		}
		if strings.Contains(strings.Join(args, " "), "--json") {
			if r := decodeReport(t, stdout); r.OK || r.Error == "" {
				t.Errorf("%v: JSON report = %+v, want an error", args, r)
			}
		} else if stdout != "" {
			t.Errorf("%v: stdout %q, want empty", args, stdout)
		}
	}
}

func TestHelpExitsZero(t *testing.T) {
	withCLIApp(t)
	code, stdout, stderr := runCLI("install", "-h")
	if code != ExitOK || stdout != "" || !strings.Contains(stderr, "bbrew install") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestNoHomebrewIsAFailureWithJSON(t *testing.T) {
	env := withCLIApp(t)
	env.brew.noBrew = true
	code, stdout, stderr := runCLI("list", "--json")
	if code != ExitFailure {
		t.Fatalf("exit %d, want %d", code, ExitFailure)
	}
	if r := decodeReport(t, stdout); r.OK || !strings.Contains(r.Error, "homebrew is not available") {
		t.Fatalf("report = %+v", r)
	}
	if !strings.Contains(stderr, "homebrew is not available") {
		t.Fatalf("stderr = %q", stderr)
	}
}
