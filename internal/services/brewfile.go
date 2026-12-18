// Package services provides Brewfile support for Bold Brew.
//
// This file handles parsing Brewfile entries (taps, formulae, casks),
// loading packages from third-party taps, and installing missing taps
// at application startup.
//
// NOTE: These methods are only active in Brewfile mode (bbrew -f <file>).
// In normal mode, these functions are not called.
//
// Execution sequence (Brewfile mode only):
//
//  1. Boot() → loadBrewfilePackages(false)
//     Initial load using cached tap data for fast startup. Tap packages that are
//     not cached yet are listed as placeholders.
//
//  2. BuildApp() → goroutine:
//     a) installBrewfileTapsAtStartup()
//     Installs any missing taps from the Brewfile.
//     b) updateHomeBrew() → forceRefreshResults()
//     Refreshes Homebrew data and reloads packages.
//
//  3. forceRefreshResults() → fetchTapPackages() + loadBrewfilePackages(true)
//     Fetches fresh tap package info and rebuilds the package list.
package services

import (
	"bbrew/internal/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ResolveBrewfilePath resolves a Brewfile path which can be local or a remote URL.
// Returns the local file path and a cleanup function to call when done.
// For local files, cleanup is a no-op. For remote files, cleanup removes the temp file.
func ResolveBrewfilePath(pathOrURL string) (localPath string, cleanup func(), err error) {
	// Check if it's a remote URL (HTTPS only for security)
	if strings.HasPrefix(pathOrURL, "https://") {
		localPath, err = downloadBrewfile(pathOrURL)
		if err != nil {
			return "", nil, err
		}
		// Return cleanup function that removes the temp file
		cleanup = func() { os.Remove(localPath) }
		return localPath, cleanup, nil
	}

	// Local file - validate it exists
	if _, err := os.Stat(pathOrURL); os.IsNotExist(err) {
		return "", nil, fmt.Errorf("brewfile not found: %s", pathOrURL)
	} else if err != nil {
		return "", nil, fmt.Errorf("cannot access Brewfile: %w", err)
	}

	// No cleanup needed for local files
	return pathOrURL, func() {}, nil
}

// downloadBrewfile downloads a remote Brewfile to a temporary file.
func downloadBrewfile(url string) (string, error) {
	fmt.Fprintf(os.Stderr, "Downloading Brewfile from %s...\n", url)

	resp, err := http.Get(url) // #nosec G107 - URL is user-provided, HTTPS enforced
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	// Create temp file
	tempFile, err := os.CreateTemp(os.TempDir(), "bbrew-remote-*.brewfile")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tempFile.Close()

	// Copy content
	if _, err = io.Copy(tempFile, resp.Body); err != nil {
		os.Remove(tempFile.Name())
		return "", fmt.Errorf("failed to save Brewfile: %w", err)
	}

	return filepath.Clean(tempFile.Name()), nil
}

// extractQuotedValue extracts the first quoted string from a line.
// Handles lines like: brew "git", restart_service: true # some "note"
// by finding the first opening quote and its immediately closing pair.
func extractQuotedValue(line string) (string, bool) {
	start := strings.Index(line, "\"")
	if start == -1 {
		return "", false
	}
	end := strings.Index(line[start+1:], "\"")
	if end == -1 {
		return "", false
	}
	return line[start+1 : start+1+end], true
}

// parseBrewfileWithTaps parses a Brewfile and returns taps and packages separately.
func parseBrewfileWithTaps(filepath string) (*models.BrewfileResult, error) {
	// #nosec G304 -- filepath is user-provided via CLI flag
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read Brewfile: %w", err)
	}

	result := &models.BrewfileResult{
		Taps:     []string{},
		Packages: []models.BrewfileEntry{},
	}
	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "tap ") {
			if name, ok := extractQuotedValue(line); ok {
				result.Taps = append(result.Taps, name)
			}
		}

		if strings.HasPrefix(line, "brew ") {
			if name, ok := extractQuotedValue(line); ok {
				result.Packages = append(result.Packages, models.BrewfileEntry{
					Name: name,
				})
			}
		}

		if strings.HasPrefix(line, "cask ") {
			if name, ok := extractQuotedValue(line); ok {
				result.Packages = append(result.Packages, models.BrewfileEntry{
					Name:   name,
					IsCask: true,
				})
			}
		}

		if strings.HasPrefix(line, "flatpak ") {
			if name, ok := extractQuotedValue(line); ok {
				result.Packages = append(result.Packages, models.BrewfileEntry{
					Name:      name,
					IsFlatpak: true,
				})
			}
		}

		if strings.HasPrefix(line, "mas ") {
			if name, ok := extractQuotedValue(line); ok {
				masID := extractMasID(line)
				result.Packages = append(result.Packages, models.BrewfileEntry{
					Name:  name,
					IsMas: true,
					MasID: masID,
				})
			}
		}
	}

	return result, nil
}

// extractMasID extracts the numeric ID from a mas Brewfile line.
// Format: mas "App Name", id: 1234567
func extractMasID(line string) string {
	idx := strings.Index(line, "id:")
	if idx == -1 {
		idx = strings.Index(line, "id: ")
	}
	if idx == -1 {
		return ""
	}
	idPart := strings.TrimSpace(line[idx+3:])
	// Extract only digits
	var id strings.Builder
	for _, ch := range idPart {
		if ch >= '0' && ch <= '9' {
			id.WriteRune(ch)
		} else if id.Len() > 0 {
			break
		}
	}
	return id.String()
}

// loadBrewfilePackages parses the Brewfile and creates a filtered package list.
// Tap packages come from the DataProvider. With fetchMissing false (startup) it never
// runs "brew info", and entries that are not cached yet are shown as placeholders.
func (s *AppService) loadBrewfilePackages(fetchMissing bool) error {
	pkgs, taps, err := s.buildBrewfilePackages(*s.packages, fetchMissing)
	if err != nil {
		return err
	}
	// The taps are stored once, at startup: the Brewfile is not reloaded while running.
	if !fetchMissing {
		s.brewfileTaps = taps
	}
	*s.brewfilePackages = pkgs
	return nil
}

// buildBrewfilePackages returns the Brewfile's packages, resolved against
// packages, and its taps. It runs brew, flatpak and mas but changes no
// AppService state, so a refresh can call it in the background and apply the
// result on the UI goroutine.
func (s *AppService) buildBrewfilePackages(packages []models.Package, fetchMissing bool) ([]models.Package, []string, error) {
	result, err := parseBrewfileWithTaps(s.brewfilePath)
	if err != nil {
		return nil, nil, err
	}

	// Create a map for quick lookup of Brewfile entries
	packageMap := make(map[string]models.PackageType)
	for _, entry := range result.Packages {
		if entry.IsMas {
			continue
		}
		if entry.IsCask {
			packageMap[entry.Name] = models.PackageTypeCask
		} else if entry.IsFlatpak {
			packageMap[entry.Name] = models.PackageTypeFlatpak
		} else {
			packageMap[entry.Name] = models.PackageTypeFormula
		}
	}

	// Track which packages were found (to avoid duplicates)
	foundPackages := make(map[string]bool)

	// Get actual installed packages (2 calls total, much faster than per-package
	// checks). Names are tap-qualified for tap packages, like BrewName().
	installedCasks := s.dataProvider.FetchInstalledCaskNames()
	installedFormulae := s.dataProvider.FetchInstalledFormulaNames()

	// Filter packages to only include those in the Brewfile
	out := []models.Package{}
	for _, pkg := range packages {
		if pkgType, exists := packageMap[pkg.Name]; exists && pkgType == pkg.Type {
			// Skip if already added (prevent duplicates)
			if foundPackages[pkg.Name] {
				continue
			}
			// Verify installation status against actual installed lists
			if pkgType == models.PackageTypeCask {
				pkg.LocallyInstalled = installedCasks[pkg.BrewName()]
			} else {
				pkg.LocallyInstalled = installedFormulae[pkg.BrewName()]
			}
			out = append(out, pkg)
			foundPackages[pkg.Name] = true
		}
	}

	// Process Flatpak entries
	if s.flatpakService.IsFlatpakInstalled() {
		// Auto-add flathub if missing (ignores error to allow offline/other issues to pass gracefully).
		// Its output is discarded: this also runs before the UI starts, where a write
		// to the output panel would block forever.
		_ = s.flatpakService.EnsureFlathubRemote(io.Discard)

		flatpakInstalledMap, err := s.flatpakService.GetInstalledPackages()
		if err != nil {
			flatpakInstalledMap = make(map[string]bool)
		}

		flatpakMetadata, err := s.flatpakService.GetRemoteMetadata()
		if err != nil {
			flatpakMetadata = make(map[string]models.Package)
		}

		flatpakPackages, _ := s.dataProvider.GetFlatpakPackages(result.Packages, flatpakInstalledMap, flatpakMetadata)
		for _, pkg := range flatpakPackages {
			if foundPackages[pkg.Name] {
				continue
			}
			out = append(out, pkg)
			foundPackages[pkg.Name] = true
		}
	}

	// Process Mac App Store entries
	if s.masService.IsMasInstalled() {
		masInstalledMap, err := s.masService.GetInstalledApps()
		if err != nil {
			masInstalledMap = make(map[string]bool)
		}

		for _, entry := range result.Packages {
			if !entry.IsMas || foundPackages[entry.MasID] {
				continue
			}

			version := ""
			homepage := ""
			description := "Mac App Store app"
			if appInfo, err := s.masService.GetAppInfo(entry.MasID); err == nil && appInfo != nil {
				version = appInfo.Version
				homepage = appInfo.Homepage
			}

			pkg := models.Package{
				Name:               entry.MasID,
				DisplayName:        entry.Name,
				Description:        description,
				Version:            version,
				Homepage:           homepage,
				Type:               models.PackageTypeMas,
				LocallyInstalled:   masInstalledMap[entry.MasID],
				InstalledOnRequest: true,
			}
			out = append(out, pkg)
			foundPackages[entry.MasID] = true
		}
	}

	// Collect entries not found in main list (tap packages, excluding flatpak/mas)
	var tapEntries []models.BrewfileEntry
	for _, entry := range result.Packages {
		if !foundPackages[entry.Name] && !entry.IsFlatpak && !entry.IsMas {
			tapEntries = append(tapEntries, entry)
		}
	}

	// Load tap packages from cache (fast startup)
	if len(tapEntries) > 0 {
		// Build existing packages map
		existingPackages := make(map[string]models.Package)
		for _, pkg := range packages {
			indexPackage(existingPackages, pkg)
		}

		var tapPackages []models.Package
		if fetchMissing {
			tapPackages, _ = s.dataProvider.GetTapPackages(tapEntries, existingPackages, false)
		} else {
			tapPackages = s.dataProvider.GetCachedTapPackages(tapEntries, existingPackages)
		}

		// Add tap packages to brewfilePackages, updating installed status (avoid duplicates)
		for _, pkg := range tapPackages {
			if foundPackages[pkg.Name] {
				continue // Already added
			}
			// Full names on both sides: a placeholder's Name is the full name, and a
			// tap package installed under the same short name as a core one (or the
			// other way round) is not counted as installed.
			if pkg.Type == models.PackageTypeCask {
				pkg.LocallyInstalled = installedCasks[pkg.BrewName()]
			} else {
				pkg.LocallyInstalled = installedFormulae[pkg.BrewName()]
			}
			out = append(out, pkg)
			foundPackages[pkg.Name] = true
		}
	}

	// Sort by name for consistent display
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})

	return out, result.Taps, nil
}

// fetchTapPackages fetches info for packages from third-party taps that are not in packages.
// The caller appends them to s.packages so that loadBrewfilePackages can find them.
// It runs brew, so it belongs in the background (forceRefreshResults).
// Uses the DataProvider to fetch and cache tap package data.
func (s *AppService) fetchTapPackages(packages []models.Package) []models.Package {
	if !s.IsBrewfileMode() || len(s.brewfileTaps) == 0 {
		return nil
	}

	result, err := parseBrewfileWithTaps(s.brewfilePath)
	if err != nil {
		return nil
	}

	// Build a map of existing packages for quick lookup
	existingPackages := make(map[string]models.Package)
	for _, pkg := range packages {
		indexPackage(existingPackages, pkg)
	}

	// Use DataProvider to fetch all tap packages (force download to get fresh data)
	tapPackages, _ := s.dataProvider.GetTapPackages(result.Packages, existingPackages, true)

	var missing []models.Package
	for _, pkg := range tapPackages {
		// Match on the full name: a tap formula can share its short name with a core one.
		key := pkg.FullName
		if key == "" {
			key = pkg.Name
		}
		if _, exists := existingPackages[key]; !exists {
			missing = append(missing, pkg)
		}
	}
	return missing
}

// installBrewfileTapsAtStartup installs any missing taps from the Brewfile at app startup.
// This runs before updateHomeBrew, which will then reload all data including the new taps.
func (s *AppService) installBrewfileTapsAtStartup() {
	// Check which taps need to be installed
	var tapsToInstall []string
	for _, tap := range s.brewfileTaps {
		if !s.brewService.IsTapInstalled(tap) {
			tapsToInstall = append(tapsToInstall, tap)
		}
	}

	if len(tapsToInstall) == 0 {
		return // All taps already installed
	}

	// Install missing taps
	for _, tap := range tapsToInstall {
		tap := tap // Create local copy for closures
		s.app.QueueUpdateDraw(func() {
			s.layout.GetNotifier().ShowWarning(fmt.Sprintf("Installing tap %s...", tap))
			fmt.Fprintf(s.layout.GetOutput().View(), "[TAP] Installing %s...\n", tap)
		})

		if err := s.brewService.InstallTap(tap, s.outputWriter()); err != nil {
			s.app.QueueUpdateDraw(func() {
				s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to install tap %s", tap))
				fmt.Fprintf(s.layout.GetOutput().View(), "[ERROR] Failed to install tap %s\n", tap)
			})
		} else {
			s.app.QueueUpdateDraw(func() {
				s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Tap %s installed", tap))
				fmt.Fprintf(s.layout.GetOutput().View(), "[SUCCESS] tap %s installed\n", tap)
			})
		}
	}

	s.app.QueueUpdateDraw(func() {
		s.layout.GetNotifier().ShowSuccess("All taps installed")
	})
}
