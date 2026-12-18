package services

import (
	"strings"
	"testing"

	"bbrew/internal/models"
	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

// newResultsTestApp returns an AppService with a real layout and the given
// packages as the full list, with nothing searched or filtered.
func newResultsTestApp(packages []models.Package) *AppService {
	all := packages
	filtered := []models.Package{}
	return &AppService{
		layout:           ui.NewLayout(theme.NewTheme()),
		packages:         &all,
		filteredPackages: &filtered,
		vulnsService:     NewVulnsService(),
	}
}

func detailsShow(s *AppService, name string) bool {
	return strings.Contains(s.layout.GetDetails().View().GetText(true), name)
}

// selectedName returns the package in the selected row.
func selectedName(t *testing.T, s *AppService) string {
	t.Helper()
	row, _ := s.layout.GetTable().View().GetSelection()
	if row < 1 || row > len(*s.filteredPackages) {
		t.Fatalf("selection on row %d, outside the %d listed packages", row, len(*s.filteredPackages))
	}
	return (*s.filteredPackages)[row-1].Name
}

// Changing the sort keeps the cursor on the same package, now on another row,
// and the details panel shows it, since i/r/u act on the selected row.
func TestDetailsFollowSelectedRowAfterSort(t *testing.T) {
	s := newResultsTestApp([]models.Package{
		{Name: "aaa-rare", Type: models.PackageTypeFormula, Description: "rare", Analytics90dDownloads: 1},
		{Name: "zzz-popular", Type: models.PackageTypeFormula, Description: "popular", Analytics90dDownloads: 1000},
	})

	s.search("", true) // natural order: aaa-rare on row 1
	if !detailsShow(s, "aaa-rare") {
		t.Fatal("setup: details do not show aaa-rare")
	}

	s.activeSort = models.SortByDownloads
	s.search("", false) // what CycleSortMode does

	if row, _ := s.layout.GetTable().View().GetSelection(); row != 2 {
		t.Fatalf("selection on row %d, want 2 (where aaa-rare moved)", row)
	}
	if got := selectedName(t, s); got != "aaa-rare" {
		t.Fatalf("selected row holds %s, want aaa-rare", got)
	}
	if !detailsShow(s, "aaa-rare") || detailsShow(s, "zzz-popular") {
		t.Fatalf("details show %q, want the selected package aaa-rare",
			s.layout.GetDetails().View().GetText(true))
	}
}

// The cursor follows the package from the middle of the list too.
func TestCursorFollowsPackageAcrossSorts(t *testing.T) {
	s := newResultsTestApp([]models.Package{
		{Name: "a", Type: models.PackageTypeFormula, Description: "desc-a", Analytics90dDownloads: 5},
		{Name: "b", Type: models.PackageTypeFormula, Description: "desc-b", Analytics90dDownloads: 1},
		{Name: "c", Type: models.PackageTypeFormula, Description: "desc-c", Analytics90dDownloads: 4},
		{Name: "d", Type: models.PackageTypeFormula, Description: "desc-d", Analytics90dDownloads: 2},
		{Name: "e", Type: models.PackageTypeFormula, Description: "desc-e", Analytics90dDownloads: 3},
	})
	s.search("", true)
	s.layout.GetTable().View().Select(2, 0) // b

	s.activeSort = models.SortByDownloads // a c e d b
	s.search("", false)
	if row, _ := s.layout.GetTable().View().GetSelection(); row != 5 || selectedName(t, s) != "b" {
		t.Fatalf("after sorting by downloads, cursor on row %d (%s), want row 5 (b)", row, selectedName(t, s))
	}

	s.activeSort = models.SortByName // a b c d e
	s.search("", false)
	if row, _ := s.layout.GetTable().View().GetSelection(); row != 2 || selectedName(t, s) != "b" {
		t.Fatalf("after sorting by name, cursor on row %d (%s), want row 2 (b)", row, selectedName(t, s))
	}
	if !detailsShow(s, "desc-b") {
		t.Fatalf("details show %q, want b", s.layout.GetDetails().View().GetText(true))
	}
}

// When the selected package is no longer listed (e.g. removed under a filter),
// the cursor stays on the same row and the details show the package now there.
func TestDetailsFollowRowWhenSelectedPackageIsGone(t *testing.T) {
	s := newResultsTestApp([]models.Package{
		{Name: "one", Type: models.PackageTypeFormula},
		{Name: "two", Type: models.PackageTypeFormula},
		{Name: "three", Type: models.PackageTypeFormula},
	})
	s.search("", true)
	s.layout.GetTable().View().Select(2, 0) // two

	*s.packages = []models.Package{(*s.packages)[0], (*s.packages)[2]} // two was removed
	s.search("", false)

	if row, _ := s.layout.GetTable().View().GetSelection(); row != 2 || selectedName(t, s) != "three" {
		t.Fatalf("cursor on row %d (%s), want row 2 (three)", row, selectedName(t, s))
	}
	if !detailsShow(s, "three") || detailsShow(s, "two") {
		t.Fatalf("details show %q, want three", s.layout.GetDetails().View().GetText(true))
	}
}

// When a refresh shrinks the list below the selected row, the selection moves
// to the last row and the details show that package.
func TestDetailsFollowSelectionWhenListShrinks(t *testing.T) {
	s := newResultsTestApp([]models.Package{
		{Name: "one", Type: models.PackageTypeFormula},
		{Name: "two", Type: models.PackageTypeFormula},
		{Name: "three", Type: models.PackageTypeFormula},
	})
	s.search("", true)
	s.layout.GetTable().View().Select(3, 0)

	*s.packages = (*s.packages)[:1] // two and three were removed
	s.search("", false)

	if row, _ := s.layout.GetTable().View().GetSelection(); row != 1 {
		t.Fatalf("selection on row %d, want 1", row)
	}
	if !detailsShow(s, "one") {
		t.Fatalf("details show %q, want one", s.layout.GetDetails().View().GetText(true))
	}
}
