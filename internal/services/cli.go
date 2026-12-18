package services

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"bbrew/internal/models"
)

// Exit codes of the CLI commands. They are part of the CLI contract.
const (
	ExitOK      = 0 // every package succeeded or was skipped
	ExitFailure = 1 // at least one package failed or was not found, or bbrew could not load data
	ExitUsage   = 2 // unknown command, unknown flag or missing argument
)

// Result status values of the CLI commands.
const (
	StatusOK       = "ok"
	StatusSkipped  = "skipped"
	StatusFailed   = "failed"
	StatusNotFound = "not_found"
)

// cliCommands are the first arguments that run a CLI command instead of the TUI.
var cliCommands = map[string]bool{
	"list":    true,
	"install": true,
	"remove":  true,
	"update":  true,
}

// IsCLICommand reports whether arg names a CLI command.
func IsCLICommand(arg string) bool { return cliCommands[arg] }

// CLIPackage is a package as the CLI prints it. The JSON field names are stable.
type CLIPackage struct {
	Name        string             `json:"name"`
	FullName    string             `json:"full_name,omitempty"`
	DisplayName string             `json:"display_name,omitempty"`
	Type        models.PackageType `json:"type"`
	Version     string             `json:"version,omitempty"`
	Installed   bool               `json:"installed"`
	Outdated    bool               `json:"outdated"`
	Deprecated  bool               `json:"deprecated,omitempty"`
	Disabled    bool               `json:"disabled,omitempty"`
	Description string             `json:"description,omitempty"`
	Homepage    string             `json:"homepage,omitempty"`
}

// CLIResult is the outcome of one action on one package (or tap).
type CLIResult struct {
	Name   string `json:"name"`
	Type   string `json:"type,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// CLIReport is the JSON document every action command prints on stdout.
type CLIReport struct {
	Command string      `json:"command"`
	OK      bool        `json:"ok"`
	Error   string      `json:"error,omitempty"`
	Results []CLIResult `json:"results"`
}

// CLIList is the JSON document `bbrew list --json` prints on stdout.
type CLIList struct {
	Command  string       `json:"command"`
	OK       bool         `json:"ok"`
	Error    string       `json:"error,omitempty"`
	Packages []CLIPackage `json:"packages"`
}

// usageError marks errors caused by the command line, which exit with ExitUsage.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usageErrorf(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

// errNotFound means a package name matched nothing.
var errNotFound = errors.New("package not found")

// newCLIApp returns the services the CLI runs on. Command output goes to diag,
// never to a TUI. Tests replace it with fakes.
var newCLIApp = func(diag io.Writer) *AppService {
	return &AppService{
		packages:       new([]models.Package),
		dataProvider:   NewDataProvider(),
		brewService:    NewBrewService(),
		flatpakService: NewFlatpakService(),
		masService:     NewMasService(),
		diag:           diag,
	}
}

// cli runs one CLI command. Results go to stdout; progress and the output of
// brew, flatpak and mas go to stderr, so stdout stays machine-readable.
type cli struct {
	app    *AppService
	stdout io.Writer
	stderr io.Writer
	json   bool
}

// RunCLI runs the CLI command in args (args[0] is the command name) and
// returns the process exit code. It never reads stdin or prompts.
func RunCLI(args []string, stdout, stderr io.Writer) int {
	c := &cli{app: newCLIApp(stderr), stdout: stdout, stderr: stderr}
	if len(args) == 0 {
		PrintCLIUsage(stderr)
		return ExitUsage
	}

	var err error
	switch args[0] {
	case "list":
		err = c.list(args[1:])
	case "install":
		err = c.action("install", args[1:])
	case "remove":
		err = c.action("remove", args[1:])
	case "update":
		err = c.action("update", args[1:])
	default:
		err = usageErrorf("unknown command %q", args[0])
	}

	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, flag.ErrHelp):
		return ExitOK
	case errors.Is(err, errReported):
		return ExitFailure
	}

	var uerr usageError
	if errors.As(err, &uerr) {
		fmt.Fprintf(stderr, "bbrew: %v\n", err)
		fmt.Fprintf(stderr, "Run 'bbrew --help' for usage.\n")
		if c.json {
			c.printJSON(CLIReport{Command: args[0], Error: err.Error(), Results: []CLIResult{}})
		}
		return ExitUsage
	}

	fmt.Fprintf(stderr, "bbrew: %v\n", err)
	if c.json {
		c.printJSON(CLIReport{Command: args[0], Error: err.Error(), Results: []CLIResult{}})
	}
	return ExitFailure
}

// errReported means the command printed its results and at least one failed.
var errReported = errors.New("one or more packages failed")

// PrintCLIUsage prints the CLI part of the help text.
func PrintCLIUsage(w io.Writer) {
	fmt.Fprint(w, `Commands (no TUI, no prompts; add --json for machine-readable output):
  bbrew list [--installed] [--outdated] [--type T] [--json]
  bbrew install [--type T] [--json] <name>...
  bbrew remove  [--type T] [--json] <name>...
  bbrew update  [--type T] [--json] <name>...
  bbrew update --all [--type T] [--json]

  --type T limits names and lists to one source: formula, cask, flatpak or mas.
  Results go to stdout, brew/flatpak/mas output to stderr.
  Exit codes: 0 success, 1 a package failed or was not found, 2 usage error.
`)
}

// newFlagSet returns a flag set that reports errors instead of exiting.
func (c *cli) newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("bbrew "+name, flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	fs.BoolVar(&c.json, "json", false, "print JSON on stdout")
	fs.Usage = func() { PrintCLIUsage(c.stderr) }
	return fs
}

// parseArgs parses flags that may come before, between or after the positional
// arguments, and returns the positional ones.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usageError{err.Error()}
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

// parseType validates a --type value. An empty value means any type.
func parseType(value string) (models.PackageType, error) {
	switch t := models.PackageType(value); t {
	case "", models.PackageTypeFormula, models.PackageTypeCask, models.PackageTypeFlatpak, models.PackageTypeMas:
		return t, nil
	default:
		return "", usageErrorf("invalid --type %q (want formula, cask, flatpak or mas)", value)
	}
}

// loadPackages loads the Homebrew packages with a fresh install status. The
// catalog comes from the cache like in the TUI, but the installed list is read
// from brew every time, since scripts act on it right away.
func (s *AppService) loadPackages() error {
	if _, err := s.brewService.GetBrewVersion(); err != nil {
		return fmt.Errorf("homebrew is not available: %w", err)
	}
	if dp, ok := s.dataProvider.(*DataProvider); ok {
		dp.refreshInstalled()
	}
	if err := s.dataProvider.SetupData(false); err != nil {
		return fmt.Errorf("failed to load Homebrew data: %w", err)
	}
	s.packages = s.dataProvider.GetPackages()
	return nil
}

// refreshInstalled rewrites the installed-package cache from brew.
func (d *DataProvider) refreshInstalled() {
	if _, _, err := d.GetInstalledV2(true); err == nil {
		return
	}
	_, _ = d.GetInstalledFormulae(true)
	_, _ = d.GetInstalledCasks(true)
}

// flatpaks returns the Flathub apps and installed Flatpaks, or nil without flatpak.
func (c *cli) flatpaks() []models.Package {
	if c.app.flatpakService == nil || !c.app.flatpakService.IsFlatpakInstalled() {
		return nil
	}
	return c.app.loadFlatpakPackages()
}

func toCLIPackage(pkg models.Package) CLIPackage {
	return CLIPackage{
		Name:        pkg.Name,
		FullName:    pkg.FullName,
		DisplayName: pkg.DisplayName,
		Type:        pkg.Type,
		Version:     pkg.Version,
		Installed:   pkg.LocallyInstalled,
		Outdated:    pkg.Outdated,
		Deprecated:  pkg.Deprecated,
		Disabled:    pkg.Disabled,
		Description: pkg.Description,
		Homepage:    pkg.Homepage,
	}
}

// list prints the known packages, optionally only installed or outdated ones.
func (c *cli) list(args []string) error {
	fs := c.newFlagSet("list")
	installed := fs.Bool("installed", false, "only installed packages")
	outdated := fs.Bool("outdated", false, "only outdated packages")
	typeFlag := fs.String("type", "", "only this package type")
	positional, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usageErrorf("list takes no arguments, got %q", positional[0])
	}
	pkgType, err := parseType(*typeFlag)
	if err != nil {
		return err
	}

	var all []models.Package
	if pkgType != models.PackageTypeFlatpak && pkgType != models.PackageTypeMas {
		if err := c.app.loadPackages(); err != nil {
			return err
		}
		all = append(all, *c.app.packages...)
	}
	if pkgType == "" || pkgType == models.PackageTypeFlatpak {
		all = *withFlatpaks(all, c.flatpaks())
	}
	if pkgType == models.PackageTypeMas {
		all = c.masPackages()
	}

	result := CLIList{Command: "list", OK: true, Packages: []CLIPackage{}}
	for _, pkg := range all {
		if pkgType != "" && pkg.Type != pkgType {
			continue
		}
		if *installed && !pkg.LocallyInstalled {
			continue
		}
		if *outdated && (!pkg.LocallyInstalled || !pkg.Outdated) {
			continue
		}
		result.Packages = append(result.Packages, toCLIPackage(pkg))
	}

	if c.json {
		c.printJSON(result)
		return nil
	}
	for _, p := range result.Packages {
		state := "-"
		switch {
		case p.Installed && p.Outdated:
			state = "outdated"
		case p.Installed:
			state = "installed"
		}
		version := p.Version
		if version == "" {
			version = "-"
		}
		fmt.Fprintf(c.stdout, "%s\t%s\t%s\t%s\n", p.Name, p.Type, version, state)
	}
	return nil
}

// masPackages returns the installed Mac App Store apps (by ID), or nil without mas.
func (c *cli) masPackages() []models.Package {
	if c.app.masService == nil || !c.app.masService.IsMasInstalled() {
		return nil
	}
	installed, _ := c.app.masService.GetInstalledApps()
	packages := make([]models.Package, 0, len(installed))
	for id := range installed {
		packages = append(packages, models.Package{Name: id, Type: models.PackageTypeMas, LocallyInstalled: true})
	}
	return packages
}

// cliOp is one CLI action: what it runs and when a package is skipped.
type cliOp struct {
	name       string
	verb       string // progress line on stderr, e.g. "Installing"
	skip       func(models.Package) bool
	skipReason string
	run        func(models.Package, io.Writer) error
}

func (c *cli) op(name string) cliOp {
	ops := packageOps{brew: c.app.brewService, flatpak: c.app.flatpakService, mas: c.app.masService}
	switch name {
	case "install":
		return cliOp{name, "Installing", skipInstall, skipReasonInstalled, ops.install}
	case "remove":
		return cliOp{name, "Removing", skipRemove, skipReasonNotInstalled, ops.remove}
	default:
		return cliOp{name, "Updating", skipUpdate, skipReasonNotUpdatable, ops.update}
	}
}

// action runs install, remove or update on the named packages.
func (c *cli) action(name string, args []string) error {
	fs := c.newFlagSet(name)
	typeFlag := fs.String("type", "", "package type of the names")
	all := false
	if name == "update" {
		fs.BoolVar(&all, "all", false, "update every outdated package")
	}
	names, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	pkgType, err := parseType(*typeFlag)
	if err != nil {
		return err
	}
	if all && len(names) > 0 {
		return usageErrorf("update --all takes no package names")
	}
	if !all && len(names) == 0 {
		return usageErrorf("%s needs at least one package name", name)
	}

	if pkgType != models.PackageTypeFlatpak && pkgType != models.PackageTypeMas {
		if err := c.app.loadPackages(); err != nil {
			return err
		}
	}

	if all {
		return c.report(name, c.updateAll(pkgType))
	}

	op := c.op(name)
	var results []CLIResult
	var flatpaks []models.Package
	flatpaksLoaded := false
	for _, n := range names {
		pkg, err := c.resolve(n, pkgType, func() []models.Package {
			if !flatpaksLoaded {
				flatpaks, flatpaksLoaded = c.flatpaks(), true
			}
			return flatpaks
		})
		if err != nil {
			results = append(results, CLIResult{Name: n, Type: string(pkgType), Status: StatusNotFound, Reason: err.Error()})
			continue
		}
		results = append(results, c.apply(op, pkg))
	}
	return c.report(name, results)
}

// resolve finds the package a name refers to. Homebrew packages match by short
// or tap-qualified name, Flatpaks by app ID, Mac App Store apps by numeric ID
// (with --type mas). With an explicit Homebrew type, a name missing from the
// catalog is passed on to brew, which knows taps bbrew has not loaded.
func (c *cli) resolve(name string, pkgType models.PackageType, flatpaks func() []models.Package) (models.Package, error) {
	switch pkgType {
	case models.PackageTypeMas:
		installed := map[string]bool{}
		if c.app.masService != nil && c.app.masService.IsMasInstalled() {
			installed, _ = c.app.masService.GetInstalledApps()
		}
		return models.Package{Name: name, Type: models.PackageTypeMas, LocallyInstalled: installed[name]}, nil
	case models.PackageTypeFlatpak:
		for _, pkg := range flatpaks() {
			if pkg.Name == name {
				return pkg, nil
			}
		}
		return models.Package{}, fmt.Errorf("%w: no Flatpak app %q", errNotFound, name)
	}

	for _, pkg := range *c.app.packages {
		if (pkg.Name == name || pkg.FullName == name) && (pkgType == "" || pkg.Type == pkgType) {
			return pkg, nil
		}
	}

	if pkgType == "" {
		// A tap-qualified name (user/repo/name) can be installed without bbrew
		// knowing it: brew taps the repository itself.
		if strings.Count(name, "/") == 2 {
			return c.unlistedBrewPackage(name, models.PackageTypeFormula), nil
		}
		for _, pkg := range flatpaks() {
			if pkg.Name == name {
				return pkg, nil
			}
		}
		return models.Package{}, fmt.Errorf("%w: %q (use --type to pick a source)", errNotFound, name)
	}
	return c.unlistedBrewPackage(name, pkgType), nil
}

// unlistedBrewPackage builds a Homebrew package that is not in the catalog,
// reading its install status from brew list.
func (c *cli) unlistedBrewPackage(name string, pkgType models.PackageType) models.Package {
	short := name[strings.LastIndex(name, "/")+1:]
	var installed map[string]bool
	if pkgType == models.PackageTypeCask {
		installed = c.app.dataProvider.FetchInstalledCaskNames()
	} else {
		installed = c.app.dataProvider.FetchInstalledFormulaNames()
	}
	pkg := models.Package{Name: short, Type: pkgType, LocallyInstalled: installed[short]}
	if short != name {
		pkg.FullName = name
	}
	return pkg
}

// apply runs op on pkg and returns its result.
func (c *cli) apply(op cliOp, pkg models.Package) CLIResult {
	result := CLIResult{Name: pkg.BrewName(), Type: string(pkg.Type)}
	if op.skip(pkg) {
		result.Status, result.Reason = StatusSkipped, op.skipReason
		fmt.Fprintf(c.stderr, "==> Skipping %s (%s)\n", result.Name, op.skipReason)
		return result
	}
	fmt.Fprintf(c.stderr, "==> %s %s\n", op.verb, result.Name)
	if err := op.run(pkg, c.stderr); err != nil {
		result.Status, result.Reason = StatusFailed, err.Error()
		return result
	}
	result.Status = StatusOK
	return result
}

// updateAll updates every outdated Homebrew package, one by one so each gets
// a result, and then all Flatpaks in one flatpak update.
func (c *cli) updateAll(pkgType models.PackageType) []CLIResult {
	results := []CLIResult{}
	op := c.op("update")
	if pkgType != models.PackageTypeFlatpak && pkgType != models.PackageTypeMas {
		for _, pkg := range *c.app.packages {
			if pkg.LocallyInstalled && pkg.Outdated && (pkgType == "" || pkg.Type == pkgType) {
				results = append(results, c.apply(op, pkg))
			}
		}
	}
	if (pkgType == "" || pkgType == models.PackageTypeFlatpak) &&
		c.app.flatpakService != nil && c.app.flatpakService.IsFlatpakInstalled() {
		fmt.Fprintln(c.stderr, "==> Updating all Flatpak apps")
		result := CLIResult{Name: "all", Type: string(models.PackageTypeFlatpak), Status: StatusOK}
		if err := c.app.flatpakService.UpdateAllPackages(c.stderr); err != nil {
			result.Status, result.Reason = StatusFailed, err.Error()
		}
		results = append(results, result)
	}
	return results
}

// report prints the results and returns errReported when any failed.
func (c *cli) report(command string, results []CLIResult) error {
	if results == nil {
		results = []CLIResult{}
	}
	ok := true
	for _, r := range results {
		if r.Status == StatusFailed || r.Status == StatusNotFound {
			ok = false
		}
	}

	if c.json {
		c.printJSON(CLIReport{Command: command, OK: ok, Results: results})
	} else {
		for _, r := range results {
			line := fmt.Sprintf("%s\t%s\t%s", r.Status, r.Type, r.Name)
			if r.Reason != "" {
				line += "\t" + r.Reason
			}
			fmt.Fprintln(c.stdout, line)
		}
	}
	if !ok {
		return errReported
	}
	return nil
}

func (c *cli) printJSON(v any) {
	enc := json.NewEncoder(c.stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v) // #nosec G104 - nothing useful to do if stdout is closed
}
