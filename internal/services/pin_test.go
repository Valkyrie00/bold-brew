package services

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

func pkgNames(pkgs []models.Package) []string {
	names := make([]string, 0, len(pkgs))
	for _, p := range pkgs {
		names = append(names, p.Name)
	}
	return names
}

func TestPinPlan(t *testing.T) {
	formula := func(name string, pinned bool) models.Package {
		return models.Package{Name: name, Type: models.PackageTypeFormula, LocallyInstalled: true, Pinned: pinned}
	}
	cask := models.Package{Name: "firefox", Type: models.PackageTypeCask, LocallyInstalled: true}
	notInstalled := models.Package{Name: "wget", Type: models.PackageTypeFormula}
	flatpak := models.Package{Name: "org.gimp.GIMP", Type: models.PackageTypeFlatpak, LocallyInstalled: true}
	mas := models.Package{Name: "497799835", Type: models.PackageTypeMas, LocallyInstalled: true}

	tests := []struct {
		name        string
		pkgs        []models.Package
		wantPin     bool
		wantTargets []string
	}{
		{"unpinned formula is pinned", []models.Package{formula("hello", false)}, true, []string{"hello"}},
		{"pinned formula is unpinned", []models.Package{formula("hello", true)}, false, []string{"hello"}},
		{"cask is pinnable", []models.Package{cask}, true, []string{"firefox"}},
		{"mixed: pin the unpinned ones only", []models.Package{formula("a", true), formula("b", false), cask}, true, []string{"b", "firefox"}},
		{"all pinned: unpin all", []models.Package{formula("a", true), formula("b", true)}, false, []string{"a", "b"}},
		{"non-pinnable packages are left out", []models.Package{notInstalled, flatpak, mas, formula("a", true)}, false, []string{"a"}},
		{"nothing pinnable", []models.Package{notInstalled, flatpak, mas}, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pin, targets := pinPlan(tt.pkgs)
			if pin != tt.wantPin {
				t.Errorf("pin = %v, want %v", pin, tt.wantPin)
			}
			if got := pkgNames(targets); !slices.Equal(got, tt.wantTargets) {
				t.Errorf("targets = %v, want %v", got, tt.wantTargets)
			}
		})
	}
}

// brew upgrade skips pinned packages and brew uninstall refuses them, so the
// update and remove actions must skip them too instead of failing.
func TestPinnedPackagesAreSkipped(t *testing.T) {
	pinned := models.Package{Name: "hello", Type: models.PackageTypeFormula, LocallyInstalled: true, Pinned: true}
	unpinned := models.Package{Name: "hello", Type: models.PackageTypeFormula, LocallyInstalled: true}

	if !skipUpdateOrPinned(pinned) || !skipRemoveOrPinned(pinned) {
		t.Error("a pinned package is not skipped by update or remove")
	}
	if skipUpdateOrPinned(unpinned) || skipRemoveOrPinned(unpinned) {
		t.Error("an unpinned installed package is skipped by update or remove")
	}
	mas := models.Package{Name: "1", Type: models.PackageTypeMas, LocallyInstalled: true}
	if !skipUpdateOrPinned(mas) {
		t.Error("Mac App Store apps must still be skipped by update")
	}
}

func TestPinnedFromBrewJSON(t *testing.T) {
	// Trimmed from `brew info --installed --json=v2` (Homebrew 7.0.21).
	raw := `{"formulae":[{"name":"hello","full_name":"hello","pinned":true,"installed":[{"version":"2.12.3"}]}],
	         "casks":[{"token":"firefox","full_token":"firefox","installed":"140.0","version":"141.0","pinned":true}]}`
	var resp installedV2Response
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatal(err)
	}

	f := models.NewPackageFromFormula(&resp.Formulae[0])
	c := models.NewPackageFromCask(&resp.Casks[0])
	if !f.Pinned || !c.Pinned {
		t.Errorf("pinned not carried over: formula %v, cask %v", f.Pinned, c.Pinned)
	}
	if got := installedVersion(f); got != "2.12.3" {
		t.Errorf("formula installed version = %q, want 2.12.3", got)
	}
	if got := installedVersion(c); got != "140.0" {
		t.Errorf("cask installed version = %q, want 140.0", got)
	}
}

// t is bound to the pin action, and a package that cannot be pinned only
// gets a warning (no brew command runs, so no brew service is needed).
func TestPinKeyOnNonPinnablePackage(t *testing.T) {
	packages := []models.Package{{Name: "wget", Type: models.PackageTypeFormula}}
	layout := ui.NewLayout(theme.NewTheme())
	app := &AppService{layout: layout, packages: &packages, filteredPackages: &packages, vulnsService: NewVulnsService()}
	s := NewInputService(app, nil, nil).(*InputService)
	layout.GetTable().View().Select(1, 0)

	if s.HandleKeyEventInput(tcell.NewEventKey(tcell.KeyRune, 't', tcell.ModNone)) != nil {
		t.Fatal("t was not handled")
	}
	if got := strings.TrimSpace(layout.GetNotifier().View().GetText(true)); got != "Only installed Homebrew packages can be pinned" {
		t.Errorf("notifier = %q", got)
	}
}
