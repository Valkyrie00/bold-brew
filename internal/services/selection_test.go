package services

import (
	"testing"

	"bbrew/internal/models"
)

func TestSelectedPackages(t *testing.T) {
	packages := []models.Package{
		{Name: "a", Type: models.PackageTypeFormula},
		{Name: "docker", Type: models.PackageTypeFormula},
		{Name: "docker", Type: models.PackageTypeCask},
		{Name: "z", Type: models.PackageTypeFormula},
	}
	s := &AppService{packages: &packages}

	// Toggle out of order; results must follow source order and keep types apart.
	s.toggleSelected(packages[3])
	s.toggleSelected(packages[2])
	s.toggleSelected(packages[0])
	s.toggleSelected(packages[0])

	got := s.selectedPackages()
	if len(got) != 2 || got[0].Type != models.PackageTypeCask || got[1].Name != "z" {
		t.Fatalf("unexpected selection: %+v", got)
	}
}
