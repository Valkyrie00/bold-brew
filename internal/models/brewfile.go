package models

// BrewfileEntry represents a single entry from a Brewfile
type BrewfileEntry struct {
	Name      string
	IsCask    bool
	IsFlatpak bool
	IsMas     bool
	MasID     string // Mac App Store numeric ID
}

// BrewfileResult contains all parsed entries from a Brewfile
type BrewfileResult struct {
	Taps       []string              // List of taps to install
	TapOptions map[string]TapOptions // Per-tap options from the tap line, keyed by tap name
	Packages   []BrewfileEntry       // List of packages (formulae and casks)
}

// TapOptions holds what a `tap "user/repo", "URL", trusted: true` line adds to the name.
type TapOptions struct {
	URL     string // Clone URL; empty means GitHub's default
	Trusted bool   // trusted: true, as written by `brew bundle dump`: trust the tap after tapping
}
