package models

type Formula struct {
	Name                          string               `json:"name"`
	FullName                      string               `json:"full_name"`
	Tap                           string               `json:"tap"`
	OldNames                      []string             `json:"oldnames"`
	Aliases                       []string             `json:"aliases"`
	VersionedFormulae             []string             `json:"versioned_formulae"`
	Description                   string               `json:"desc"`
	License                       string               `json:"license"`
	Homepage                      string               `json:"homepage"`
	Versions                      Versions             `json:"versions"`
	Urls                          Urls                 `json:"urls"`
	Revision                      int                  `json:"revision"`
	VersionScheme                 int                  `json:"version_scheme"`
	Bottle                        Bottle               `json:"bottle"`
	PourBottleOnlyIf              interface{}          `json:"pour_bottle_only_if"`
	KegOnly                       bool                 `json:"keg_only"`
	KegOnlyReason                 interface{}          `json:"keg_only_reason"`
	Options                       []interface{}        `json:"options"`
	BuildDependencies             []string             `json:"build_dependencies"`
	Dependencies                  []string             `json:"dependencies"`
	TestDependencies              []interface{}        `json:"test_dependencies"`
	RecommendedDependencies       []interface{}        `json:"recommended_dependencies"`
	OptionalDependencies          []interface{}        `json:"optional_dependencies"`
	Requirements                  []interface{}        `json:"requirements"`
	Variations                    map[string]Variation `json:"variations"` // Per-platform overrides, e.g. "x86_64_linux"
	ConflictsWith                 []interface{}        `json:"conflicts_with"`
	ConflictsWithReasons          []interface{}        `json:"conflicts_with_reasons"`
	LinkOverwrite                 []interface{}        `json:"link_overwrite"`
	Caveats                       interface{}          `json:"caveats"`
	Installed                     []Installed          `json:"installed"`
	LinkedKeg                     string               `json:"linked_keg"`
	Pinned                        bool                 `json:"pinned"`
	Outdated                      bool                 `json:"outdated"`
	Deprecated                    bool                 `json:"deprecated"`
	DeprecationDate               interface{}          `json:"deprecation_date"`
	DeprecationReason             interface{}          `json:"deprecation_reason"`
	DeprecationReplacementFormula string               `json:"deprecation_replacement_formula"`
	DeprecationReplacementCask    string               `json:"deprecation_replacement_cask"`
	Disabled                      bool                 `json:"disabled"`
	DisableDate                   interface{}          `json:"disable_date"`
	DisableReason                 interface{}          `json:"disable_reason"`
	DisableReplacementFormula     string               `json:"disable_replacement_formula"`
	DisableReplacementCask        string               `json:"disable_replacement_cask"`
	PostInstallDefined            bool                 `json:"post_install_defined"`
	Service                       interface{}          `json:"service"`
	TapGitHead                    string               `json:"tap_git_head"`
	RubySourcePath                string               `json:"ruby_source_path"`
	RubySourceChecksum            RubySourceChecksum   `json:"ruby_source_checksum"`
	Analytics90dRank              int
	Analytics90dDownloads         int
	LocallyInstalled              bool   `json:"-"` // Internal flag to indicate if the formula is installed locally [internal use]
	LocalPath                     string `json:"-"` // Internal path to the formula in the local Homebrew Cellar [internal use]
}

// Variation holds the fields a formula overrides on one platform. The top-level
// fields describe macOS; Linux differences live under "x86_64_linux" and
// "arm64_linux". Requirements is nil when the platform does not override them.
type Variation struct {
	Requirements []interface{} `json:"requirements"`
}

// CurrentInstall returns the installed keg in use: the one matching linked_keg,
// or the newest when none is linked. Installed is ordered oldest first, so
// Installed[0] can be an old keg kept around. Nil when not installed.
func (f *Formula) CurrentInstall() *Installed {
	if len(f.Installed) == 0 {
		return nil
	}
	for i := range f.Installed {
		if f.Installed[i].Version == f.LinkedKeg {
			return &f.Installed[i]
		}
	}
	return &f.Installed[len(f.Installed)-1]
}

type Analytics struct {
	Category   string          `json:"category"`
	TotalItems int             `json:"total_items"`
	StartDate  interface{}     `json:"start_date"`
	EndDate    interface{}     `json:"end_date"`
	TotalCount int             `json:"total_count"`
	Items      []AnalyticsItem `json:"items"`
}

type AnalyticsItem struct {
	Number  int    `json:"number"`
	Formula string `json:"formula"` // For formula analytics
	Cask    string `json:"cask"`    // For cask analytics
	Count   string `json:"count"`
	Percent string `json:"percent"`
}

type Versions struct {
	Stable string `json:"stable"`
	Head   string `json:"head"`
	Bottle bool   `json:"bottle"`
}

type Urls struct {
	Stable URL `json:"stable"`
	Head   URL `json:"head"`
}

type URL struct {
	URL      string      `json:"url"`
	Tag      interface{} `json:"tag"`
	Revision interface{} `json:"revision"`
	Using    interface{} `json:"using"`
	Checksum string      `json:"checksum"`
	Branch   string      `json:"branch"`
}

type Bottle struct {
	Stable BottleStable `json:"stable"`
}

type BottleStable struct {
	Rebuild int                   `json:"rebuild"`
	RootURL string                `json:"root_url"`
	Files   map[string]BottleFile `json:"files"`
}

type BottleFile struct {
	Cellar string `json:"cellar"`
	URL    string `json:"url"`
	Sha256 string `json:"sha256"`
}

type Installed struct {
	Version               string              `json:"version"`
	UsedOptions           []interface{}       `json:"used_options"`
	BuiltAsBottle         bool                `json:"built_as_bottle"`
	PouredFromBottle      bool                `json:"poured_from_bottle"`
	Time                  int64               `json:"time"`
	RuntimeDependencies   []RuntimeDependency `json:"runtime_dependencies"`
	InstalledAsDependency bool                `json:"installed_as_dependency"` // No longer reported by current Homebrew (null)
	InstalledOnRequest    bool                `json:"installed_on_request"`
}

type RuntimeDependency struct {
	FullName         string `json:"full_name"`
	Version          string `json:"version"`
	Revision         int    `json:"revision"`
	PkgVersion       string `json:"pkg_version"`
	DeclaredDirectly bool   `json:"declared_directly"`
}

type RubySourceChecksum struct {
	Sha256 string `json:"sha256"`
}
