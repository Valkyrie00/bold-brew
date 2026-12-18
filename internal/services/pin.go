package services

import (
	"fmt"

	"bbrew/internal/models"
)

// pinnedSkipReason explains why update and remove leave a pinned package alone.
const pinnedSkipReason = "pinned: press t to unpin"

// pinPlan decides what the pin key does for pkgs: it unpins when every
// pinnable package is already pinned and pins otherwise. targets holds the
// packages whose state changes; packages that cannot be pinned (not
// installed, Flatpak, Mac App Store) are left out.
func pinPlan(pkgs []models.Package) (pin bool, targets []models.Package) {
	var pinnable []models.Package
	for _, pkg := range pkgs {
		if pkg.IsPinnable() {
			pinnable = append(pinnable, pkg)
		}
	}

	for _, pkg := range pinnable {
		if !pkg.Pinned {
			pin = true
			break
		}
	}

	for _, pkg := range pinnable {
		if pkg.Pinned != pin {
			targets = append(targets, pkg)
		}
	}
	return pin, targets
}

// skipUpdateOrPinned reports whether update (u) leaves pkg alone.
func skipUpdateOrPinned(pkg models.Package) bool {
	return !pkg.LocallyInstalled || pkg.Type == models.PackageTypeMas || pkg.Pinned
}

// skipRemoveOrPinned reports whether remove (r) leaves pkg alone.
func skipRemoveOrPinned(pkg models.Package) bool {
	return !pkg.LocallyInstalled || pkg.Pinned
}

// setPinned pins or unpins one Homebrew package.
func (s *InputService) setPinned(pkg models.Package, pin bool) error {
	if pin {
		return s.brewService.PinPackage(pkg, s.outputWriter())
	}
	return s.brewService.UnpinPackage(pkg, s.outputWriter())
}

// handlePinEvent is called when the user presses the pin key (t). It toggles
// the pin of the package under the cursor, or of the selected packages.
func (s *InputService) handlePinEvent() {
	if s.appService.hasSelection() {
		pin, targets := pinPlan(s.appService.selectedPackages())
		if len(targets) == 0 {
			s.layout.GetNotifier().ShowWarning("No selected packages can be pinned (only installed Homebrew packages)")
			return
		}
		verb, actionVerb, tag, state := "Pin", "Pinning", "PIN", "pinned"
		if !pin {
			verb, actionVerb, tag, state = "Unpin", "Unpinning", "UNPIN", "unpinned"
		}
		s.runSelected(batchOperation{
			actionVerb:    actionVerb,
			actionTag:     tag,
			skipCondition: func(pkg models.Package) bool { return !pkg.IsPinnable() || pkg.Pinned == pin },
			skipReason:    "not an installed Homebrew package, or already " + state,
			execute:       func(pkg models.Package) error { return s.setPinned(pkg, pin) },
		}, verb)
		return
	}

	info, ok := s.appService.packageAtCursor()
	if !ok {
		return
	}
	if !info.IsPinnable() {
		s.layout.GetNotifier().ShowWarning("Only installed Homebrew packages can be pinned")
		return
	}

	pin := !info.Pinned
	s.layout.GetOutput().Clear()
	go func() {
		err := s.setPinned(info, pin)
		s.appService.app.QueueUpdateDraw(func() {
			switch {
			case err != nil && pin:
				s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to pin %s (casks need Homebrew 5.1.12+)", info.Label()))
			case err != nil:
				s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to unpin %s", info.Label()))
			case pin:
				s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Pinned %s at %s: updates skip it", info.Label(), installedVersion(info)))
			default:
				s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Unpinned %s", info.Label()))
			}
		})
		if err == nil {
			s.appService.forceRefreshResults()
		}
	}()
}

// installedVersion returns the installed version of a Homebrew package,
// falling back to the latest version when it is unknown.
func installedVersion(pkg models.Package) string {
	switch {
	case pkg.Formula != nil && pkg.Formula.CurrentInstall() != nil:
		return pkg.Formula.CurrentInstall().Version
	case pkg.Cask != nil && pkg.Cask.Installed != nil:
		return *pkg.Cask.Installed
	default:
		return pkg.Version
	}
}
