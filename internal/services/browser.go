package services

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

// validateHomepage only allows web URLs: homepages come from third-party taps, and
// the system opener would otherwise launch local files or other URL handlers.
func validateHomepage(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("not a web URL: %q", rawURL)
	}
	return nil
}

// openBrowser opens a web URL in the user's default browser (macOS and Linux).
func openBrowser(rawURL string) error {
	if err := validateHomepage(rawURL); err != nil {
		return err
	}

	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}

	cmd := exec.Command(opener, rawURL) // #nosec G204 - fixed command, validated http(s) URL
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // reap the opener
	return nil
}
