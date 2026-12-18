package services

import (
	"sort"

	"bbrew/internal/models"
)

// browsesFlatpaks reports whether the normal (non-Brewfile) list includes
// Flathub apps. That needs the flatpak command, so in practice it is Linux.
func (s *AppService) browsesFlatpaks() bool {
	return !s.IsBrewfileMode() && s.flatpakService != nil && s.flatpakService.IsFlatpakInstalled()
}

// loadFlatpakPackages returns the Flathub apps, plus installed apps that are not
// on Flathub, with their install status. It returns nil when neither is known.
// The Flathub catalog is read once and kept in memory; the install status is
// read again on every call.
func (s *AppService) loadFlatpakPackages() []models.Package {
	catalog, _ := s.flatpakService.GetRemoteMetadata()
	installed, _ := s.flatpakService.GetInstalledPackages()

	packages := make([]models.Package, 0, len(catalog)+len(installed))
	for id, pkg := range catalog {
		pkg.LocallyInstalled = installed[id]
		packages = append(packages, pkg)
	}
	for id := range installed {
		if _, onFlathub := catalog[id]; !onFlathub {
			packages = append(packages, models.Package{
				Name:             id,
				DisplayName:      id,
				Description:      "Flatpak Application",
				Type:             models.PackageTypeFlatpak,
				LocallyInstalled: true,
			})
		}
	}
	if len(packages) == 0 {
		return nil
	}
	return packages
}

// withFlatpaks returns the Homebrew packages of list together with flatpaks,
// sorted by name like the Homebrew list. Flatpaks already in list are
// replaced, so the result never has an app twice.
func withFlatpaks(list []models.Package, flatpaks []models.Package) *[]models.Package {
	merged := make([]models.Package, 0, len(list)+len(flatpaks))
	for _, pkg := range list {
		if pkg.Type != models.PackageTypeFlatpak {
			merged = append(merged, pkg)
		}
	}
	merged = append(merged, flatpaks...)
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].Name < merged[j].Name })
	return &merged
}

// addFlatpaksToList adds the Flathub apps to the package list after startup,
// so reading the catalog (a few seconds) never delays the first screen.
func (s *AppService) addFlatpaksToList() {
	flatpaks := s.loadFlatpakPackages()
	if flatpaks == nil {
		return
	}

	// Applied on the UI goroutine, which owns the package lists
	s.app.QueueUpdateDraw(func() {
		s.packages = withFlatpaks(*s.packages, flatpaks)
		s.search(s.layout.GetSearch().Field().GetText(), false)
	})
}
