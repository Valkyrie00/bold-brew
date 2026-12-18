package services

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"bbrew/internal/models"
)

func TestPackageArgsUseTapQualifiedName(t *testing.T) {
	tests := []struct {
		name string
		pkg  models.Package
		verb string
		want []string
	}{
		{"resolved tap formula", models.Package{Name: "consul-template", FullName: "hashicorp/tap/consul-template", Type: models.PackageTypeFormula}, "install", []string{"install", "hashicorp/tap/consul-template"}},
		{"core formula", models.Package{Name: "wget", FullName: "wget", Type: models.PackageTypeFormula}, "uninstall", []string{"uninstall", "wget"}},
		{"placeholder", models.Package{Name: "hashicorp/tap/terraform", Type: models.PackageTypeFormula}, "upgrade", []string{"upgrade", "hashicorp/tap/terraform"}},
		{"tap cask", models.Package{Name: "tool", FullName: "acme/tools/tool", Type: models.PackageTypeCask}, "install", []string{"install", "--cask", "acme/tools/tool"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := brewCommand(packageArgs(tt.verb, tt.pkg)...).Args[1:]
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("brew args = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelectionSurvivesPlaceholderRefresh(t *testing.T) {
	placeholder := models.Package{Name: "hashicorp/tap/consul-template", Type: models.PackageTypeFormula}
	resolved := models.Package{Name: "consul-template", FullName: "hashicorp/tap/consul-template", Type: models.PackageTypeFormula}
	core := models.Package{Name: "consul-template", FullName: "consul-template", Type: models.PackageTypeFormula}

	s := &AppService{}
	s.toggleSelected(placeholder)

	if !s.isSelected(resolved) {
		t.Fatal("selection was lost when the placeholder was resolved")
	}
	if s.isSelected(core) {
		t.Fatal("the core formula sharing the short name was selected")
	}
}

type brewfileStub struct {
	DataProviderInterface
	cached   []models.Package
	formulae map[string]bool
}

func (b brewfileStub) FetchInstalledCaskNames() map[string]bool    { return map[string]bool{} }
func (b brewfileStub) FetchInstalledFormulaNames() map[string]bool { return b.formulae }
func (b brewfileStub) GetCachedTapPackages([]models.BrewfileEntry, map[string]models.Package) []models.Package {
	return b.cached
}

type noFlatpak struct{ FlatpakServiceInterface }

func (noFlatpak) IsFlatpakInstalled() bool { return false }

type noMas struct{ MasServiceInterface }

func (noMas) IsMasInstalled() bool { return false }

func TestPlaceholderShowsInstalledStatus(t *testing.T) {
	brewfile := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(brewfile, []byte("tap \"hashicorp/tap\"\nbrew \"hashicorp/tap/consul-template\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &AppService{
		brewfilePath:     brewfile,
		packages:         &[]models.Package{},
		brewfilePackages: &[]models.Package{},
		flatpakService:   noFlatpak{},
		masService:       noMas{},
		dataProvider: brewfileStub{
			cached:   []models.Package{placeholderPackage("hashicorp/tap/consul-template", models.PackageTypeFormula, "Loading package info...")},
			formulae: map[string]bool{"hashicorp/tap/consul-template": true}, // brew list --full-name
		},
	}

	if err := s.loadBrewfilePackages(false); err != nil {
		t.Fatal(err)
	}

	got := *s.brewfilePackages
	if len(got) != 1 || !got[0].LocallyInstalled {
		t.Fatalf("got %+v, want one installed placeholder", got)
	}
	if !reflect.DeepEqual(s.brewfileTaps, []string{"hashicorp/tap"}) {
		t.Fatalf("brewfileTaps = %v, want [hashicorp/tap]", s.brewfileTaps)
	}
}

func TestRefreshDoesNotRewriteBrewfileTaps(t *testing.T) {
	brewfile := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(brewfile, []byte("tap \"hashicorp/tap\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	taps := []string{"hashicorp/tap"}
	s := &AppService{
		brewfilePath:     brewfile,
		brewfileTaps:     taps,
		packages:         &[]models.Package{},
		brewfilePackages: &[]models.Package{},
		flatpakService:   noFlatpak{},
		masService:       noMas{},
		dataProvider:     brewfileStub{formulae: map[string]bool{}},
	}

	if err := s.loadBrewfilePackages(true); err != nil {
		t.Fatal(err)
	}

	if &s.brewfileTaps[0] != &taps[0] {
		t.Fatal("a refresh reassigned brewfileTaps, which fetchTapPackages reads without the lock")
	}
}
