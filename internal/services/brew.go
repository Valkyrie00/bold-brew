package services

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"bbrew/internal/models"
)

// brewEnv returns the environment variables for non-interactive Homebrew execution.
// This ensures commands don't hang waiting for user input (Homebrew 6+ ask mode)
// and is backward-compatible with older Homebrew versions.
func brewEnv() []string {
	return append(os.Environ(),
		"NONINTERACTIVE=1",
		"HOMEBREW_NO_AUTO_UPDATE=1",
		"HOMEBREW_NO_ENV_HINTS=1",
	)
}

// brewCommand creates an exec.Cmd for brew with non-interactive environment settings.
// Setsid places the process in its own session so sudo cannot open /dev/tty,
// preventing password prompts from hanging the TUI.
func brewCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("brew", args...) // #nosec G204 - fixed binary, args are brew subcommands and package names
	cmd.Stdin = nil
	cmd.Env = brewEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

// brewCommandContext creates a context-aware exec.Cmd for brew with non-interactive settings.
func brewCommandContext(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "brew", args...) // #nosec G204 - fixed binary, as in brewCommand
	cmd.Stdin = nil
	cmd.Env = brewEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

// packageArgs builds the brew arguments for a package action. It uses the
// tap-qualified name, so a tap package never resolves to a core one.
func packageArgs(verb string, info models.Package) []string {
	if info.Type == models.PackageTypeCask {
		return []string{verb, "--cask", info.BrewName()}
	}
	return []string{verb, info.BrewName()}
}

// BrewServiceInterface defines the contract for Homebrew operations.
// BrewService is a pure executor of brew commands - it does NOT hold data.
// For data retrieval, use DataProviderInterface.
type BrewServiceInterface interface {
	GetBrewVersion() (string, error)
	UpdateHomebrew() error
	UpdateAllPackages(output io.Writer) error
	UpdatePackage(info models.Package, output io.Writer) error
	RemovePackage(info models.Package, output io.Writer) error
	InstallPackage(info models.Package, output io.Writer) error
	PinPackage(info models.Package, output io.Writer) error
	UnpinPackage(info models.Package, output io.Writer) error
	InstallTap(tapName, url string, output io.Writer) error
	TrustTap(tapName string, output io.Writer) error
	IsTapInstalled(tapName string) bool
}

// BrewService provides methods to execute Homebrew commands.
// It is a pure executor - no data storage. Use DataProvider for data.
type BrewService struct {
	brewVersion string
}

// NewBrewService creates a new instance of BrewService.
var NewBrewService = func() BrewServiceInterface {
	return &BrewService{}
}

// GetBrewVersion retrieves the version of Homebrew installed on the system, caching it for future calls.
func (s *BrewService) GetBrewVersion() (string, error) {
	if s.brewVersion != "" {
		return s.brewVersion, nil
	}

	cmd := brewCommand("--version")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	s.brewVersion = strings.TrimSpace(string(output))
	return s.brewVersion, nil
}

// UpdateHomebrew updates the Homebrew package manager by running the `brew update` command.
func (s *BrewService) UpdateHomebrew() error {
	cmd := brewCommand("update")
	return cmd.Run()
}

// UpdateAllPackages upgrades all outdated packages.
func (s *BrewService) UpdateAllPackages(output io.Writer) error {
	cmd := brewCommand("upgrade") // #nosec G204
	return ExecuteCommand(cmd, output)
}

// UpdatePackage upgrades a specific package.
func (s *BrewService) UpdatePackage(info models.Package, output io.Writer) error {
	cmd := brewCommand(packageArgs("upgrade", info)...) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// RemovePackage uninstalls a package.
func (s *BrewService) RemovePackage(info models.Package, output io.Writer) error {
	cmd := brewCommand(packageArgs("uninstall", info)...) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// InstallPackage installs a package.
func (s *BrewService) InstallPackage(info models.Package, output io.Writer) error {
	cmd := brewCommand(packageArgs("install", info)...) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// PinPackage holds a package at its installed version (`brew pin`).
// Casks need Homebrew 5.1.12 or later.
func (s *BrewService) PinPackage(info models.Package, output io.Writer) error {
	cmd := brewCommand(packageArgs("pin", info)...) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// UnpinPackage lets a pinned package be upgraded and removed again (`brew unpin`).
func (s *BrewService) UnpinPackage(info models.Package, output io.Writer) error {
	cmd := brewCommand(packageArgs("unpin", info)...) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// InstallTap installs a Homebrew tap, from url when given (GitHub otherwise).
// It doesn't trust the tap: see TrustTap. (It used to pass --force, which only
// forces tapping Homebrew's own taps under API mode and never trusted anything.)
func (s *BrewService) InstallTap(tapName, url string, output io.Writer) error {
	args := []string{"tap", tapName}
	if url != "" {
		args = append(args, url)
	}
	cmd := brewCommand(args...) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// TrustTap lets Homebrew load the tap's formulae and casks (Homebrew 7+ refuses
// untrusted taps).
func (s *BrewService) TrustTap(tapName string, output io.Writer) error {
	cmd := brewCommand("trust", "--tap", tapName) // #nosec G204
	return ExecuteCommand(cmd, output)
}

// IsTapInstalled checks if a tap is already installed.
func (s *BrewService) IsTapInstalled(tapName string) bool {
	cmd := brewCommand("tap")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	taps := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, tap := range taps {
		if strings.TrimSpace(tap) == tapName {
			return true
		}
	}
	return false
}
