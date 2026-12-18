package services

import (
	"bbrew/internal/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// httpClient is a shared HTTP client with a reasonable timeout for API calls.
var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

// API URLs for Homebrew data
const (
	formulaeAPIURL      = "https://formulae.brew.sh/api/formula.json"
	caskAPIURL          = "https://formulae.brew.sh/api/cask.json"
	analyticsAPIURL     = "https://formulae.brew.sh/api/analytics/install-on-request/90d.json"
	caskAnalyticsAPIURL = "https://formulae.brew.sh/api/analytics/cask-install/90d.json"
)

// Cache file names
const (
	cacheFileInstalled      = "installed.json"
	cacheFileInstalledCasks = "installed-casks.json"
	cacheFileInstalledV2    = "installed-v2.json" // Unified v2 format (Homebrew 6+)
	cacheFileFormulae       = "formula.json"
	cacheFileCasks          = "cask.json"
	cacheFileAnalytics      = "analytics.json"
	cacheFileCaskAnalytics  = "cask-analytics.json"
	cacheFileTapPackages    = "tap-packages.json"
)

// DataProviderInterface defines the contract for data operations.
// DataProvider is the central repository for all Homebrew package data.
type DataProviderInterface interface {
	// Setup and retrieval
	SetupData(forceRefresh bool) error
	GetPackages() *[]models.Package

	// Installation status checks (runs brew list command)
	RefreshInstalled() error
	FetchInstalledCaskNames() map[string]bool
	FetchInstalledFormulaNames() map[string]bool

	// Tap packages - gets from cache or fetches via brew info
	GetTapPackages(entries []models.BrewfileEntry, existingPackages map[string]models.Package, forceRefresh bool) ([]models.Package, error)
	// Same lookup without running brew: unknown entries are returned as placeholders
	GetCachedTapPackages(entries []models.BrewfileEntry, existingPackages map[string]models.Package) []models.Package

	// Flatpak packages
	GetFlatpakPackages(entries []models.BrewfileEntry, installedIDs map[string]bool, metadata map[string]models.Package) ([]models.Package, error)
}

// DataProvider implements DataProviderInterface.
// It is the central repository for all Homebrew package data.
type DataProvider struct {
	// Formula lists
	installedFormulae *[]models.Formula
	remoteFormulae    *[]models.Formula
	formulaeAnalytics map[string]models.AnalyticsItem

	// Cask lists
	installedCasks *[]models.Cask
	remoteCasks    *[]models.Cask
	caskAnalytics  map[string]models.AnalyticsItem

	prefixPath string
}

// NewDataProvider creates a new DataProvider instance with initialized data structures.
func NewDataProvider() *DataProvider {
	return &DataProvider{
		installedFormulae: new([]models.Formula),
		remoteFormulae:    new([]models.Formula),
		installedCasks:    new([]models.Cask),
		remoteCasks:       new([]models.Cask),
	}
}

// fetchFromAPI downloads data from a URL using the shared HTTP client with timeout.
func fetchFromAPI(url string) ([]byte, error) {
	resp, err := httpClient.Get(url) // #nosec G107 - URLs are internal constants
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed: %s returned HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// getPrefixPath returns the Homebrew prefix path, caching it.
func (d *DataProvider) getPrefixPath() string {
	if d.prefixPath != "" {
		return d.prefixPath
	}
	cmd := brewCommand("--prefix")
	output, err := cmd.Output()
	if err != nil {
		d.prefixPath = "Unknown"
		return d.prefixPath
	}
	d.prefixPath = strings.TrimSpace(string(output))
	return d.prefixPath
}

// GetInstalledFormulae retrieves installed formulae, optionally using cache.
func (d *DataProvider) GetInstalledFormulae(forceRefresh bool) ([]models.Formula, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	if !forceRefresh {
		if data := readCacheFileWithTTL(cacheFileInstalled, 10, cacheShortTTL); data != nil {
			var formulae []models.Formula
			if err := json.Unmarshal(data, &formulae); err == nil {
				d.markFormulaeAsInstalled(&formulae)
				return formulae, nil
			}
		}
	}

	cmd := brewCommand("info", "--json=v1", "--installed")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var formulae []models.Formula
	if err := json.Unmarshal(output, &formulae); err != nil {
		return nil, err
	}

	d.markFormulaeAsInstalled(&formulae)
	writeCacheFile(cacheFileInstalled, output)
	return formulae, nil
}

// markFormulaeAsInstalled sets LocallyInstalled and LocalPath for formulae.
func (d *DataProvider) markFormulaeAsInstalled(formulae *[]models.Formula) {
	prefix := d.getPrefixPath()
	for i := range *formulae {
		(*formulae)[i].LocallyInstalled = true
		(*formulae)[i].LocalPath = filepath.Join(prefix, "Cellar", (*formulae)[i].Name)
	}
}

// GetInstalledCasks retrieves installed casks, optionally using cache.
func (d *DataProvider) GetInstalledCasks(forceRefresh bool) ([]models.Cask, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	if !forceRefresh {
		if data := readCacheFileWithTTL(cacheFileInstalledCasks, 10, cacheShortTTL); data != nil {
			var response struct {
				Casks []models.Cask `json:"casks"`
			}
			if err := json.Unmarshal(data, &response); err == nil {
				d.markCasksAsInstalled(&response.Casks)
				return response.Casks, nil
			}
		}
	}

	// Get list of installed cask names
	listCmd := brewCommand("list", "--cask")
	listOutput, err := listCmd.Output()
	if err != nil {
		return []models.Cask{}, nil // No casks installed
	}

	caskNames := strings.Split(strings.TrimSpace(string(listOutput)), "\n")
	if len(caskNames) == 0 || (len(caskNames) == 1 && caskNames[0] == "") {
		return []models.Cask{}, nil
	}

	// Get info for each installed cask
	args := append([]string{"info", "--json=v2", "--cask"}, caskNames...)
	infoCmd := brewCommand(args...)
	infoOutput, err := infoCmd.Output()
	if err != nil {
		return []models.Cask{}, nil
	}

	var response struct {
		Casks []models.Cask `json:"casks"`
	}
	if err := json.Unmarshal(infoOutput, &response); err != nil {
		return nil, err
	}

	d.markCasksAsInstalled(&response.Casks)
	writeCacheFile(cacheFileInstalledCasks, infoOutput)
	return response.Casks, nil
}

// markCasksAsInstalled sets LocallyInstalled for casks.
func (d *DataProvider) markCasksAsInstalled(casks *[]models.Cask) {
	for i := range *casks {
		(*casks)[i].LocallyInstalled = true
	}
}

// installedV2Response represents the JSON output from `brew info --installed --json=v2`.
// Available in Homebrew 6.0+, this returns both formulae and casks in one call.
type installedV2Response struct {
	Formulae []models.Formula `json:"formulae"`
	Casks    []models.Cask    `json:"casks"`
}

// GetInstalledV2 fetches all installed packages (formulae + casks) via `brew info --installed --json=v2`.
// This single command replaces separate GetInstalledFormulae + GetInstalledCasks calls.
// Returns (formulae, casks, error). On error (e.g. Homebrew < 6), callers should fall back.
func (d *DataProvider) GetInstalledV2(forceRefresh bool) ([]models.Formula, []models.Cask, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, nil, err
	}

	if !forceRefresh {
		if data := readCacheFileWithTTL(cacheFileInstalledV2, 10, cacheShortTTL); data != nil {
			var resp installedV2Response
			if err := json.Unmarshal(data, &resp); err == nil {
				d.markFormulaeAsInstalled(&resp.Formulae)
				d.markCasksAsInstalled(&resp.Casks)
				return resp.Formulae, resp.Casks, nil
			}
		}
	}

	cmd := brewCommand("info", "--installed", "--json=v2")
	output, err := cmd.Output()
	if err != nil {
		return nil, nil, err
	}

	var resp installedV2Response
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, nil, err
	}

	d.markFormulaeAsInstalled(&resp.Formulae)
	d.markCasksAsInstalled(&resp.Casks)
	writeCacheFile(cacheFileInstalledV2, output)
	return resp.Formulae, resp.Casks, nil
}

// GetRemoteFormulae retrieves remote formulae from API, optionally using cache.
func (d *DataProvider) GetRemoteFormulae(forceRefresh bool) ([]models.Formula, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	if !forceRefresh {
		if data := readCacheFile(cacheFileFormulae, 1000); data != nil {
			var formulae []models.Formula
			if err := json.Unmarshal(data, &formulae); err == nil && len(formulae) > 0 {
				return formulae, nil
			}
		}
	}

	body, err := fetchFromAPI(formulaeAPIURL)
	if err != nil {
		return nil, err
	}

	var formulae []models.Formula
	if err := json.Unmarshal(body, &formulae); err != nil {
		return nil, err
	}

	writeCacheFile(cacheFileFormulae, body)
	return formulae, nil
}

// GetRemoteCasks retrieves remote casks from API, optionally using cache.
func (d *DataProvider) GetRemoteCasks(forceRefresh bool) ([]models.Cask, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	if !forceRefresh {
		if data := readCacheFile(cacheFileCasks, 1000); data != nil {
			var casks []models.Cask
			if err := json.Unmarshal(data, &casks); err == nil && len(casks) > 0 {
				return casks, nil
			}
		}
	}

	body, err := fetchFromAPI(caskAPIURL)
	if err != nil {
		return nil, err
	}

	var casks []models.Cask
	if err := json.Unmarshal(body, &casks); err != nil {
		return nil, err
	}

	writeCacheFile(cacheFileCasks, body)
	return casks, nil
}

// GetFormulaeAnalytics retrieves formulae analytics from API, optionally using cache.
func (d *DataProvider) GetFormulaeAnalytics(forceRefresh bool) (map[string]models.AnalyticsItem, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	if !forceRefresh {
		if data := readCacheFile(cacheFileAnalytics, 100); data != nil {
			analytics := models.Analytics{}
			if err := json.Unmarshal(data, &analytics); err == nil && len(analytics.Items) > 0 {
				result := make(map[string]models.AnalyticsItem)
				for _, f := range analytics.Items {
					result[f.Formula] = f
				}
				return result, nil
			}
		}
	}

	body, err := fetchFromAPI(analyticsAPIURL)
	if err != nil {
		return nil, err
	}

	analytics := models.Analytics{}
	if err := json.Unmarshal(body, &analytics); err != nil {
		return nil, err
	}

	result := make(map[string]models.AnalyticsItem)
	for _, f := range analytics.Items {
		result[f.Formula] = f
	}

	writeCacheFile(cacheFileAnalytics, body)
	return result, nil
}

// GetCaskAnalytics retrieves cask analytics from API, optionally using cache.
func (d *DataProvider) GetCaskAnalytics(forceRefresh bool) (map[string]models.AnalyticsItem, error) {
	if err := ensureCacheDir(); err != nil {
		return nil, err
	}

	if !forceRefresh {
		if data := readCacheFile(cacheFileCaskAnalytics, 100); data != nil {
			analytics := models.Analytics{}
			if err := json.Unmarshal(data, &analytics); err == nil && len(analytics.Items) > 0 {
				result := make(map[string]models.AnalyticsItem)
				for _, c := range analytics.Items {
					if c.Cask != "" {
						result[c.Cask] = c
					}
				}
				return result, nil
			}
		}
	}

	body, err := fetchFromAPI(caskAnalyticsAPIURL)
	if err != nil {
		return nil, err
	}

	analytics := models.Analytics{}
	if err := json.Unmarshal(body, &analytics); err != nil {
		return nil, err
	}

	result := make(map[string]models.AnalyticsItem)
	for _, c := range analytics.Items {
		if c.Cask != "" {
			result[c.Cask] = c
		}
	}

	writeCacheFile(cacheFileCaskAnalytics, body)
	return result, nil
}

// lookupTapPackages resolves entries from existingPackages and, unless forceRefresh
// is set, the tap cache. It returns the names that still need to be fetched.
func lookupTapPackages(entries []models.BrewfileEntry, existingPackages map[string]models.Package, forceRefresh bool) (result []models.Package, missingCasks, missingFormulae []string) {
	result = make([]models.Package, 0)

	// 1. Get from cache (if not forceRefresh)
	cachedPackages := make(map[string]models.Package)
	if !forceRefresh {
		if data := readCacheFileWithTTL(cacheFileTapPackages, 10, cacheShortTTL); data != nil {
			var packages []models.Package
			if err := json.Unmarshal(data, &packages); err == nil {
				for _, pkg := range packages {
					indexPackage(cachedPackages, pkg)
				}
			}
		}
	}

	// 2. Collect packages from existingPackages (already loaded from APIs)
	// and packages from cache, tracking what we still need to fetch
	for _, entry := range entries {
		if entry.IsFlatpak || entry.IsMas {
			continue
		}

		// Check if already in existingPackages (from API)
		if pkg, exists := existingPackages[entry.Name]; exists {
			result = append(result, pkg)
			continue
		}

		// Check if in cache
		if pkg, exists := cachedPackages[entry.Name]; exists {
			result = append(result, pkg)
			continue
		}

		// Need to fetch this package
		if entry.IsCask {
			missingCasks = append(missingCasks, entry.Name)
		} else {
			missingFormulae = append(missingFormulae, entry.Name)
		}
	}

	return result, missingCasks, missingFormulae
}

// GetCachedTapPackages is the non-blocking variant of GetTapPackages used at startup:
// it never runs brew or writes the cache, and returns placeholders for unknown entries.
func (d *DataProvider) GetCachedTapPackages(entries []models.BrewfileEntry, existingPackages map[string]models.Package) []models.Package {
	result, missingCasks, missingFormulae := lookupTapPackages(entries, existingPackages, false)
	for _, name := range missingCasks {
		result = append(result, placeholderPackage(name, models.PackageTypeCask, "Loading package info..."))
	}
	for _, name := range missingFormulae {
		result = append(result, placeholderPackage(name, models.PackageTypeFormula, "Loading package info..."))
	}
	return result
}

func placeholderPackage(name string, pkgType models.PackageType, description string) models.Package {
	return models.Package{Name: name, DisplayName: name, Description: description, Type: pkgType}
}

// GetTapPackages retrieves package info for third-party tap entries.
// It checks cache first, then fetches missing packages via `brew info`.
// Results are cached for faster subsequent lookups.
func (d *DataProvider) GetTapPackages(entries []models.BrewfileEntry, existingPackages map[string]models.Package, forceRefresh bool) ([]models.Package, error) {
	if len(entries) == 0 {
		return nil, nil
	}

	result, missingCasks, missingFormulae := lookupTapPackages(entries, existingPackages, forceRefresh)

	// 3. Fetch missing packages via brew info
	if len(missingCasks) > 0 {
		fetched := d.fetchPackagesInfo(missingCasks, true)
		for _, name := range missingCasks {
			if pkg, exists := fetched[name]; exists {
				result = append(result, pkg)
			} else {
				// Fallback for packages that couldn't be fetched
				result = append(result, placeholderPackage(name, models.PackageTypeCask, "(unable to load package info)"))
			}
		}
	}

	if len(missingFormulae) > 0 {
		fetched := d.fetchPackagesInfo(missingFormulae, false)
		for _, name := range missingFormulae {
			if pkg, exists := fetched[name]; exists {
				result = append(result, pkg)
			} else {
				// Fallback for packages that couldn't be fetched
				result = append(result, placeholderPackage(name, models.PackageTypeFormula, "(unable to load package info)"))
			}
		}
	}

	// 4. Save all tap packages to cache
	if len(result) > 0 {
		if err := ensureCacheDir(); err == nil {
			if data, err := json.Marshal(result); err == nil {
				writeCacheFile(cacheFileTapPackages, data)
			}
		}
	}

	return result, nil
}

// indexPackage stores pkg under its short name and its tap-qualified name, since a
// Brewfile may use either "name" or "user/repo/name".
func indexPackage(index map[string]models.Package, pkg models.Package) {
	index[pkg.Name] = pkg
	if pkg.FullName != "" {
		index[pkg.FullName] = pkg
	}
}

// fetchPackagesInfo retrieves package info via brew info command.
func (d *DataProvider) fetchPackagesInfo(names []string, isCask bool) map[string]models.Package {
	result := make(map[string]models.Package)
	if len(names) == 0 {
		return result
	}

	var cmd *exec.Cmd
	if isCask {
		args := append([]string{"info", "--json=v2", "--cask"}, names...)
		cmd = brewCommand(args...)
	} else {
		args := append([]string{"info", "--json=v1"}, names...)
		cmd = brewCommand(args...)
	}

	output, err := cmd.Output()
	if err != nil {
		// Try individual fetches as fallback
		for _, name := range names {
			if pkg := d.fetchSinglePackageInfo(name, isCask); pkg != nil {
				result[name] = *pkg
			}
		}
		return result
	}

	if isCask {
		var response struct {
			Casks []models.Cask `json:"casks"`
		}
		if err := json.Unmarshal(output, &response); err == nil {
			for _, cask := range response.Casks {
				c := cask
				pkg := models.NewPackageFromCask(&c)
				indexPackage(result, pkg)
			}
		}
	} else {
		var formulae []models.Formula
		if err := json.Unmarshal(output, &formulae); err == nil {
			for _, formula := range formulae {
				f := formula
				pkg := models.NewPackageFromFormula(&f)
				indexPackage(result, pkg)
			}
		}
	}

	return result
}

// fetchSinglePackageInfo fetches info for a single package.
func (d *DataProvider) fetchSinglePackageInfo(name string, isCask bool) *models.Package {
	var cmd *exec.Cmd
	if isCask {
		cmd = brewCommand("info", "--json=v2", "--cask", name)
	} else {
		cmd = brewCommand("info", "--json=v1", name)
	}

	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	if isCask {
		var response struct {
			Casks []models.Cask `json:"casks"`
		}
		if err := json.Unmarshal(output, &response); err != nil || len(response.Casks) == 0 {
			return nil
		}
		pkg := models.NewPackageFromCask(&response.Casks[0])
		return &pkg
	}

	var formulae []models.Formula
	if err := json.Unmarshal(output, &formulae); err != nil || len(formulae) == 0 {
		return nil
	}
	pkg := models.NewPackageFromFormula(&formulae[0])
	return &pkg
}

// SetupData initializes the DataProvider by loading all package data concurrently.
// All 6 data sources are fetched in parallel to minimize startup time.
func (d *DataProvider) SetupData(forceRefresh bool) error {
	var (
		wg          sync.WaitGroup
		mu          sync.Mutex
		firstErr    error
		installed   []models.Formula
		remote      []models.Formula
		analytics   map[string]models.AnalyticsItem
		instCasks   []models.Cask
		remoteCasks []models.Cask
		caskAnalyt  map[string]models.AnalyticsItem
	)

	setErr := func(err error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = err
		}
		mu.Unlock()
	}

	// Try unified v2 fetch first (Homebrew 6+: one command for both formulae and casks).
	// Falls back to separate commands if v2 is unavailable.
	v2Formulae, v2Casks, v2Err := d.GetInstalledV2(forceRefresh)
	useV2 := v2Err == nil

	if useV2 {
		installed = v2Formulae
		instCasks = v2Casks
		wg.Add(4)
	} else {
		wg.Add(6)

		go func() {
			defer wg.Done()
			result, err := d.GetInstalledFormulae(forceRefresh)
			if err != nil {
				setErr(fmt.Errorf("failed to get installed formulae: %w", err))
				return
			}
			mu.Lock()
			installed = result
			mu.Unlock()
		}()

		go func() {
			defer wg.Done()
			result, err := d.GetInstalledCasks(forceRefresh)
			if err != nil {
				setErr(fmt.Errorf("failed to get installed casks: %w", err))
				return
			}
			mu.Lock()
			instCasks = result
			mu.Unlock()
		}()
	}

	go func() {
		defer wg.Done()
		result, err := d.GetRemoteFormulae(forceRefresh)
		if err != nil {
			setErr(fmt.Errorf("failed to get remote formulae: %w", err))
			return
		}
		mu.Lock()
		remote = result
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		result, err := d.GetFormulaeAnalytics(forceRefresh)
		if err != nil {
			setErr(fmt.Errorf("failed to get formulae analytics: %w", err))
			return
		}
		mu.Lock()
		analytics = result
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		result, err := d.GetRemoteCasks(forceRefresh)
		if err != nil {
			setErr(fmt.Errorf("failed to get remote casks: %w", err))
			return
		}
		mu.Lock()
		remoteCasks = result
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		result, err := d.GetCaskAnalytics(forceRefresh)
		if err != nil {
			setErr(fmt.Errorf("failed to get cask analytics: %w", err))
			return
		}
		mu.Lock()
		caskAnalyt = result
		mu.Unlock()
	}()

	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	*d.installedFormulae = installed
	*d.remoteFormulae = remote
	d.formulaeAnalytics = analytics
	*d.installedCasks = instCasks
	*d.remoteCasks = remoteCasks
	d.caskAnalytics = caskAnalyt

	return nil
}

// RefreshInstalled re-reads only the installed packages, for the refresh after an
// install, removal, update or pin. It keeps the remote catalog and analytics in
// memory: re-downloading ~50 MB of API data after every action was slow, and a
// failure there used to throw away the fresh installed data as well.
func (d *DataProvider) RefreshInstalled() error {
	if formulae, casks, err := d.GetInstalledV2(true); err == nil {
		*d.installedFormulae = formulae
		*d.installedCasks = casks
		return nil
	}
	formulae, err := d.GetInstalledFormulae(true)
	if err != nil {
		return fmt.Errorf("failed to get installed formulae: %w", err)
	}
	casks, err := d.GetInstalledCasks(true)
	if err != nil {
		return fmt.Errorf("failed to get installed casks: %w", err)
	}
	*d.installedFormulae = formulae
	*d.installedCasks = casks
	return nil
}

// enrichWithAnalytics applies analytics data (rank and download count) to a package.
func (d *DataProvider) enrichWithAnalytics(pkg *models.Package, analytics map[string]models.AnalyticsItem, name string) {
	if a, exists := analytics[name]; exists && a.Number > 0 {
		downloads, _ := strconv.Atoi(strings.ReplaceAll(a.Count, ",", ""))
		pkg.Analytics90dRank = a.Number
		pkg.Analytics90dDownloads = downloads
	}
}

// GetPackages retrieves all packages (formulae + casks), merging remote and installed.
func (d *DataProvider) GetPackages() *[]models.Package {
	packageMap := make(map[string]models.Package)

	for _, formula := range *d.remoteFormulae {
		if _, exists := packageMap[formula.Name]; !exists {
			f := formula
			pkg := models.NewPackageFromFormula(&f)
			d.enrichWithAnalytics(&pkg, d.formulaeAnalytics, formula.Name)
			packageMap[formula.Name] = pkg
		}
	}

	for _, formula := range *d.installedFormulae {
		f := formula
		pkg := models.NewPackageFromFormula(&f)
		d.enrichWithAnalytics(&pkg, d.formulaeAnalytics, formula.Name)
		packageMap[formula.Name] = pkg
	}

	for _, cask := range *d.remoteCasks {
		if _, exists := packageMap[cask.Token]; !exists {
			c := cask
			pkg := models.NewPackageFromCask(&c)
			d.enrichWithAnalytics(&pkg, d.caskAnalytics, cask.Token)
			packageMap[cask.Token] = pkg
		}
	}

	for _, cask := range *d.installedCasks {
		c := cask
		pkg := models.NewPackageFromCask(&c)
		d.enrichWithAnalytics(&pkg, d.caskAnalytics, cask.Token)
		packageMap[cask.Token] = pkg
	}

	// A new slice on every call: the app keeps the list it gets, and a later
	// refresh must not rewrite it while the UI reads it.
	all := make([]models.Package, 0, len(packageMap))
	for _, pkg := range packageMap {
		all = append(all, pkg)
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].Name < all[j].Name
	})

	return &all
}

// fetchInstalledNames returns a map of installed package names for the given type.
func (d *DataProvider) fetchInstalledNames(packageType string) map[string]bool {
	result := make(map[string]bool)
	// Full names, so a tap package is not mistaken for the core one with the same
	// short name: compare against Package.BrewName().
	cmd := brewCommand("list", packageType, "--full-name")
	output, err := cmd.Output()
	if err != nil {
		return result
	}
	for _, name := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if name != "" {
			result[name] = true
		}
	}
	return result
}

// FetchInstalledCaskNames returns installed cask names (tap-qualified for tap casks, like BrewName()).
// Note: This runs `brew list --cask` each time it's called.
func (d *DataProvider) FetchInstalledCaskNames() map[string]bool {
	return d.fetchInstalledNames("--cask")
}

// FetchInstalledFormulaNames returns installed formula names (tap-qualified for tap formulae, like BrewName()).
// Note: This runs `brew list --formula` each time it's called.
func (d *DataProvider) FetchInstalledFormulaNames() map[string]bool {
	return d.fetchInstalledNames("--formula")
}

// GetFlatpakPackages converts Brewfile entries into detailed Package objects for Flatpaks.
func (d *DataProvider) GetFlatpakPackages(entries []models.BrewfileEntry, installedIDs map[string]bool, metadata map[string]models.Package) ([]models.Package, error) {
	var result []models.Package
	for _, entry := range entries {
		if !entry.IsFlatpak {
			continue
		}

		isInstalled := installedIDs[entry.Name]

		// Default values
		displayName := entry.Name
		description := "Flatpak Application"
		version := ""

		// Use metadata if available
		if meta, ok := metadata[entry.Name]; ok {
			if meta.DisplayName != "" {
				displayName = meta.DisplayName
			}
			if meta.Description != "" {
				description = meta.Description
			}
			if meta.Version != "" {
				version = meta.Version
			}
		}

		// Create a basic package entry
		// Note: fetching details for all flatpaks would be slow, so we rely on the ID/Name
		pkg := models.Package{
			Name:               entry.Name,
			DisplayName:        displayName,
			Description:        description,
			Version:            version,
			Homepage:           fmt.Sprintf("https://flathub.org/apps/%s", entry.Name),
			Type:               models.PackageTypeFlatpak,
			LocallyInstalled:   isInstalled,
			InstalledOnRequest: true,
			Outdated:           false, // Expense to check, default false
		}
		result = append(result, pkg)
	}
	return result, nil
}
