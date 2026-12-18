package models

import "strings"

// SupportsPlatform reports whether Homebrew marks the package as usable on goos
// ("darwin" or "linux") and goarch ("amd64" or "arm64"). An empty or unknown
// goarch checks the OS only. It answers true when Homebrew gives no platform
// data, so a package is only reported as unsupported when Homebrew says so:
//   - casks: the API's supported_platforms list (for example "sonoma" for Intel
//     macOS, "arm64_sonoma" for Apple Silicon, "x86_64_linux", "arm64_linux");
//     brew refuses to install a cask whose list has no entry for the current
//     platform ("This cask requires macOS").
//   - formulae: a runtime "macos", "linux" or "arch" requirement (for example
//     mas on Linux, or an arm64-only tool on Intel).
//   - Mac App Store apps need macOS, Flatpaks need Linux.
func (p *Package) SupportsPlatform(goos, goarch string) bool {
	arch := brewArch(goarch)

	switch p.Type {
	case PackageTypeCask:
		if p.Cask == nil || len(p.Cask.SupportedPlatforms) == 0 {
			return true
		}
		for _, tag := range p.Cask.SupportedPlatforms {
			if platformTagMatches(tag, goos, arch) {
				return true
			}
		}
		return false
	case PackageTypeFormula:
		if p.Formula == nil {
			return true
		}
		// With an unknown Linux architecture, either Linux variation is enough.
		for _, reqs := range p.Formula.requirementsFor(goos, arch) {
			if requirementsAllow(reqs, goos, arch) {
				return true
			}
		}
		return false
	case PackageTypeMas:
		return goos == "darwin"
	case PackageTypeFlatpak:
		return goos == "linux"
	}
	return true
}

// brewArch maps a Go architecture to the name Homebrew uses in platform tags
// and arch requirements, or "" when Homebrew has no equivalent.
func brewArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "arm64"
	}
	return ""
}

// platformTagMatches reports whether a supported_platforms tag applies to goos
// and arch (a brewArch name, or "" to ignore the architecture). Linux tags are
// "<arch>_linux"; macOS tags are the release name, prefixed with "arm64_" for
// Apple Silicon.
func platformTagMatches(tag, goos, arch string) bool {
	if strings.HasSuffix(tag, "_linux") {
		return goos == "linux" && (arch == "" || tag == arch+"_linux")
	}
	if goos != "darwin" {
		return false
	}
	switch arch {
	case "arm64":
		return strings.HasPrefix(tag, "arm64_")
	case "x86_64":
		return !strings.HasPrefix(tag, "arm64_")
	}
	return true
}

// requirementsFor returns the requirement lists that apply on goos/arch. The
// top-level list describes macOS: on Linux, brew uses the "<arch>_linux"
// variation when it overrides the requirements (for example go needs macOS 12
// on macOS but nothing on Linux). With an unknown arch it returns both Linux
// candidates.
func (f *Formula) requirementsFor(goos, arch string) [][]interface{} {
	if goos != "linux" {
		return [][]interface{}{f.Requirements}
	}
	tags := []string{"x86_64_linux", "arm64_linux"}
	if arch != "" {
		tags = []string{arch + "_linux"}
	}
	var sets [][]interface{}
	for _, tag := range tags {
		if v, ok := f.Variations[tag]; ok && v.Requirements != nil {
			sets = append(sets, v.Requirements)
		} else {
			sets = append(sets, f.Requirements)
		}
	}
	return sets
}

// requirementsAllow reports whether no runtime requirement in reqs rules out goos/arch.
func requirementsAllow(reqs []interface{}, goos, arch string) bool {
	for _, req := range runtimeRequirements(reqs) {
		switch req.name {
		case "macos":
			if goos != "darwin" {
				return false
			}
		case "linux":
			if goos != "linux" {
				return false
			}
		case "arch":
			if arch != "" && req.version != "" && req.version != arch {
				return false
			}
		}
	}
	return true
}

type requirement struct {
	name    string
	version string
}

// runtimeRequirements returns the requirements that apply when the formula is
// installed, skipping build- and test-only ones (an empty contexts list means
// the requirement always applies).
func runtimeRequirements(list []interface{}) []requirement {
	var reqs []requirement
	for _, raw := range list {
		req, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := req["name"].(string)
		version, _ := req["version"].(string)
		contexts, _ := req["contexts"].([]interface{})
		if name != "" && len(contexts) == 0 {
			reqs = append(reqs, requirement{name: name, version: version})
		}
	}
	return reqs
}
