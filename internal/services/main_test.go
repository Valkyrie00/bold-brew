package services

import (
	"fmt"
	"os"
	"testing"

	"github.com/adrg/xdg"
)

// TestMain points the XDG cache at a temporary directory for the whole package,
// so no test can read or overwrite the developer's real bbrew cache.
func TestMain(m *testing.M) {
	os.Exit(runIsolated(m))
}

func runIsolated(m *testing.M) int {
	dir, err := os.MkdirTemp("", "bbrew-test-cache-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "creating temp cache dir: %v\n", err)
		return 1
	}
	defer os.RemoveAll(dir)

	if err := os.Setenv("XDG_CACHE_HOME", dir); err != nil {
		fmt.Fprintf(os.Stderr, "setting XDG_CACHE_HOME: %v\n", err)
		return 1
	}
	// xdg reads the environment once at init, so it must be reloaded.
	xdg.Reload()

	return m.Run()
}

// useTempCacheDir gives the test its own empty cache directory and restores
// the previous one when the test ends.
func useTempCacheDir(t *testing.T) string {
	t.Helper()
	// Cleanups run last-in first-out: registering Reload before Setenv makes it
	// run after the environment has been restored.
	t.Cleanup(xdg.Reload)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	xdg.Reload()
	return getCacheDir()
}
