package components

import (
	"bbrew/internal/models"
	"bbrew/internal/ui/theme"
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
