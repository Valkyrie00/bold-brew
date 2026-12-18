package models

import (
	"encoding/json"
	"testing"
)

func TestCaskSupportsPlatform(t *testing.T) {
	var macOnly, both, unknown Cask
	// Shapes taken from https://formulae.brew.sh/api/cask.json
	mustUnmarshal(t, `{"token":"0-ad","supported_platforms":["tahoe","arm64_tahoe","sequoia"]}`, &macOnly)
	mustUnmarshal(t, `{"token":"1password-cli","supported_platforms":["tahoe","arm64_tahoe","x86_64_linux","arm64_linux"]}`, &both)
	mustUnmarshal(t, `{"token":"old-cache"}`, &unknown)

	cases := []struct {
		cask        Cask
		darwin, lin bool
	}{
		{macOnly, true, false},
		{both, true, true},
		{unknown, true, true}, // no data: never hide
	}
	for _, c := range cases {
		pkg := NewPackageFromCask(&c.cask)
		if got := pkg.SupportsPlatform("darwin", ""); got != c.darwin {
			t.Errorf("%s on darwin = %v, want %v", c.cask.Token, got, c.darwin)
		}
		if got := pkg.SupportsPlatform("linux", ""); got != c.lin {
			t.Errorf("%s on linux = %v, want %v", c.cask.Token, got, c.lin)
		}
	}
}

func TestFormulaSupportsPlatform(t *testing.T) {
	var mas, alsa, hello, buildOnly Formula
	// Shapes taken from https://formulae.brew.sh/api/formula.json
	mustUnmarshal(t, `{"name":"mas","requirements":[{"name":"macos","contexts":[]},{"name":"xcode","contexts":["build"]}]}`, &mas)
	mustUnmarshal(t, `{"name":"alsa-lib","requirements":[{"name":"linux","contexts":[]}]}`, &alsa)
	mustUnmarshal(t, `{"name":"hello","requirements":[]}`, &hello)
	mustUnmarshal(t, `{"name":"tool","requirements":[{"name":"macos","contexts":["build"]}]}`, &buildOnly)

	cases := []struct {
		formula     Formula
		darwin, lin bool
	}{
		{mas, true, false},
		{alsa, false, true},
		{hello, true, true},
		{buildOnly, true, true}, // build-only requirement does not limit where it runs
	}
	for _, c := range cases {
		pkg := NewPackageFromFormula(&c.formula)
		if got := pkg.SupportsPlatform("darwin", ""); got != c.darwin {
			t.Errorf("%s on darwin = %v, want %v", c.formula.Name, got, c.darwin)
		}
		if got := pkg.SupportsPlatform("linux", ""); got != c.lin {
			t.Errorf("%s on linux = %v, want %v", c.formula.Name, got, c.lin)
		}
	}
}

func TestMasAndFlatpakSupportsPlatform(t *testing.T) {
	mas := Package{Type: PackageTypeMas}
	flatpak := Package{Type: PackageTypeFlatpak}
	if !mas.SupportsPlatform("darwin", "") || mas.SupportsPlatform("linux", "") {
		t.Error("mas apps should be macOS only")
	}
	if flatpak.SupportsPlatform("darwin", "") || !flatpak.SupportsPlatform("linux", "") {
		t.Error("flatpaks should be Linux only")
	}
}

func mustUnmarshal(t *testing.T, data string, v interface{}) {
	t.Helper()
	if err := json.Unmarshal([]byte(data), v); err != nil {
		t.Fatal(err)
	}
}

// supported_platforms tags carry the architecture: "x86_64_linux"/"arm64_linux",
// and "arm64_" for Apple Silicon macOS. brew refuses a cask without a tag for
// the current platform, so arm64 Linux and Intel Macs must check it too.
func TestCaskSupportsPlatformArch(t *testing.T) {
	var linuxX86, intelMac, appleSilicon, both Cask
	// Shapes taken from https://formulae.brew.sh/api/cask.json
	mustUnmarshal(t, `{"token":"activitywatch","supported_platforms":["tahoe","arm64_tahoe","x86_64_linux"]}`, &linuxX86)
	mustUnmarshal(t, `{"token":"turbo-boost-switcher","supported_platforms":["golden_gate","tahoe","sequoia"]}`, &intelMac)
	mustUnmarshal(t, `{"token":"airbuild","supported_platforms":["arm64_golden_gate","arm64_tahoe"]}`, &appleSilicon)
	mustUnmarshal(t, `{"token":"1password-cli","supported_platforms":["tahoe","arm64_tahoe","x86_64_linux","arm64_linux"]}`, &both)

	cases := []struct {
		cask       Cask
		goos, arch string
		want       bool
	}{
		{linuxX86, "linux", "amd64", true},
		{linuxX86, "linux", "arm64", false},
		{linuxX86, "linux", "", true}, // unknown arch: OS check only
		{intelMac, "darwin", "amd64", true},
		{intelMac, "darwin", "arm64", false},
		{appleSilicon, "darwin", "arm64", true},
		{appleSilicon, "darwin", "amd64", false},
		{appleSilicon, "darwin", "", true},
		{both, "linux", "arm64", true},
		{both, "darwin", "amd64", true},
	}
	for _, c := range cases {
		pkg := NewPackageFromCask(&c.cask)
		if got := pkg.SupportsPlatform(c.goos, c.arch); got != c.want {
			t.Errorf("%s on %s/%s = %v, want %v", c.cask.Token, c.goos, c.arch, got, c.want)
		}
	}
}

func TestFormulaSupportsPlatformArch(t *testing.T) {
	var armOnly, intelOnly, buildOnly Formula
	// Shapes taken from https://formulae.brew.sh/api/formula.json
	mustUnmarshal(t, `{"name":"asitop","requirements":[{"name":"arch","version":"arm64","contexts":[]}]}`, &armOnly)
	mustUnmarshal(t, `{"name":"amdatu-bootstrap","requirements":[{"name":"arch","version":"x86_64","contexts":[]}]}`, &intelOnly)
	mustUnmarshal(t, `{"name":"tool","requirements":[{"name":"arch","version":"x86_64","contexts":["build"]}]}`, &buildOnly)

	cases := []struct {
		formula    Formula
		goos, arch string
		want       bool
	}{
		{armOnly, "darwin", "arm64", true},
		{armOnly, "darwin", "amd64", false},
		{armOnly, "darwin", "", true},
		{intelOnly, "linux", "amd64", true},
		{intelOnly, "linux", "arm64", false},
		{buildOnly, "linux", "arm64", true}, // build-only requirement does not limit where it runs
	}
	for _, c := range cases {
		pkg := NewPackageFromFormula(&c.formula)
		if got := pkg.SupportsPlatform(c.goos, c.arch); got != c.want {
			t.Errorf("%s on %s/%s = %v, want %v", c.formula.Name, c.goos, c.arch, got, c.want)
		}
	}
}

// The top-level requirements describe macOS; brew uses the "<arch>_linux"
// variation on Linux. go needs macOS 12 on macOS but has no requirement on
// Linux, while mas keeps its macOS requirement in the Linux variation.
func TestFormulaSupportsPlatformUsesLinuxVariations(t *testing.T) {
	var goFormula, mas, armLinuxOnly Formula
	// Shapes taken from https://formulae.brew.sh/api/formula.json
	mustUnmarshal(t, `{"name":"go","requirements":[{"name":"macos","version":"12","contexts":[]}],
		"variations":{"x86_64_linux":{"requirements":[]},"arm64_linux":{"requirements":[]}}}`, &goFormula)
	mustUnmarshal(t, `{"name":"mas","requirements":[{"name":"macos","version":null,"contexts":[]}],
		"variations":{"x86_64_linux":{"requirements":[{"name":"macos","version":null,"contexts":[]}]}}}`, &mas)
	mustUnmarshal(t, `{"name":"tool","requirements":[{"name":"macos","contexts":[]}],
		"variations":{"arm64_linux":{"requirements":[]}}}`, &armLinuxOnly)

	cases := []struct {
		formula    Formula
		goos, arch string
		want       bool
	}{
		{goFormula, "linux", "amd64", true},
		{goFormula, "linux", "arm64", true},
		{goFormula, "linux", "", true},
		{goFormula, "darwin", "arm64", true},
		{mas, "linux", "amd64", false},
		{mas, "linux", "arm64", false}, // no arm64 variation: the top level applies
		{mas, "darwin", "arm64", true},
		{armLinuxOnly, "linux", "arm64", true},
		{armLinuxOnly, "linux", "amd64", false},
		{armLinuxOnly, "linux", "", true}, // unknown arch: either Linux variation
	}
	for _, c := range cases {
		pkg := NewPackageFromFormula(&c.formula)
		if got := pkg.SupportsPlatform(c.goos, c.arch); got != c.want {
			t.Errorf("%s on %s/%s = %v, want %v", c.formula.Name, c.goos, c.arch, got, c.want)
		}
	}
}
