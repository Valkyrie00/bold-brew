package models

// PackageType distinguishes between formulae and casks.
type PackageType string

const (
	PackageTypeFormula PackageType = "formula"
	PackageTypeCask    PackageType = "cask"
	PackageTypeFlatpak PackageType = "flatpak"
	PackageTypeMas     PackageType = "mas"
)

// Package represents a unified view of both Formula and Cask for UI display.
type Package struct {
	// Common fields
	Name                  string      // Formula.Name or Cask.Token
	DisplayName           string      // Formula.FullName or Cask.Name[0]
	FullName              string      // Tap-qualified name (Formula.FullName or Cask.FullToken)
	Description           string      // desc
	Homepage              string      // homepage
	Version               string      // versions.stable or version
	LocallyInstalled      bool        // Is installed locally
	Outdated              bool        // Needs update
	Type                  PackageType // formula or cask
	Analytics90dRank      int
	Analytics90dDownloads int

	// Health status
	Deprecated bool // Marked as deprecated by Homebrew maintainers
	Disabled   bool // Disabled and no longer available for install

	// Original data (for operations)
	Formula *Formula `json:"-"` // nil if Type == cask
	Cask    *Cask    `json:"-"` // nil if Type == formula

	// For leaves filter (only meaningful for formulae)
	InstalledOnRequest bool

	// Pinned packages are held at their version: `brew upgrade` skips them
	// and `brew uninstall` refuses them until they are unpinned.
	Pinned bool
}

// Label returns the best human-readable name for UI display.
// For MAS and Flatpak packages, Name is an ID (numeric, or reverse-DNS like
// com.heroicgameslauncher.hgl), so we prefer DisplayName.
func (p *Package) Label() string {
	if (p.Type == PackageTypeMas || p.Type == PackageTypeFlatpak) && p.DisplayName != "" {
		return p.DisplayName
	}
	return p.Name
}

// BrewName returns the name to pass to brew: the tap-qualified name when known,
// so a tap package is never confused with a core one sharing its short name.
func (p *Package) BrewName() string {
	if p.FullName != "" {
		return p.FullName
	}
	return p.Name
}

// NewPackageFromFormula creates a Package from a Formula.
func NewPackageFromFormula(f *Formula) Package {
	installedOnRequest := false
	if current := f.CurrentInstall(); current != nil {
		installedOnRequest = current.InstalledOnRequest
	}

	return Package{
		Name:                  f.Name,
		DisplayName:           f.FullName,
		FullName:              f.FullName,
		Description:           f.Description,
		Homepage:              f.Homepage,
		Version:               f.Versions.Stable,
		LocallyInstalled:      f.LocallyInstalled,
		Outdated:              f.Outdated,
		Type:                  PackageTypeFormula,
		Analytics90dRank:      f.Analytics90dRank,
		Analytics90dDownloads: f.Analytics90dDownloads,
		Deprecated:            f.Deprecated,
		Disabled:              f.Disabled,
		Formula:               f,
		Cask:                  nil,
		InstalledOnRequest:    installedOnRequest,
		Pinned:                f.Pinned,
	}
}

// NewPackageFromCask creates a Package from a Cask.
func NewPackageFromCask(c *Cask) Package {
	displayName := c.Token
	if len(c.Name) > 0 {
		displayName = c.Name[0]
	}

	// Detect outdated: use Homebrew's flag OR compare installed vs latest version.
	// Some casks don't set Outdated correctly in the JSON, so we also check
	// if the installed version differs from the available version.
	// Skip the version comparison for auto_updates casks: the app updates
	// itself, so the Caskroom receipt is stale by design and a mismatch is
	// not a real update (same reason `brew outdated` skips them by default).
	outdated := c.Outdated
	if !outdated && !c.AutoUpdates && c.Installed != nil && c.Version != "" && c.Version != "latest" {
		outdated = *c.Installed != c.Version
	}

	return Package{
		Name:                  c.Token,
		DisplayName:           displayName,
		FullName:              c.FullToken,
		Description:           c.Description,
		Homepage:              c.Homepage,
		Version:               c.Version,
		LocallyInstalled:      c.LocallyInstalled,
		Outdated:              outdated,
		Type:                  PackageTypeCask,
		Analytics90dRank:      c.Analytics90dRank,
		Analytics90dDownloads: c.Analytics90dDownloads,
		Deprecated:            c.Deprecated,
		Disabled:              c.Disabled,
		Formula:               nil,
		Cask:                  c,
		InstalledOnRequest:    true, // Casks are always explicitly installed
		Pinned:                c.Pinned,
	}
}

// IsPinnable reports whether pkg can be pinned: only installed Homebrew
// formulae and casks can.
func (p *Package) IsPinnable() bool {
	return p.LocallyInstalled && (p.Type == PackageTypeFormula || p.Type == PackageTypeCask)
}
