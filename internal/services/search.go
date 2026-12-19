package services

import (
	"bbrew/internal/models"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// search filters the packages based on the search text and the current filter state.
// When the list is rebuilt in place (new sort order, refresh after an action), the
// cursor stays on the same package if it is still listed.
func (s *AppService) search(searchText string, scrollToTop bool) {
	current, hasCurrent := s.packageAtCursor()
	*s.filteredPackages = s.filterPackages(searchText)

	if !scrollToTop && hasCurrent {
		if i := s.indexOfPackage(current); i >= 0 {
			s.layout.GetTable().View().Select(i+1, 0)
		}
	}
	s.setResults(s.filteredPackages, scrollToTop)
}

// packageAtCursor returns the package in the selected table row, if any.
func (s *AppService) packageAtCursor() (models.Package, bool) {
	row, _ := s.layout.GetTable().View().GetSelection()
	if row <= 0 || row-1 >= len(*s.filteredPackages) {
		return models.Package{}, false
	}
	return (*s.filteredPackages)[row-1], true
}

// indexOfPackage returns the position of pkg in the filtered list, or -1.
func (s *AppService) indexOfPackage(pkg models.Package) int {
	key := selectionKey(pkg)
	return slices.IndexFunc(*s.filteredPackages, func(p models.Package) bool {
		return selectionKey(p) == key
	})
}

// showDetails shows pkg in the details panel with its cached scan results, or
// clears the panel when pkg is nil.
func (s *AppService) showDetails(pkg *models.Package) {
	if pkg == nil {
		s.layout.GetDetails().SetContent(nil, nil)
		return
	}
	vulns, _ := s.vulnsService.GetCachedVulns(pkg.BrewName())
	s.layout.GetDetails().SetContent(pkg, vulns)
}

// filterPackages returns the packages matching the active filter and search text,
// ordered by the active sort mode. The source list is never modified.
func (s *AppService) filterPackages(searchText string) []models.Package {
	var filteredList []models.Package
	uniquePackages := make(map[string]bool)

	// Determine the source list based on the current filter state
	// If Brewfile mode is active, use brewfilePackages as the base source
	sourceList := s.packages
	if s.IsBrewfileMode() {
		sourceList = s.brewfilePackages
	}

	// Apply the platform toggle and the active filter on the source list
	sourceList = s.applyFilter(s.applyPlatformFilter(sourceList))

	if searchText == "" {
		// Copy so that sorting does not reorder the source list
		filteredList = slices.Clone(*sourceList)
	} else {
		searchTextLower := strings.ToLower(searchText)
		for _, info := range *sourceList {
			if strings.Contains(strings.ToLower(info.Name), searchTextLower) ||
				strings.Contains(strings.ToLower(info.DisplayName), searchTextLower) ||
				strings.Contains(strings.ToLower(info.Description), searchTextLower) {
				if !uniquePackages[info.Name] {
					filteredList = append(filteredList, info)
					uniquePackages[info.Name] = true
				}
			}
		}
	}

	s.applySortOrder(filteredList)
	return filteredList
}

// typeSortRank returns the group position of a package type for SortByType,
// matching the order users think of them: formulae, casks, then app stores.
func typeSortRank(t models.PackageType) int {
	switch t {
	case models.PackageTypeFormula:
		return 0
	case models.PackageTypeCask:
		return 1
	case models.PackageTypeMas:
		return 2
	case models.PackageTypeFlatpak:
		return 3
	default:
		return 4
	}
}

// applySortOrder sorts the list in place based on the active sort mode.
// When SortNone, the list preserves its natural order (API/cache order).
func (s *AppService) applySortOrder(list []models.Package) {
	switch s.activeSort {
	case models.SortByDownloads:
		// Ties (thousands of Flatpak and tap packages have no download count)
		// are broken by name, so they don't reshuffle on every refresh
		sort.Slice(list, func(i, j int) bool {
			if list[i].Analytics90dDownloads != list[j].Analytics90dDownloads {
				return list[i].Analytics90dDownloads > list[j].Analytics90dDownloads
			}
			return strings.ToLower(list[i].Label()) < strings.ToLower(list[j].Label())
		})
	case models.SortByName:
		// Sort by the name shown in the table, so MAS and Flatpak apps sort by
		// their app name rather than their ID
		sort.Slice(list, func(i, j int) bool {
			return strings.ToLower(list[i].Label()) < strings.ToLower(list[j].Label())
		})
	case models.SortByType:
		sort.Slice(list, func(i, j int) bool {
			if ri, rj := typeSortRank(list[i].Type), typeSortRank(list[j].Type); ri != rj {
				return ri < rj
			}
			return strings.ToLower(list[i].Label()) < strings.ToLower(list[j].Label())
		})
	default: // SortNone - no sorting
	}
}

// CycleSortMode advances to the next sort mode and re-applies the search.
func (s *AppService) CycleSortMode() models.SortMode {
	s.activeSort = s.activeSort.Next()
	s.search(s.layout.GetSearch().Field().GetText(), false)
	return s.activeSort
}

// applyPlatformFilter hides packages Homebrew marks as unsupported on this OS
// when the toggle is on. Installed packages always stay visible.
func (s *AppService) applyPlatformFilter(sourceList *[]models.Package) *[]models.Package {
	if !s.hideOtherOS {
		return sourceList
	}

	filteredSource := &[]models.Package{}
	for _, info := range *sourceList {
		if info.LocallyInstalled || info.SupportsPlatform(s.goos, s.goarch) {
			*filteredSource = append(*filteredSource, info)
		}
	}
	return filteredSource
}

// osDisplayName returns a short name for the OS bbrew runs on.
func osDisplayName(goos string) string {
	if goos == "darwin" {
		return "macOS"
	}
	if goos == "linux" {
		return "Linux"
	}
	return goos
}

// applyFilter filters packages based on the active filter type.
func (s *AppService) applyFilter(sourceList *[]models.Package) *[]models.Package {
	if s.activeFilter == FilterNone {
		return sourceList
	}

	filteredSource := &[]models.Package{}
	for _, info := range *sourceList {
		include := false
		switch s.activeFilter {
		case FilterInstalled:
			include = info.LocallyInstalled
		case FilterOutdated:
			include = info.LocallyInstalled && info.Outdated
		case FilterLeaves:
			include = info.LocallyInstalled && info.InstalledOnRequest
		case FilterCasks:
			include = info.Type == models.PackageTypeCask
		case FilterFormulae:
			include = info.Type == models.PackageTypeFormula
		case FilterFlatpaks:
			include = info.Type == models.PackageTypeFlatpak
		}
		if include {
			*filteredSource = append(*filteredSource, info)
		}
	}
	return filteredSource
}

// forceRefreshResults re-reads the installed packages after an action (or after
// brew update) and shows the result. All the slow work (brew, flatpak, mas)
// runs here in the background on local data; the new lists are applied on the
// UI goroutine, which owns the package lists, so the UI never waits on a lock
// and never reads a list while it is being rewritten. Refreshes run one at a
// time.
func (s *AppService) forceRefreshResults() {
	s.refresh(false)
}

// refreshAll also re-downloads the Homebrew catalog and analytics, for the
// refresh after `brew update` at startup: it picks up new versions and formulae,
// and retries a catalog that failed to load at boot (e.g. offline).
func (s *AppService) refreshAll() {
	s.refresh(true)
}

func (s *AppService) refresh(full bool) {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	var flatpaks []models.Package
	if s.browsesFlatpaks() {
		flatpaks = s.loadFlatpakPackages()
	}

	var refreshErr error
	if full {
		if err := s.dataProvider.SetupData(true); err != nil {
			// Keep what was loaded before, but still pick up what is installed
			refreshErr = fmt.Errorf("could not download the Homebrew catalog: %w", err)
			_ = s.dataProvider.RefreshInstalled()
		}
	} else {
		refreshErr = s.dataProvider.RefreshInstalled()
	}
	newPackages := s.dataProvider.GetPackages()

	var brewfilePackages []models.Package
	if s.IsBrewfileMode() {
		*newPackages = append(*newPackages, s.fetchTapPackages(*newPackages)...)
		brewfilePackages, _, _ = s.buildBrewfilePackages(*newPackages, true)
	} else {
		// brew info may lag behind brew list right after an action: trust brew list
		installedCasks := s.dataProvider.FetchInstalledCaskNames()
		installedFormulae := s.dataProvider.FetchInstalledFormulaNames()
		for i := range *newPackages {
			pkg := &(*newPackages)[i]
			if pkg.Type == models.PackageTypeCask {
				pkg.LocallyInstalled = installedCasks[pkg.BrewName()]
			} else {
				pkg.LocallyInstalled = installedFormulae[pkg.BrewName()]
			}
		}
		if flatpaks != nil {
			newPackages = withFlatpaks(*newPackages, flatpaks)
		}
	}

	s.app.QueueUpdateDraw(func() {
		if refreshErr != nil {
			s.layout.GetNotifier().ShowError("Could not refresh the package list: it may be incomplete or out of date")
			fmt.Fprintf(s.layout.GetOutput().View(), "[ERROR] %v\n", refreshErr)
		}
		s.packages = newPackages
		if brewfilePackages != nil {
			*s.brewfilePackages = brewfilePackages
		}
		// search() rebuilds filteredPackages and keeps the cursor on its package
		s.search(s.layout.GetSearch().Field().GetText(), false)
	})
}

// setResults updates the results table with the provided data and optionally scrolls to the top.
func (s *AppService) setResults(data *[]models.Package, scrollToTop bool) {
	s.layout.GetTable().Clear()

	headers := [5]string{"Type", "Name", "Version", "Description", "Downloads"}
	switch s.activeSort {
	case models.SortByType:
		headers[0] += " ▼"
	case models.SortByName:
		headers[1] += " ▼"
	case models.SortByDownloads:
		headers[4] += " ▼"
	}
	s.layout.GetTable().SetTableHeaders(headers[0], headers[1], headers[2], headers[3], headers[4])

	for i, info := range *data {
		// Type cell with escaped brackets
		var typeTag string
		switch info.Type {
		case models.PackageTypeCask:
			typeTag = tview.Escape("[C]")
		case models.PackageTypeFlatpak:
			typeTag = tview.Escape("[P]")
		case models.PackageTypeMas:
			typeTag = tview.Escape("[M]")
		default:
			typeTag = tview.Escape("[F]")
		}
		typeCell := tview.NewTableCell(typeTag).SetSelectable(true).SetAlign(tview.AlignLeft)

		// Version handling - truncate if too long. A pinned package is held at
		// its installed version, which is the one worth showing.
		version := info.Version
		if info.Pinned {
			version = installedVersion(info)
		}
		const maxVersionLen = 15
		if len(version) > maxVersionLen {
			version = version[:maxVersionLen-1] + "…"
		}

		// Name cell with color based on status
		// Table cells parse color tags: escape text that comes from Homebrew,
		// Flathub or taps, and the [DISABLED]/[DEPRECATED] prefixes
		nameCell := tview.NewTableCell(tview.Escape(info.Label())).SetSelectable(true)
		switch {
		case info.Disabled:
			nameCell.SetTextColor(tcell.ColorRed)
		case info.Deprecated:
			nameCell.SetTextColor(tcell.ColorOlive)
		case info.LocallyInstalled:
			nameCell.SetTextColor(tcell.ColorGreen)
		}

		// Version cell
		if info.Pinned {
			version += " (pinned)"
		}
		versionCell := tview.NewTableCell(tview.Escape(version)).SetSelectable(true)
		if info.LocallyInstalled && info.Outdated {
			versionCell.SetTextColor(tcell.ColorOrange)
		}

		// Description with deprecation/disabled warning prefix
		desc := tview.Escape(info.Description)
		if info.Disabled {
			desc = tview.Escape("[DISABLED] ") + desc
		} else if info.Deprecated {
			desc = tview.Escape("[DEPRECATED] ") + desc
		}

		// Downloads cell
		downloadsCell := tview.NewTableCell(fmt.Sprintf("%d", info.Analytics90dDownloads)).SetSelectable(true).SetAlign(tview.AlignRight)

		// Set cells with new column order: Type, Name, Version, Description, Downloads
		s.layout.GetTable().View().SetCell(i+1, 0, typeCell.SetExpansion(0))
		s.layout.GetTable().View().SetCell(i+1, 1, nameCell.SetExpansion(0))
		s.layout.GetTable().View().SetCell(i+1, 2, versionCell.SetExpansion(0))
		s.layout.GetTable().View().SetCell(i+1, 3, tview.NewTableCell(desc).SetSelectable(true).SetExpansion(1))
		s.layout.GetTable().View().SetCell(i+1, 4, downloadsCell.SetExpansion(0))
		if s.isSelected(info) {
			s.layout.GetTable().HighlightRow(i+1, true)
		}
	}

	// Update the details view with the first item in the list
	if len(*data) > 0 && scrollToTop {
		s.layout.GetTable().View().Select(1, 0)
		s.layout.GetTable().View().ScrollToBeginning()
		s.showDetails(&(*data)[0])
	} else if len(*data) > 0 {
		// The table was rebuilt in place (new sort order, refresh after an
		// install or removal). search() keeps the cursor on the same package when
		// it is still listed; otherwise the selected row may hold another package,
		// or be past the end of a shorter list. Keep the selection on a valid row
		// and show the package that i/r/u will act on.
		row, _ := s.layout.GetTable().View().GetSelection()
		if row < 1 || row > len(*data) {
			row = max(1, min(row, len(*data)))
			s.layout.GetTable().View().Select(row, 0)
		}
		s.showDetails(&(*data)[row-1])
	} else {
		s.showDetails(nil)
	}

	s.updateCounter()
}

// updateCounter refreshes the total, filtered and selected counters next to the search field.
func (s *AppService) updateCounter() {
	// In Brewfile mode, show total Brewfile packages instead of all packages
	totalCount := len(*s.packages)
	if s.IsBrewfileMode() {
		totalCount = len(*s.brewfilePackages)
	}
	s.layout.GetSearch().UpdateCounter(totalCount, len(*s.filteredPackages), len(s.selected))
}
