package services

import (
	"bbrew/internal/models"
	"testing"
)

func TestApplyPlatformFilter(t *testing.T) {
	macOnly := &models.Cask{Token: "0-ad", SupportedPlatforms: []string{"tahoe", "arm64_tahoe"}}
	installedMacOnly := &models.Cask{Token: "kept", SupportedPlatforms: []string{"tahoe"}}
	linuxToo := &models.Cask{Token: "1password-cli", SupportedPlatforms: []string{"tahoe", "x86_64_linux"}}

	installed := models.NewPackageFromCask(installedMacOnly)
	installed.LocallyInstalled = true
	packages := []models.Package{
		models.NewPackageFromCask(macOnly),
		models.NewPackageFromCask(linuxToo),
		installed,
		{Name: "hello", Type: models.PackageTypeFormula},
	}

	off := &AppService{goos: "linux"}
	if got := len(*off.applyPlatformFilter(&packages)); got != len(packages) {
		t.Fatalf("toggle off: got %d packages, want all %d", got, len(packages))
	}

	on := &AppService{goos: "linux", hideOtherOS: true}
	got := *on.applyPlatformFilter(&packages)
	var names []string
	for _, p := range got {
		names = append(names, p.Name)
	}
	if len(got) != 3 || names[0] != "1password-cli" || names[1] != "kept" || names[2] != "hello" {
		t.Fatalf("toggle on (linux): got %v, want [1password-cli kept hello]", names)
	}
}
