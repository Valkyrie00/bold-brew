package services

import (
	"fmt"
	"strings"

	"bbrew/internal/models"
)

// maxListedPackages caps how many names the bulk confirmation modal lists.
const maxListedPackages = 8

// selectionKey identifies a package independently of its row, so a selection
// survives searching, filtering, sorting and data refreshes. It uses the
// brew name, so a Brewfile placeholder keeps its selection once resolved.
func selectionKey(pkg models.Package) string {
	return string(pkg.Type) + ":" + pkg.BrewName()
}

// The selection is only read and written on the UI goroutine.

func (s *AppService) hasSelection() bool { return len(s.selected) > 0 }

// isSelected skips building the key when nothing is selected, since it runs for every table row.
func (s *AppService) isSelected(pkg models.Package) bool {
	return s.hasSelection() && s.selected[selectionKey(pkg)]
}

func (s *AppService) toggleSelected(pkg models.Package) {
	key := selectionKey(pkg)
	if s.selected[key] {
		delete(s.selected, key)
		return
	}
	if s.selected == nil {
		s.selected = make(map[string]bool)
	}
	s.selected[key] = true
}

// clearSelection drops the selection and removes its highlight from the table.
func (s *AppService) clearSelection() {
	if !s.hasSelection() {
		return
	}
	s.selected = nil
	for i := range *s.filteredPackages {
		s.layout.GetTable().HighlightRow(i+1, false)
	}
	s.updateCounter()
}

// selectedPackages returns the selected packages in source list order,
// including ones currently hidden by a search or filter.
func (s *AppService) selectedPackages() []models.Package {
	s.mu.RLock()
	defer s.mu.RUnlock()

	source := s.packages
	if s.IsBrewfileMode() {
		source = s.brewfilePackages
	}

	seen := make(map[string]bool)
	var result []models.Package
	for _, pkg := range *source {
		key := selectionKey(pkg)
		if s.selected[key] && !seen[key] {
			seen[key] = true
			result = append(result, pkg)
		}
	}
	return result
}

// handleToggleSelectionEvent toggles the selection of the current row and moves
// the cursor down, so consecutive packages can be selected by pressing Space repeatedly.
func (s *InputService) handleToggleSelectionEvent() {
	table := s.layout.GetTable().View()
	row, _ := table.GetSelection()
	if row <= 0 || row-1 >= len(*s.appService.filteredPackages) {
		return
	}
	pkg := (*s.appService.filteredPackages)[row-1]
	s.appService.toggleSelected(pkg)
	s.layout.GetTable().HighlightRow(row, s.appService.isSelected(pkg))
	s.appService.updateCounter()

	if row < len(*s.appService.filteredPackages) {
		table.Select(row+1, 0)
	}
}

func (s *InputService) installPackage(pkg models.Package) error {
	switch pkg.Type {
	case models.PackageTypeFlatpak:
		// Installs go to the user installation, which needs a user-level
		// flathub remote. Brewfile mode adds it at load; the normal list
		// may not have it yet.
		if err := s.flatpakService.EnsureFlathubRemote(s.outputWriter()); err != nil {
			return err
		}
		return s.flatpakService.InstallPackage(pkg, s.outputWriter())
	case models.PackageTypeMas:
		return s.appService.masService.InstallApp(pkg, s.outputWriter())
	default:
		return s.brewService.InstallPackage(pkg, s.outputWriter())
	}
}

func (s *InputService) removePackage(pkg models.Package) error {
	switch pkg.Type {
	case models.PackageTypeFlatpak:
		return s.flatpakService.RemovePackage(pkg, s.outputWriter())
	case models.PackageTypeMas:
		return s.appService.masService.RemoveApp(pkg, s.outputWriter())
	default:
		return s.brewService.RemovePackage(pkg, s.outputWriter())
	}
}

func (s *InputService) updatePackage(pkg models.Package) error {
	switch pkg.Type {
	case models.PackageTypeFlatpak:
		return s.flatpakService.UpdatePackage(pkg, s.outputWriter())
	case models.PackageTypeMas:
		// MAS apps are updated through the App Store; no CLI update supported
		return nil
	default:
		return s.brewService.UpdatePackage(pkg, s.outputWriter())
	}
}

func (s *InputService) handleSelectedInstall() {
	s.runSelected(batchOperation{
		actionVerb:    "Installing",
		actionTag:     "INSTALL",
		skipCondition: func(pkg models.Package) bool { return pkg.LocallyInstalled },
		skipReason:    "already installed",
		execute:       s.installPackage,
	}, "Install")
}

func (s *InputService) handleSelectedRemove() {
	s.runSelected(batchOperation{
		actionVerb:    "Removing",
		actionTag:     "REMOVE",
		skipCondition: func(pkg models.Package) bool { return !pkg.LocallyInstalled },
		skipReason:    "not installed",
		execute:       s.removePackage,
	}, "Remove")
}

func (s *InputService) handleSelectedUpdate() {
	s.runSelected(batchOperation{
		actionVerb: "Updating",
		actionTag:  "UPDATE",
		skipCondition: func(pkg models.Package) bool {
			return !pkg.LocallyInstalled || pkg.Type == models.PackageTypeMas
		},
		skipReason: "not installed or not updatable",
		execute:    s.updatePackage,
	}, "Update")
}

// runSelected confirms and runs op over the selected packages it applies to.
func (s *InputService) runSelected(op batchOperation, verb string) {
	var packages []models.Package
	var names []string
	for _, pkg := range s.appService.selectedPackages() {
		if !op.skipCondition(pkg) {
			packages = append(packages, pkg)
			names = append(names, pkg.Label())
		}
	}

	if len(packages) == 0 {
		s.layout.GetNotifier().ShowWarning(fmt.Sprintf("No selected packages to process (%s)", op.skipReason))
		return
	}

	if len(names) > maxListedPackages {
		names = append(names[:maxListedPackages], fmt.Sprintf("and %d more", len(names)-maxListedPackages))
	}
	message := fmt.Sprintf("%s %d selected package(s)?\n\n%s", verb, len(packages), strings.Join(names, "\n"))

	execute := op.execute
	started := false
	op.execute = func(pkg models.Package) error {
		if !started {
			started = true
			// Clear only once the user has confirmed, so cancelling keeps the selection.
			s.appService.app.QueueUpdateDraw(s.appService.clearSelection)
		}
		return execute(pkg)
	}
	s.runBatch(packages, op, message)
}
