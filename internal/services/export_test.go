package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bbrew/internal/models"
)

// useTempHome points HOME at a temporary directory, so ExportBrewfile writes
// there and never touches the developer's own ~/Brewfile. It returns the path
// the export is expected to use.
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return filepath.Join(home, "Brewfile")
}

// exportInTempHome runs ExportBrewfile with HOME set to a temporary directory
// and fails the test if the file was written anywhere else.
func exportInTempHome(t *testing.T, s *AppService) string {
	t.Helper()
	want := useTempHome(t)
	path, err := s.ExportBrewfile()
	if err != nil {
		t.Fatalf("ExportBrewfile() error: %v", err)
	}
	if path != want {
		t.Fatalf("ExportBrewfile() wrote %s, want %s", path, want)
	}
	return path
}

func TestExportBrewfile(t *testing.T) {
	packages := []models.Package{
		{Name: "wget", Type: models.PackageTypeFormula, LocallyInstalled: true},
		{Name: "curl", Type: models.PackageTypeFormula, LocallyInstalled: true},
		{Name: "firefox", Type: models.PackageTypeCask, LocallyInstalled: true},
		{Name: "not-installed", Type: models.PackageTypeFormula, LocallyInstalled: false},
		{Name: "visual-studio-code", Type: models.PackageTypeCask, LocallyInstalled: true},
	}

	s := &AppService{
		packages: &packages,
	}

	path := exportInTempHome(t, s)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	content := string(data)

	// Should contain installed formulae
	if !strings.Contains(content, `brew "curl"`) {
		t.Error("missing brew curl")
	}
	if !strings.Contains(content, `brew "wget"`) {
		t.Error("missing brew wget")
	}

	// Should contain installed casks
	if !strings.Contains(content, `cask "firefox"`) {
		t.Error("missing cask firefox")
	}
	if !strings.Contains(content, `cask "visual-studio-code"`) {
		t.Error("missing cask visual-studio-code")
	}

	// Should NOT contain non-installed packages
	if strings.Contains(content, "not-installed") {
		t.Error("should not include non-installed packages")
	}

	// Should be sorted alphabetically
	curlIdx := strings.Index(content, `brew "curl"`)
	wgetIdx := strings.Index(content, `brew "wget"`)
	if curlIdx > wgetIdx {
		t.Error("formulae should be sorted alphabetically (curl before wget)")
	}

	firefoxIdx := strings.Index(content, `cask "firefox"`)
	vscodeIdx := strings.Index(content, `cask "visual-studio-code"`)
	if firefoxIdx > vscodeIdx {
		t.Error("casks should be sorted alphabetically (firefox before visual-studio-code)")
	}
}

func TestExportBrewfile_WithTaps(t *testing.T) {
	packages := []models.Package{
		installedPkg(models.NewPackageFromFormula(&models.Formula{
			Name:     "font-fira-code",
			FullName: "homebrew/cask-fonts/font-fira-code",
		})),
	}

	s := &AppService{
		packages: &packages,
	}

	path := exportInTempHome(t, s)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	content := string(data)

	if !strings.Contains(content, `tap "homebrew/cask-fonts"`) {
		t.Error("missing tap for third-party formula")
	}
	if !strings.Contains(content, `brew "homebrew/cask-fonts/font-fira-code"`) {
		t.Errorf("third-party formula not written by its tap-qualified name:\n%s", content)
	}
}

func TestExportBrewfile_EmptyPackages(t *testing.T) {
	useTempHome(t)
	packages := []models.Package{}
	s := &AppService{
		packages: &packages,
	}

	_, err := s.ExportBrewfile()
	if err == nil {
		t.Error("expected error for empty packages")
	}
}

func TestExportBrewfile_NilPackages(t *testing.T) {
	useTempHome(t)
	s := &AppService{
		packages: nil,
	}

	_, err := s.ExportBrewfile()
	if err == nil {
		t.Error("expected error for nil packages")
	}
}

func TestExportBrewfile_OnlyNonInstalled(t *testing.T) {
	packages := []models.Package{
		{Name: "wget", Type: models.PackageTypeFormula, LocallyInstalled: false},
		{Name: "curl", Type: models.PackageTypeFormula, LocallyInstalled: false},
	}

	s := &AppService{
		packages: &packages,
	}

	path := exportInTempHome(t, s)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	content := string(data)
	if strings.Contains(content, "brew ") {
		t.Error("should not contain any brew entries for non-installed packages")
	}
}

// installedPkg marks a package built from brew data as installed.
func installedPkg(pkg models.Package) models.Package {
	pkg.LocallyInstalled = true
	return pkg
}

// tapCask returns an installed cask from a third-party tap as `brew info --json=v2`
// shows it: full_token is "user/repo/token".
func tapCask(tap, token string) models.Package {
	return installedPkg(models.NewPackageFromCask(&models.Cask{Token: token, FullToken: tap + "/" + token, Tap: tap}))
}

// A cask from a third-party tap needs its tap in the Brewfile, or
// `brew bundle` on another machine cannot find it. Core casks (full_token
// without a slash, tap "homebrew/cask") add no tap line.
func TestExportBrewfile_TapCask(t *testing.T) {
	packages := []models.Package{
		tapCask("ublue-os/tap", "framework-tool"),
		installedPkg(models.NewPackageFromCask(&models.Cask{Token: "firefox", FullToken: "firefox", Tap: "homebrew/cask"})),
		installedPkg(models.NewPackageFromFormula(&models.Formula{Name: "terraform", FullName: "hashicorp/tap/terraform"})),
		tapCask("hashicorp/tap", "consul"),
	}
	s := &AppService{packages: &packages}

	data, err := os.ReadFile(exportInTempHome(t, s))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)

	for _, want := range []string{
		`tap "hashicorp/tap"`, `tap "ublue-os/tap"`,
		`cask "ublue-os/tap/framework-tool"`, `cask "firefox"`, `cask "hashicorp/tap/consul"`,
		`brew "hashicorp/tap/terraform"`,
	} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %s in:\n%s", want, content)
		}
	}
	if strings.Contains(content, `tap "homebrew/cask"`) {
		t.Errorf("core cask added a homebrew/cask tap line:\n%s", content)
	}
	if n := strings.Count(content, `tap "hashicorp/tap"`); n != 1 {
		t.Errorf("hashicorp/tap listed %d times, want once:\n%s", n, content)
	}
	if strings.Index(content, `tap "ublue-os/tap"`) > strings.Index(content, `brew "hashicorp/tap/terraform"`) {
		t.Errorf("tap lines must come before the packages:\n%s", content)
	}
}

// A tap package that shares its short name with a core one must be exported by
// its tap-qualified name, or `brew bundle` installs the core formula instead.
// Brewfile placeholders (Name already tap-qualified, no FullName) work the same way.
func TestExportBrewfile_TapQualifiedNames(t *testing.T) {
	packages := []models.Package{
		installedPkg(models.NewPackageFromFormula(&models.Formula{Name: "consul-template", FullName: "consul-template"})),
		installedPkg(models.NewPackageFromFormula(&models.Formula{Name: "consul-template", FullName: "hashicorp/tap/consul-template"})),
		{Name: "hashicorp/tap/terraform-ls", Type: models.PackageTypeFormula, LocallyInstalled: true},
	}
	s := &AppService{packages: &packages}

	data, err := os.ReadFile(exportInTempHome(t, s))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)

	for _, want := range []string{
		`tap "hashicorp/tap"`,
		`brew "consul-template"`,
		`brew "hashicorp/tap/consul-template"`,
		`brew "hashicorp/tap/terraform-ls"`,
	} {
		if !strings.Contains(content, want) {
			t.Errorf("missing %s in:\n%s", want, content)
		}
	}
	if n := strings.Count(content, `tap "hashicorp/tap"`); n != 1 {
		t.Errorf("hashicorp/tap listed %d times, want once:\n%s", n, content)
	}
}
