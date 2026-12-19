package services

import (
	"slices"
	"testing"

	"bbrew/internal/models"
)

func packageNames(list []models.Package) []string {
	names := make([]string, len(list))
	for i, pkg := range list {
		names[i] = pkg.Name
	}
	return names
}

func TestApplySortOrder(t *testing.T) {
	packages := []models.Package{
		{Name: "Zed", Type: models.PackageTypeCask, Analytics90dDownloads: 50},
		{Name: "wget", Type: models.PackageTypeFormula, Analytics90dDownloads: 300},
		{Name: "org.gimp.GIMP", Type: models.PackageTypeFlatpak},
		{Name: "497799835", Type: models.PackageTypeMas},
		{Name: "curl", Type: models.PackageTypeFormula, Analytics90dDownloads: 500},
		{Name: "firefox", Type: models.PackageTypeCask, Analytics90dDownloads: 100},
	}

	tests := []struct {
		sort models.SortMode
		want []string
	}{
		{models.SortNone, []string{"Zed", "wget", "org.gimp.GIMP", "497799835", "curl", "firefox"}},
		// Ties at 0 downloads are broken by name: 497799835 before org.gimp.GIMP
		{models.SortByDownloads, []string{"curl", "wget", "firefox", "Zed", "497799835", "org.gimp.GIMP"}},
		{models.SortByName, []string{"497799835", "curl", "firefox", "org.gimp.GIMP", "wget", "Zed"}},
		{models.SortByType, []string{"curl", "wget", "firefox", "Zed", "497799835", "org.gimp.GIMP"}},
	}

	for _, tt := range tests {
		t.Run(tt.sort.String(), func(t *testing.T) {
			list := slices.Clone(packages)
			s := &AppService{activeSort: tt.sort}
			s.applySortOrder(list)

			got, want := packageNames(list), tt.want
			if !slices.Equal(got, want) {
				t.Errorf("applySortOrder(%s) = %v, want %v", tt.sort, got, want)
			}
		})
	}
}

func TestFilterPackages_DoesNotReorderSource(t *testing.T) {
	packages := []models.Package{
		{Name: "wget", Type: models.PackageTypeFormula},
		{Name: "firefox", Type: models.PackageTypeCask},
		{Name: "curl", Type: models.PackageTypeFormula},
	}
	original := packageNames(packages)

	for _, mode := range []models.SortMode{models.SortByName, models.SortByType} {
		s := &AppService{packages: &packages, activeSort: mode}
		_ = s.filterPackages("")

		if got := packageNames(packages); !slices.Equal(got, original) {
			t.Fatalf("filterPackages with %s reordered the source list: got %v, want %v", mode, got, original)
		}
	}

	s := &AppService{packages: &packages, activeSort: models.SortNone}
	if got := packageNames(s.filterPackages("")); !slices.Equal(got, original) {
		t.Errorf("SortNone after sorting = %v, want original order %v", got, original)
	}
}

// MAS and Flatpak rows show their app name, so sorting by name uses it too
// instead of the numeric or reverse-DNS ID.
func TestApplySortOrder_ByNameUsesShownName(t *testing.T) {
	list := []models.Package{
		{Name: "wget", Type: models.PackageTypeFormula},
		{Name: "com.heroicgameslauncher.hgl", DisplayName: "Heroic", Type: models.PackageTypeFlatpak},
		{Name: "497799835", DisplayName: "Xcode", Type: models.PackageTypeMas},
		{Name: "org.gnome.Calculator", DisplayName: "Calculator", Type: models.PackageTypeFlatpak},
		{Name: "firefox", Type: models.PackageTypeCask},
	}
	s := &AppService{activeSort: models.SortByName}
	s.applySortOrder(list)

	got := make([]string, len(list))
	for i := range list {
		got[i] = list[i].Label()
	}
	if want := []string{"Calculator", "firefox", "Heroic", "wget", "Xcode"}; !slices.Equal(got, want) {
		t.Errorf("sorted by name = %v, want %v", got, want)
	}
}

func TestApplyFilter_Flatpaks(t *testing.T) {
	packages := []models.Package{
		{Name: "wget", Type: models.PackageTypeFormula},
		{Name: "com.heroicgameslauncher.hgl", Type: models.PackageTypeFlatpak},
		{Name: "firefox", Type: models.PackageTypeCask},
		{Name: "org.gnome.Calculator", Type: models.PackageTypeFlatpak},
	}
	s := &AppService{activeFilter: FilterFlatpaks}

	if got := packageNames(*s.applyFilter(&packages)); !slices.Equal(got, []string{"com.heroicgameslauncher.hgl", "org.gnome.Calculator"}) {
		t.Errorf("Flatpak filter = %v, want only the two Flatpaks", got)
	}
}

// The normal list starts sorted by downloads (most used first); a Brewfile, a
// curated list whose Flatpak/mas/tap entries have no download counts, by name.
func TestDefaultSortMode(t *testing.T) {
	s := NewAppService().(*AppService)
	if s.activeSort != models.SortByDownloads {
		t.Errorf("normal mode starts with %v, want Downloads", s.activeSort)
	}
	s.SetBrewfilePath("/tmp/Brewfile")
	if s.activeSort != models.SortByName {
		t.Errorf("Brewfile mode starts with %v, want Name", s.activeSort)
	}
}

// Packages with the same download count keep a stable order across refreshes.
func TestSortByDownloadsIsStableForTies(t *testing.T) {
	base := []models.Package{
		{Name: "zeta", Type: models.PackageTypeFlatpak},
		{Name: "alpha", Type: models.PackageTypeFlatpak},
		{Name: "top", Type: models.PackageTypeFormula, Analytics90dDownloads: 10},
		{Name: "mid", Type: models.PackageTypeFlatpak},
	}
	s := &AppService{activeSort: models.SortByDownloads}
	for i := 0; i < 20; i++ {
		list := slices.Clone(base)
		slices.Reverse(list[:i%len(list)])
		s.applySortOrder(list)
		if got := packageNames(list); !slices.Equal(got, []string{"top", "alpha", "mid", "zeta"}) {
			t.Fatalf("run %d: order = %v", i, got)
		}
	}
}
