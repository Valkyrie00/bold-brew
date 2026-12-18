// Package services provides the non-interactive Brewfile install (bbrew -f <file> --install --no-tui).
//
// It runs without the TUI: one result line per Brewfile entry goes to stdout,
// and the output of brew, flatpak and mas goes to stderr, so a script can log
// the whole run and parse the results.
package services

import (
	"fmt"
	"io"
	"strings"

	"bbrew/internal/models"
)

// Result statuses written by the non-interactive install.
const (
	InstallStatusInstalled = "ok"
	InstallStatusSkipped   = "skipped"
	InstallStatusFailed    = "failed"
)

// InstallSummary counts the outcome of a non-interactive Brewfile install.
type InstallSummary struct {
	Installed int
	Skipped   int
	Failed    int
}

// installedNamesProvider lists the installed formulae and casks (short names).
type installedNamesProvider interface {
	FetchInstalledCaskNames() map[string]bool
	FetchInstalledFormulaNames() map[string]bool
}

// brewfileInstaller installs the entries of a parsed Brewfile, one at a time.
type brewfileInstaller struct {
	brew    BrewServiceInterface
	flatpak FlatpakServiceInterface
	mas     MasServiceInterface
	data    installedNamesProvider

	results io.Writer // One tab-separated line per entry
	log     io.Writer // Command output
	summary InstallSummary
}

// RunBrewfileInstall installs every tap and package of the Brewfile at path
// that is not installed yet, without user interaction.
//
// Each entry produces one line on results: status, kind, name and detail,
// separated by tabs (for example "ok\tformula\tgit\t"). Status is
// ok (installed now), skipped or failed; kind is tap, formula, cask, flatpak or mas.
// The output of the package managers goes to log.
func RunBrewfileInstall(path string, results, log io.Writer) (InstallSummary, error) {
	result, err := parseBrewfileWithTaps(path)
	if err != nil {
		return InstallSummary{}, err
	}
	in := &brewfileInstaller{
		brew:    NewBrewService(),
		flatpak: NewFlatpakService(),
		mas:     NewMasService(),
		data:    NewDataProvider(),
		results: results,
		log:     log,
	}
	in.run(result)
	return in.summary, nil
}

// run installs the taps first, so that tap formulae and casks resolve, then the packages.
func (in *brewfileInstaller) run(result *models.BrewfileResult) {
	for _, tap := range result.Taps {
		if in.brew.IsTapInstalled(tap) {
			in.report(InstallStatusSkipped, "tap", tap, "already installed")
			continue
		}
		in.attempt("tap", tap, func() error { return in.brew.InstallTap(tap, in.log) })
	}

	installedFormulae := in.data.FetchInstalledFormulaNames()
	installedCasks := in.data.FetchInstalledCaskNames()

	var installedFlatpaks map[string]bool
	flatpakReady := false
	var installedMas map[string]bool

	for _, entry := range result.Packages {
		switch {
		case entry.IsFlatpak:
			if !in.flatpak.IsFlatpakInstalled() {
				in.report(InstallStatusSkipped, "flatpak", entry.Name, "flatpak not available")
				continue
			}
			if installedFlatpaks == nil {
				installedFlatpaks, _ = in.flatpak.GetInstalledPackages()
			}
			if installedFlatpaks[entry.Name] {
				in.report(InstallStatusSkipped, "flatpak", entry.Name, "already installed")
				continue
			}
			pkg := models.Package{Name: entry.Name, Type: models.PackageTypeFlatpak}
			in.attempt("flatpak", entry.Name, func() error {
				// Installs go to the user installation, which needs a user-level flathub remote.
				if !flatpakReady {
					if err := in.flatpak.EnsureFlathubRemote(in.log); err != nil {
						return err
					}
					flatpakReady = true
				}
				return in.flatpak.InstallPackage(pkg, in.log)
			})

		case entry.IsMas:
			if !in.mas.IsMasInstalled() {
				in.report(InstallStatusSkipped, "mas", entry.Name, "mas not available")
				continue
			}
			if entry.MasID == "" {
				in.report(InstallStatusFailed, "mas", entry.Name, "missing id")
				continue
			}
			if installedMas == nil {
				installedMas, _ = in.mas.GetInstalledApps()
			}
			if installedMas[entry.MasID] {
				in.report(InstallStatusSkipped, "mas", entry.Name, "already installed")
				continue
			}
			pkg := models.Package{Name: entry.MasID, DisplayName: entry.Name, Type: models.PackageTypeMas}
			in.attempt("mas", entry.Name, func() error { return in.mas.InstallApp(pkg, in.log) })

		default:
			kind, pkgType, installed := "formula", models.PackageTypeFormula, installedFormulae
			if entry.IsCask {
				kind, pkgType, installed = "cask", models.PackageTypeCask, installedCasks
			}
			// brew list returns short names; a tap entry is tap-qualified (user/tap/name).
			shortName := entry.Name[strings.LastIndex(entry.Name, "/")+1:]
			if installed[shortName] {
				in.report(InstallStatusSkipped, kind, entry.Name, "already installed")
				continue
			}
			pkg := models.Package{Name: entry.Name, FullName: entry.Name, Type: pkgType}
			in.attempt(kind, entry.Name, func() error { return in.brew.InstallPackage(pkg, in.log) })
		}
	}
}

// attempt runs install and reports its result.
func (in *brewfileInstaller) attempt(kind, name string, install func() error) {
	fmt.Fprintf(in.log, "==> bbrew: installing %s %s\n", kind, name)
	if err := install(); err != nil {
		in.report(InstallStatusFailed, kind, name, err.Error())
		return
	}
	in.report(InstallStatusInstalled, kind, name, "")
}

// report writes one result line and counts it.
func (in *brewfileInstaller) report(status, kind, name, detail string) {
	switch status {
	case InstallStatusInstalled:
		in.summary.Installed++
	case InstallStatusSkipped:
		in.summary.Skipped++
	case InstallStatusFailed:
		in.summary.Failed++
	}
	// Keep each result on one line with exactly four fields.
	detail = strings.Join(strings.Fields(detail), " ")
	fmt.Fprintf(in.results, "%s\t%s\t%s\t%s\n", status, kind, name, detail)
}
