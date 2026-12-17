package services

import (
	"io"
	"testing"

	"bbrew/internal/models"
)

// fakeFlatpak is a FlatpakServiceInterface with a fixed catalog and install list.
type fakeFlatpak struct {
	available bool
	catalog   map[string]models.Package
	installed map[string]bool
}

func (f *fakeFlatpak) IsFlatpakInstalled() bool                       { return f.available }
func (f *fakeFlatpak) EnsureFlathubRemote(io.Writer) error            { return nil }
func (f *fakeFlatpak) GetInstalledPackages() (map[string]bool, error) { return f.installed, nil }
func (f *fakeFlatpak) GetRemoteMetadata() (map[string]models.Package, error) {
	return f.catalog, nil
}
func (f *fakeFlatpak) InstallPackage(models.Package, io.Writer) error { return nil }
func (f *fakeFlatpak) RemovePackage(models.Package, io.Writer) error  { return nil }
func (f *fakeFlatpak) UpdatePackage(models.Package, io.Writer) error  { return nil }
func (f *fakeFlatpak) UpdateAllPackages(io.Writer) error              { return nil }

func flathubApp(id, name string) models.Package {
	return models.Package{Name: id, DisplayName: name, Type: models.PackageTypeFlatpak}
}

func TestLoadFlatpakPackagesMarksInstalledAndKeepsAppsNotOnFlathub(t *testing.T) {
	s := &AppService{flatpakService: &fakeFlatpak{
		available: true,
		catalog: map[string]models.Package{
			"com.heroicgameslauncher.hgl": flathubApp("com.heroicgameslauncher.hgl", "Heroic"),
			"org.gnome.Calculator":        flathubApp("org.gnome.Calculator", "Calculator"),
		},
		installed: map[string]bool{"org.gnome.Calculator": true, "org.fedoraproject.MediaWriter": true},
	}}

	got := map[string]models.Package{}
	for _, p := range s.loadFlatpakPackages() {
		got[p.Name] = p
	}

	if len(got) != 3 {
		t.Fatalf("got %d apps, want 3: %v", len(got), got)
	}
	if got["com.heroicgameslauncher.hgl"].LocallyInstalled || !got["org.gnome.Calculator"].LocallyInstalled {
		t.Errorf("install status wrong: %+v", got)
	}
	if mw := got["org.fedoraproject.MediaWriter"]; !mw.LocallyInstalled || mw.Type != models.PackageTypeFlatpak {
		t.Errorf("installed app missing from Flathub = %+v, want an installed Flatpak entry", mw)
	}
}

func TestLoadFlatpakPackagesWithoutFlatpakData(t *testing.T) {
	s := &AppService{flatpakService: &fakeFlatpak{available: true}}
	if got := s.loadFlatpakPackages(); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestWithFlatpaksReplacesOldFlatpaksAndSortsByName(t *testing.T) {
	list := []models.Package{
		{Name: "git", Type: models.PackageTypeFormula},
		{Name: "org.old.App", Type: models.PackageTypeFlatpak},
		{Name: "zoom", Type: models.PackageTypeCask},
	}
	flatpaks := []models.Package{flathubApp("org.gnome.Calculator", "Calculator"), flathubApp("com.heroicgameslauncher.hgl", "Heroic")}

	got := *withFlatpaks(list, flatpaks)

	var names []string
	for _, p := range got {
		names = append(names, p.Name)
	}
	want := []string{"com.heroicgameslauncher.hgl", "git", "org.gnome.Calculator", "zoom"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v, want %v", names, want)
		}
	}
}

func TestBrowsesFlatpaks(t *testing.T) {
	with := &AppService{flatpakService: &fakeFlatpak{available: true}}
	without := &AppService{flatpakService: &fakeFlatpak{available: false}}
	brewfile := &AppService{flatpakService: &fakeFlatpak{available: true}, brewfilePath: "/tmp/Brewfile"}

	if !with.browsesFlatpaks() || without.browsesFlatpaks() || brewfile.browsesFlatpaks() {
		t.Fatalf("browsesFlatpaks: with=%v without=%v brewfile=%v, want true false false",
			with.browsesFlatpaks(), without.browsesFlatpaks(), brewfile.browsesFlatpaks())
	}
}

func TestParseFlatpakRemoteLs(t *testing.T) {
	out := "com.heroicgameslauncher.hgl\tHeroic\tv2.22.4\tPlay Epic, GOG and Amazon Games\n" +
		"org.example.NoName\t\t1.0\t\n\n"

	got := parseFlatpakRemoteLs(out)

	if h := got["com.heroicgameslauncher.hgl"]; h.DisplayName != "Heroic" || h.Version != "v2.22.4" ||
		h.Description != "Play Epic, GOG and Amazon Games" || h.Type != models.PackageTypeFlatpak {
		t.Errorf("heroic = %+v", h)
	}
	if n := got["org.example.NoName"]; n.DisplayName != "org.example.NoName" {
		t.Errorf("app without a name: DisplayName = %q, want the app ID", n.DisplayName)
	}
	if len(got) != 2 {
		t.Errorf("got %d apps, want 2 (blank lines skipped)", len(got))
	}
}
