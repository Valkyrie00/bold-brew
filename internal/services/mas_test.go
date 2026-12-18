package services

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"bbrew/internal/models"
)

// An entry without an app ID must report an error instead of a success for a
// command that never ran. (No test runs mas itself: install and uninstall act on
// the real system.)
func TestMasAppWithoutIDIsAnError(t *testing.T) {
	s := &MasService{}
	var buf bytes.Buffer
	pkg := models.Package{Name: "", DisplayName: "Some App", Type: models.PackageTypeMas}

	if err := s.InstallApp(pkg, &buf); !errors.Is(err, errNoMasID) {
		t.Errorf("InstallApp() = %v, want errNoMasID", err)
	}
	if err := s.RemoveApp(pkg, &buf); !errors.Is(err, errNoMasID) {
		t.Errorf("RemoveApp() = %v, want errNoMasID", err)
	}
}

func TestParseMasInfoOutput(t *testing.T) {
	// Test the parsing logic used by GetAppInfo
	// Simulating the actual `mas info` output format with ▁ separators
	tests := []struct {
		name        string
		output      string
		wantVersion string
		wantURL     string
	}{
		{
			"standard format",
			"App ▁▁▁▁▁▁▁▁ Display Menu\nVersion ▁▁▁▁ 2.2.6\nPrice ▁▁▁▁▁▁ Gratis\nFrom ▁▁▁▁▁▁▁ https://apps.apple.com/app/display-menu/id549083868\n",
			"2.2.6",
			"https://apps.apple.com/app/display-menu/id549083868",
		},
		{
			"missing fields",
			"App ▁▁▁▁▁▁▁▁ Some App\nVersion ▁▁▁▁ 1.0\n",
			"1.0",
			"",
		},
		{
			"empty output",
			"",
			"",
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := ""
			homepage := ""
			for _, line := range strings.Split(tt.output, "\n") {
				parts := strings.SplitN(line, "▁", 2)
				if len(parts) != 2 {
					continue
				}
				label := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(strings.TrimLeft(parts[1], "▁ "))

				switch strings.ToLower(label) {
				case "version":
					version = value
				case "from":
					homepage = value
				}
			}
			if version != tt.wantVersion {
				t.Errorf("version = %q, want %q", version, tt.wantVersion)
			}
			if homepage != tt.wantURL {
				t.Errorf("homepage = %q, want %q", homepage, tt.wantURL)
			}
		})
	}
}
