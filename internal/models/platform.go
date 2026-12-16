package models

import "strings"

// SupportsOS reports whether Homebrew marks the package as usable on goos
// ("darwin" or "linux"). It answers true when Homebrew gives no platform data,
// so a package is only reported as unsupported when Homebrew says so:
//   - casks: the API's supported_platforms list (for example "sonoma",
//     "x86_64_linux"); brew refuses to install a cask whose list has no entry
//     for the current OS ("This cask requires macOS").
//   - formulae: a runtime "macos" or "linux" requirement (for example mas).
//   - Mac App Store apps need macOS, Flatpaks need Linux.
func (p *Package) SupportsOS(goos string) bool {
	switch p.Type {
	case PackageTypeCask:
		if p.Cask == nil || len(p.Cask.SupportedPlatforms) == 0 {
			return true
		}
		for _, platform := range p.Cask.SupportedPlatforms {
			if strings.HasSuffix(platform, "_linux") == (goos == "linux") {
				return true
			}
		}
		return false
	case PackageTypeFormula:
		if p.Formula == nil {
			return true
		}
		for _, name := range p.Formula.runtimeRequirementNames() {
			if (name == "macos" && goos != "darwin") || (name == "linux" && goos != "linux") {
				return false
			}
		}
		return true
	case PackageTypeMas:
		return goos == "darwin"
	case PackageTypeFlatpak:
		return goos == "linux"
	}
	return true
}

// runtimeRequirementNames returns the names of requirements that apply when the
// formula is installed, skipping build- and test-only ones (an empty contexts
// list means the requirement always applies).
func (f *Formula) runtimeRequirementNames() []string {
	var names []string
	for _, raw := range f.Requirements {
		req, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := req["name"].(string)
		contexts, _ := req["contexts"].([]interface{})
		if name != "" && len(contexts) == 0 {
			names = append(names, name)
		}
	}
	return names
}
