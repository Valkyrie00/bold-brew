package services

import (
	"io"

	"bbrew/internal/models"
)

// packageOps runs install, remove and update for any package source. It picks
// the tool from the package type, so the TUI and the CLI share the same routing.
type packageOps struct {
	brew    BrewServiceInterface
	flatpak FlatpakServiceInterface
	mas     MasServiceInterface
}

// install installs pkg, writing the tool's output to output.
func (o packageOps) install(pkg models.Package, output io.Writer) error {
	switch pkg.Type {
	case models.PackageTypeFlatpak:
		// Installs go to the user installation, which needs a user-level
		// flathub remote. Brewfile mode adds it at load; the normal list
		// may not have it yet.
		if err := o.flatpak.EnsureFlathubRemote(output); err != nil {
			return err
		}
		return o.flatpak.InstallPackage(pkg, output)
	case models.PackageTypeMas:
		return o.mas.InstallApp(pkg, output)
	default:
		return o.brew.InstallPackage(pkg, output)
	}
}

// remove uninstalls pkg, writing the tool's output to output.
func (o packageOps) remove(pkg models.Package, output io.Writer) error {
	switch pkg.Type {
	case models.PackageTypeFlatpak:
		return o.flatpak.RemovePackage(pkg, output)
	case models.PackageTypeMas:
		return o.mas.RemoveApp(pkg, output)
	default:
		return o.brew.RemovePackage(pkg, output)
	}
}

// update upgrades pkg, writing the tool's output to output.
func (o packageOps) update(pkg models.Package, output io.Writer) error {
	switch pkg.Type {
	case models.PackageTypeFlatpak:
		return o.flatpak.UpdatePackage(pkg, output)
	case models.PackageTypeMas:
		// MAS apps are updated through the App Store; no CLI update supported
		return nil
	default:
		return o.brew.UpdatePackage(pkg, output)
	}
}

// Skip rules shared by the TUI batches and the CLI: a package is skipped,
// not failed, when the action has nothing to do for it.
const (
	skipReasonInstalled    = "already installed"
	skipReasonNotInstalled = "not installed"
	skipReasonNotUpdatable = "not installed or not updatable"
)

func skipInstall(pkg models.Package) bool { return pkg.LocallyInstalled }
func skipRemove(pkg models.Package) bool  { return !pkg.LocallyInstalled }
func skipUpdate(pkg models.Package) bool {
	return !pkg.LocallyInstalled || pkg.Type == models.PackageTypeMas
}
