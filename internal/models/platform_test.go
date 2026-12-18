package models

import (
	"encoding/json"
	"testing"
)

func TestCaskSupportsOS(t *testing.T) {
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
		if got := pkg.SupportsOS("darwin"); got != c.darwin {
			t.Errorf("%s on darwin = %v, want %v", c.cask.Token, got, c.darwin)
		}
		if got := pkg.SupportsOS("linux"); got != c.lin {
			t.Errorf("%s on linux = %v, want %v", c.cask.Token, got, c.lin)
		}
	}
}

func TestFormulaSupportsOS(t *testing.T) {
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
		if got := pkg.SupportsOS("darwin"); got != c.darwin {
			t.Errorf("%s on darwin = %v, want %v", c.formula.Name, got, c.darwin)
		}
		if got := pkg.SupportsOS("linux"); got != c.lin {
			t.Errorf("%s on linux = %v, want %v", c.formula.Name, got, c.lin)
		}
	}
}

func TestMasAndFlatpakSupportsOS(t *testing.T) {
	mas := Package{Type: PackageTypeMas}
	flatpak := Package{Type: PackageTypeFlatpak}
	if !mas.SupportsOS("darwin") || mas.SupportsOS("linux") {
		t.Error("mas apps should be macOS only")
	}
	if flatpak.SupportsOS("darwin") || !flatpak.SupportsOS("linux") {
		t.Error("flatpaks should be Linux only")
	}
}

func mustUnmarshal(t *testing.T, data string, v interface{}) {
	t.Helper()
	if err := json.Unmarshal([]byte(data), v); err != nil {
		t.Fatal(err)
	}
}
