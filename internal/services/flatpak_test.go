package services

import (
	"slices"
	"testing"
)

// Bazzite, Bluefin and Aurora install Flatpaks system-wide. Remove must use
// the installation the app is in, or flatpak answers "No installed refs found".
func TestFlatpakRemoveArgsUseTheAppsInstallation(t *testing.T) {
	tests := []struct {
		name          string
		userInstalled bool
		want          []string
	}{
		{"system install", false, []string{"uninstall", "--system", "-y", "--noninteractive", "org.kde.kcalc"}},
		{"user install", true, []string{"uninstall", "--user", "-y", "--noninteractive", "org.kde.kcalc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := flatpakRemoveArgs("org.kde.kcalc", tt.userInstalled); !slices.Equal(got, tt.want) {
				t.Errorf("flatpakRemoveArgs = %v, want %v", got, tt.want)
			}
		})
	}
}

// Update and update-all name no installation, so flatpak updates the app in
// every installation it is in, system-wide ones included.
func TestFlatpakUpdateArgsCoverAllInstallations(t *testing.T) {
	for _, args := range [][]string{flatpakUpdateArgs("org.kde.kcalc"), flatpakUpdateArgs("")} {
		if slices.Contains(args, "--user") || slices.Contains(args, "--system") {
			t.Errorf("update args %v limit the update to one installation", args)
		}
		if args[0] != "update" || !slices.Contains(args, "-y") || !slices.Contains(args, "--noninteractive") {
			t.Errorf("update args %v, want a non-interactive flatpak update", args)
		}
	}
	if got := flatpakUpdateArgs("org.kde.kcalc"); got[len(got)-1] != "org.kde.kcalc" {
		t.Errorf("flatpakUpdateArgs(app) = %v, want the app ID last", got)
	}
	if got := flatpakUpdateArgs(""); slices.Contains(got, "") {
		t.Errorf("flatpakUpdateArgs(\"\") = %v, want no empty argument", got)
	}
}
