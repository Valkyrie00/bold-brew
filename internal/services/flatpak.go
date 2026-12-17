package services

import (
	"io"
	"os/exec"
	"strings"
	"sync"

	"bbrew/internal/models"
)

// FlatpakServiceInterface defines the contract for Flatpak operations.
type FlatpakServiceInterface interface {
	IsFlatpakInstalled() bool
	EnsureFlathubRemote(output io.Writer) error
	GetInstalledPackages() (map[string]bool, error)
	GetRemoteMetadata() (map[string]models.Package, error)
	InstallPackage(info models.Package, output io.Writer) error
	RemovePackage(info models.Package, output io.Writer) error
	UpdatePackage(info models.Package, output io.Writer) error
	UpdateAllPackages(output io.Writer) error
}

// FlatpakService implements FlatpakServiceInterface.
type FlatpakService struct {
	mu             sync.Mutex // Guards cachedMetadata; held while flatpak remote-ls runs
	cachedMetadata map[string]models.Package
}

// NewFlatpakService creates a new instance of FlatpakService.
var NewFlatpakService = func() FlatpakServiceInterface {
	return &FlatpakService{}
}

// IsFlatpakInstalled checks if the flatpak binary exists in the PATH.
func (s *FlatpakService) IsFlatpakInstalled() bool {
	_, err := exec.LookPath("flatpak")
	return err == nil
}

// EnsureFlathubRemote ensures flathub is available as a user-level remote.
// Even if flathub exists at system level, --user installs need a user-level remote.
func (s *FlatpakService) EnsureFlathubRemote(output io.Writer) error {
	checkCmd := exec.Command("flatpak", "remote-list", "--user")
	checkOutput, err := checkCmd.Output()
	if err == nil && strings.Contains(string(checkOutput), "flathub") {
		return nil
	}

	addCmd := exec.Command("flatpak", "remote-add", "--user", "--if-not-exists", "flathub", "https://dl.flathub.org/repo/flathub.flatpakrepo")
	return ExecuteCommand(addCmd, output)
}

// GetInstalledPackages returns a map of installed Flatpak application IDs (both user and system).
func (s *FlatpakService) GetInstalledPackages() (map[string]bool, error) {
	installed := make(map[string]bool)

	for _, scope := range []string{"--user", "--system"} {
		cmd := exec.Command("flatpak", "list", scope, "--app", "--columns=application") // #nosec G204 - scope is a hardcoded constant
		output, err := cmd.Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			if id := strings.TrimSpace(line); id != "" {
				installed[id] = true
			}
		}
	}

	return installed, nil
}

// GetRemoteMetadata fetches metadata (name, version, description) for all applications in Flathub.
// Results are cached in memory to avoid repeated expensive `flatpak remote-ls` calls.
// It reads the system flathub remote first: on Bazzite, Bluefin and Aurora that
// is the one kept up to date, while a user remote added by bbrew has no AppStream
// data, so remote-ls gives no version or description for it. When there is no
// system remote, it reads the user one.
func (s *FlatpakService) GetRemoteMetadata() (map[string]models.Package, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cachedMetadata != nil {
		return s.cachedMetadata, nil
	}

	var output []byte
	var err error
	for _, scope := range []string{"--system", "--user"} {
		cmd := exec.Command("flatpak", "remote-ls", scope, "flathub", "--app", "--columns=application,name,version,description") // #nosec G204 - scope is a hardcoded constant
		if output, err = cmd.Output(); err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}

	s.cachedMetadata = parseFlatpakRemoteLs(string(output))
	return s.cachedMetadata, nil
}

// parseFlatpakRemoteLs reads `flatpak remote-ls --columns=application,name,version,description`
// output: one tab-separated line per app.
func parseFlatpakRemoteLs(output string) map[string]models.Package {
	metadata := make(map[string]models.Package)
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		parts := strings.Split(line, "\t")
		id := strings.TrimSpace(parts[0])
		if id == "" {
			continue
		}
		name := id
		version := ""
		desc := ""
		if len(parts) >= 2 && strings.TrimSpace(parts[1]) != "" {
			name = strings.TrimSpace(parts[1])
		}
		if len(parts) >= 3 {
			version = strings.TrimSpace(parts[2])
		}
		if len(parts) >= 4 {
			desc = strings.TrimSpace(parts[3])
		}
		metadata[id] = models.Package{
			Name:        id,
			DisplayName: name,
			Version:     version,
			Description: desc,
			Type:        models.PackageTypeFlatpak,
		}
	}
	return metadata
}

// InstallPackage installs a Flatpak from Flathub.
func (s *FlatpakService) InstallPackage(info models.Package, output io.Writer) error {
	cmd := exec.Command("flatpak", "install", "--user", "-y", "flathub", info.Name) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// RemovePackage uninstalls a Flatpak.
func (s *FlatpakService) RemovePackage(info models.Package, output io.Writer) error {
	cmd := exec.Command("flatpak", "uninstall", "--user", "-y", info.Name) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// UpdatePackage updates a specific Flatpak.
func (s *FlatpakService) UpdatePackage(info models.Package, output io.Writer) error {
	cmd := exec.Command("flatpak", "update", "--user", "-y", info.Name) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// UpdateAllPackages updates all installed user-level Flatpak applications.
func (s *FlatpakService) UpdateAllPackages(output io.Writer) error {
	cmd := exec.Command("flatpak", "update", "--user", "-y") // #nosec G204
	return ExecuteCommand(cmd, output)
}
