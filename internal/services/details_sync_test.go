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

// Changing the sort keeps the cursor on the same row, where another package
// now is. The details panel must show that package, since i/r/u act on it.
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

	row, _ := s.layout.GetTable().View().GetSelection()
	selected := (*s.filteredPackages)[row-1].Name
	if selected != "zzz-popular" {
		t.Fatalf("setup: selected row %d holds %s, want zzz-popular", row, selected)
	}
	if !detailsShow(s, "zzz-popular") || detailsShow(s, "aaa-rare") {
		t.Fatalf("details show %q, want the selected package zzz-popular",
			s.layout.GetDetails().View().GetText(true))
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
