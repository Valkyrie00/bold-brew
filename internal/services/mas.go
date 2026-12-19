package services

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"bbrew/internal/models"
)

// MasAppInfo holds metadata retrieved from `mas info`.
type MasAppInfo struct {
	Version  string
	Homepage string
}

// MasServiceInterface defines the contract for Mac App Store operations.
type MasServiceInterface interface {
	IsMasInstalled() bool
	GetInstalledApps() (map[string]bool, error)
	GetAppInfo(appID string) (*MasAppInfo, error)
	InstallApp(info models.Package, output io.Writer) error
	RemoveApp(info models.Package, output io.Writer) error
}

// MasService implements MasServiceInterface.
type MasService struct{}

// NewMasService creates a new instance of MasService.
var NewMasService = func() MasServiceInterface {
	return &MasService{}
}

// IsMasInstalled checks if the mas binary exists in the PATH.
func (s *MasService) IsMasInstalled() bool {
	_, err := exec.LookPath("mas")
	return err == nil
}

// GetInstalledApps returns a map of installed Mac App Store app IDs.
// Uses `mas list` which outputs lines like: "1234567890 App Name (1.0)"
func (s *MasService) GetInstalledApps() (map[string]bool, error) {
	installed := make(map[string]bool)

	cmd := masCommand("list")
	output, err := cmd.Output()
	if err != nil {
		return installed, nil
	}

	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		parts := strings.Fields(line)
		if len(parts) >= 1 {
			installed[parts[0]] = true
		}
	}

	return installed, nil
}

// GetAppInfo retrieves metadata for a Mac App Store app via `mas info`.
// Output is a table with "▁" separators, e.g.:
//
//	Version ▁▁▁▁ 2.2.6
//	From ▁▁▁▁▁▁▁ https://apps.apple.com/...
func (s *MasService) GetAppInfo(appID string) (*MasAppInfo, error) {
	cmd := masCommand("info", appID) // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	info := &MasAppInfo{}
	for _, line := range strings.Split(string(output), "\n") {
		// Each line: "Label ▁▁▁ Value"
		parts := strings.SplitN(line, "▁", 2)
		if len(parts) != 2 {
			continue
		}
		label := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(strings.TrimLeft(parts[1], "▁ "))

		switch strings.ToLower(label) {
		case "version":
			info.Version = value
		case "from":
			info.Homepage = value
		}
	}

	return info, nil
}

// errNoMasID is returned for a Mac App Store entry without an app ID, instead
// of reporting a success for a command that never ran.
var errNoMasID = errors.New("no Mac App Store app ID (add id: to the Brewfile entry)")

// masCommand creates an exec.Cmd for read-only mas commands (list, info),
// detached from the terminal like brewCommand so nothing can prompt on it.
func masCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("mas", args...) // #nosec G204 - fixed binary, callers pass a subcommand and an app ID
	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

// InstallApp installs a Mac App Store app by its ID (Name holds the ID for mas
// packages). mas 7 needs root and asks for the password on the terminal, so the
// caller must give it the terminal (see InputService.runInTerminal).
func (s *MasService) InstallApp(info models.Package, output io.Writer) error {
	if info.Name == "" {
		return errNoMasID
	}
	cmd := exec.Command("mas", "install", info.Name) // #nosec G204
	cmd.Stdin = os.Stdin                             // the password prompt may read it
	return ExecuteCommand(cmd, output)
}

// RemoveApp uninstalls a Mac App Store app by its ID. Like InstallApp, it needs
// the terminal for mas's password prompt.
func (s *MasService) RemoveApp(info models.Package, output io.Writer) error {
	if info.Name == "" {
		return errNoMasID
	}
	cmd := exec.Command("mas", "uninstall", info.Name) // #nosec G204
	cmd.Stdin = os.Stdin                               // the password prompt may read it
	return ExecuteCommand(cmd, output)
}
