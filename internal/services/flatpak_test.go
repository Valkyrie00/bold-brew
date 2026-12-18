package services

import (
	"slices"
	"strings"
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

// System-wide operations go through polkit, and without a graphical agent flatpak
// reads the password from /dev/tty. Like brewCommand, flatpak commands must run
// detached from the terminal the TUI owns.
func TestFlatpakCommandIsDetachedFromTerminal(t *testing.T) {
	cmd := flatpakCommand("uninstall", "--system", "-y", "org.kde.kcalc")

	if want := []string{"flatpak", "uninstall", "--system", "-y", "org.kde.kcalc"}; !slices.Equal(cmd.Args, want) {
		t.Errorf("args = %v, want %v", cmd.Args, want)
	}
	if cmd.Stdin != nil {
		t.Error("stdin is connected; it must be nil")
	}
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setsid {
		t.Fatal("Setsid is not set: the process could open /dev/tty")
	}

	// Run a shell with the same attributes: with Setsid it leads a new session,
	// so its process group ID equals its PID and it has no controlling terminal.
	// (Err holds the lookup error when flatpak is not installed, as on macOS CI.)
	cmd.Path, cmd.Args, cmd.Err = "/bin/sh", []string{"sh", "-c", `echo "$$ $(ps -o pgid= -p $$)"`}, nil
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running the detached shell: %v", err)
	}
	if fields := strings.Fields(string(out)); len(fields) != 2 || fields[0] != fields[1] {
		t.Errorf("pid/pgid = %q, want the process to lead its own session", strings.TrimSpace(string(out)))
	}
}
