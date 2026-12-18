package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type SelfUpdateServiceInterface interface {
	CheckForUpdates(ctx context.Context) (string, error)
}

type SelfUpdateService struct{}

type boldBrewStatusInfo struct {
	Versions struct {
		Stable string `json:"stable"`
	} `json:"versions"`
}

var NewSelfUpdateService = func() SelfUpdateServiceInterface {
	return &SelfUpdateService{}
}

// CheckForUpdates checks for the latest version of the Bold Brew package using Homebrew.
// It queries "bbrew" without a tap prefix so it resolves to whichever source the user
// installed from (homebrew-core or the tap), ensuring the notification matches what
// the user can actually upgrade to.
func (s *SelfUpdateService) CheckForUpdates(ctx context.Context) (string, error) {
	cmd := brewCommandContext(ctx, "info", "--json=v1", "bbrew")
	// stdout only: brew may print warnings on stderr, which would break the JSON
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("context cancelled")
		}
		return "", fmt.Errorf("failed to fetch latest version: %v", err)
	}

	var info []boldBrewStatusInfo
	if err := json.Unmarshal(output, &info); err != nil {
		return "", fmt.Errorf("failed to parse version info: %v", err)
	}

	if len(info) == 0 {
		return "", fmt.Errorf("no version information found")
	}

	return info[0].Versions.Stable, nil
}

// isNewerVersion reports whether version a is newer than b, comparing the
// numeric parts in order ("2.10.0" > "2.9.1"). Anything after the numbers, such
// as "-SNAPSHOT-abc" or "_1", is ignored; versions that don't start with a
// number are never reported as newer.
func isNewerVersion(a, b string) bool {
	pa, okA := versionParts(a)
	pb, okB := versionParts(b)
	if !okA || !okB {
		return false
	}
	for i := 0; i < max(len(pa), len(pb)); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// versionParts returns the leading dot-separated numbers of a version.
func versionParts(v string) ([]int, bool) {
	v = strings.TrimPrefix(v, "v")
	var parts []int
	for _, field := range strings.Split(v, ".") {
		digits := field
		if i := strings.IndexFunc(field, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
			digits = field[:i]
		}
		if digits == "" {
			break
		}
		n, err := strconv.Atoi(digits)
		if err != nil {
			break
		}
		parts = append(parts, n)
		if len(digits) < len(field) {
			break // a suffix ends the numeric part
		}
	}
	return parts, len(parts) > 0
}
