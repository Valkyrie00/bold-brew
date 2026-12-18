package services

import (
	"os"
	"path/filepath"
	"testing"

	"bbrew/internal/models"
)

type tapStub struct {
	DataProviderInterface
	pkgs []models.Package
}

func (t tapStub) GetTapPackages([]models.BrewfileEntry, map[string]models.Package, bool) ([]models.Package, error) {
	return t.pkgs, nil
}

func TestFetchTapPackagesKeepsShortNameClash(t *testing.T) {
	brewfile := filepath.Join(t.TempDir(), "Brewfile")
	if err := os.WriteFile(brewfile, []byte("tap \"acme/tools\"\nbrew \"acme/tools/git\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &AppService{
		brewfilePath: brewfile,
		brewfileTaps: []string{"acme/tools"},
		dataProvider: tapStub{pkgs: []models.Package{{Name: "git", FullName: "acme/tools/git"}}},
	}

	got := s.fetchTapPackages([]models.Package{{Name: "git", FullName: "git"}})

	if len(got) != 1 || got[0].FullName != "acme/tools/git" {
		t.Fatalf("got %+v, want the tap package", got)
	}
}
