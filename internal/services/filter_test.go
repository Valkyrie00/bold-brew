package services

import (
	"bbrew/internal/models"
	"testing"
)

func TestApplyFilterNotInstalled(t *testing.T) {
	packages := []models.Package{
		{Name: "git", LocallyInstalled: true},
		{Name: "jq"},
		{Name: "firefox", Type: models.PackageTypeCask, LocallyInstalled: true, Outdated: true},
		{Name: "cowsay"},
	}
	s := &AppService{activeFilter: FilterNotInstalled}

	got := *s.applyFilter(&packages)

	if len(got) != 2 || got[0].Name != "jq" || got[1].Name != "cowsay" {
		t.Fatalf("FilterNotInstalled = %+v, want jq and cowsay", got)
	}
}

// FilterInstalled and FilterNotInstalled split the list without overlap.
func TestInstalledAndNotInstalledFiltersPartitionTheList(t *testing.T) {
	packages := []models.Package{
		{Name: "a", LocallyInstalled: true},
		{Name: "b"},
		{Name: "c", LocallyInstalled: true},
	}
	installed := len(*(&AppService{activeFilter: FilterInstalled}).applyFilter(&packages))
	notInstalled := len(*(&AppService{activeFilter: FilterNotInstalled}).applyFilter(&packages))

	if installed+notInstalled != len(packages) || installed != 2 {
		t.Fatalf("installed=%d notInstalled=%d, want 2 and 1", installed, notInstalled)
	}
}
