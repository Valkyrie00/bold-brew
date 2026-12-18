package components

import (
	"bbrew/internal/models"
	"bbrew/internal/ui/theme"
	"slices"
	"strings"
	"testing"
)

func TestDetailsShowVulnerabilitySeverity(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Formula: &models.Formula{Name: "pkg"}},
		[]models.Vulnerability{
			{ID: "CVE-2026-0001", Severity: "CRITICAL"},
			{ID: "CVE-2026-0002", Severity: "HIGH"},
			{ID: "CVE-2026-0003", Severity: "MEDIUM"},
			{ID: "GHSA-xxxx", Severity: "LOW"},
		})

	shown := d.View().GetText(true) // text as rendered, without color tags
	for _, want := range []string{"[CRITICAL] CVE-2026-0001", "[HIGH] CVE-2026-0002", "[MEDIUM] CVE-2026-0003", "[LOW] GHSA-xxxx"} {
		if !strings.Contains(shown, want) {
			t.Errorf("details do not show %q:\n%s", want, shown)
		}
	}
}

func TestDetailsSortVulnerabilitiesBySeverity(t *testing.T) {
	vulns := []models.Vulnerability{
		{ID: "low-1", Severity: "LOW"},
		{ID: "unknown-1", Severity: ""},
		{ID: "critical-1", Severity: "CRITICAL"},
		{ID: "medium-1", Severity: "MEDIUM"},
		{ID: "high-1", Severity: "HIGH"},
		{ID: "moderate-1", Severity: "MODERATE"},
		{ID: "critical-2", Severity: "critical"},
	}
	original := slices.Clone(vulns)

	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Formula: &models.Formula{Name: "pkg"}}, vulns)
	shown := d.View().GetText(true)

	want := []string{"critical-1", "critical-2", "high-1", "medium-1", "moderate-1", "low-1", "unknown-1"}
	last := -1
	for _, id := range want {
		i := strings.Index(shown, id)
		if i < last {
			t.Fatalf("%s is out of order, want %v:\n%s", id, want, shown)
		}
		last = i
	}

	if !slices.Equal(vulns, original) {
		t.Error("SetContent reordered the caller's slice, which is shared with the vulns cache")
	}
}

func TestDetailsEscapeVulnerabilityText(t *testing.T) {
	d := NewDetails(theme.NewTheme())
	d.SetContent(&models.Package{Name: "pkg", Type: models.PackageTypeFormula, Formula: &models.Formula{Name: "pkg"}},
		[]models.Vulnerability{{ID: "CVE-2026-0001", Severity: "HIGH", Summary: "Overflow in [parser] when [red]reading"}})

	shown := d.View().GetText(true)
	if !strings.Contains(shown, "Overflow in [parser] when [red]reading") {
		t.Errorf("summary brackets were dropped:\n%s", shown)
	}
}
