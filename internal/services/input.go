package services

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"

	"bbrew/internal/models"
	"bbrew/internal/ui"
)

// FilterType represents the active package filter state.
type FilterType int

const (
	FilterNone FilterType = iota
	FilterInstalled
	FilterOutdated
	FilterLeaves
	FilterCasks
	FilterFormulae
	FilterFlatpaks
)

// InputAction represents a user action that can be triggered by a key event.
type InputAction struct {
	Key            tcell.Key
	Rune           rune
	Name           string
	KeySlug        string
	Action         func()
	HideFromLegend bool // If true, this action won't appear in the legend bar
}

// matches reports whether a key event triggers this action. Rune bindings ignore
// Alt/Ctrl/Meta combinations (Shift is allowed, e.g. "F"), so an unbound combo
// like Alt+x does not fall through to some other action.
func (a *InputAction) matches(event *tcell.EventKey) bool {
	if a.Key != event.Key() {
		return false
	}
	if a.Key != tcell.KeyRune {
		return true
	}
	return a.Rune == event.Rune() && event.Modifiers()&(tcell.ModAlt|tcell.ModCtrl|tcell.ModMeta) == 0
}

// InputServiceInterface defines the interface for handling user input actions.
type InputServiceInterface interface {
	HandleKeyEventInput(event *tcell.EventKey) *tcell.EventKey
	EnableBrewfileMode()
	Confirm(text string) bool
}

// InputService implements the InputServiceInterface and handles key events for the application.
type InputService struct {
	appService     *AppService
	layout         ui.LayoutInterface
	brewService    BrewServiceInterface
	flatpakService FlatpakServiceInterface
	keyActions     []*InputAction
	legendEntries  []struct{ KeySlug, Name string }
	helpOpen       bool   // The help screen handles its own keys while open
	modalOpen      bool   // A confirmation dialog is open: only Esc and the dialog's keys apply
	modalCancel    func() // The open dialog's cancel action, run by Esc

	// Actions for each key input
	ActionSearch          *InputAction
	ActionFilterInstalled *InputAction
	ActionFilterOutdated  *InputAction
	ActionFilterLeaves    *InputAction
	ActionFilterCasks     *InputAction
	ActionFilterFormulae  *InputAction
	ActionFilterFlatpaks  *InputAction
	ActionHideOtherOS     *InputAction
	ActionSort            *InputAction
	ActionOpenHomepage    *InputAction
	ActionExport          *InputAction
	ActionVulnScan        *InputAction
	ActionInstall         *InputAction
	ActionUpdate          *InputAction
	ActionRemove          *InputAction
	ActionPin             *InputAction
	ActionUpdateAll       *InputAction
	ActionInstallAll      *InputAction
	ActionRemoveAll       *InputAction
	ActionHelp            *InputAction
	ActionBack            *InputAction
	ActionQuit            *InputAction
	ActionToggleSelection *InputAction
}

var NewInputService = func(appService *AppService, brewService BrewServiceInterface, flatpakService FlatpakServiceInterface) InputServiceInterface {
	s := &InputService{
		appService:     appService,
		layout:         appService.GetLayout(),
		brewService:    brewService,
		flatpakService: flatpakService,
	}

	s.ActionToggleSelection = &InputAction{
		Key: tcell.KeyRune, Rune: ' ', KeySlug: "space", Name: "Select",
		Action: s.handleToggleSelectionEvent, HideFromLegend: true,
	}

	// Initialize actions with key bindings and handlers
	s.ActionSearch = &InputAction{
		Key: tcell.KeyRune, Rune: '/', KeySlug: "/", Name: "Search",
		Action: s.handleSearchFieldEvent,
	}
	s.ActionFilterInstalled = &InputAction{
		Key: tcell.KeyRune, Rune: 'f', KeySlug: "f", Name: "Installed",
		Action: s.handleFilterPackagesEvent,
	}
	s.ActionFilterOutdated = &InputAction{
		Key: tcell.KeyRune, Rune: 'o', KeySlug: "o", Name: "Outdated",
		Action: s.handleFilterOutdatedPackagesEvent, HideFromLegend: true,
	}
	s.ActionFilterLeaves = &InputAction{
		Key: tcell.KeyRune, Rune: 'l', KeySlug: "l", Name: "Leaves",
		Action: s.handleFilterLeavesEvent, HideFromLegend: true,
	}
	s.ActionFilterCasks = &InputAction{
		Key: tcell.KeyRune, Rune: 'c', KeySlug: "c", Name: "Casks",
		Action: s.handleFilterCasksEvent, HideFromLegend: true,
	}
	s.ActionFilterFormulae = &InputAction{
		Key: tcell.KeyRune, Rune: 'F', KeySlug: "F", Name: "Formulae",
		Action: s.handleFilterFormulaeEvent, HideFromLegend: true,
	}
	s.ActionFilterFlatpaks = &InputAction{
		Key: tcell.KeyRune, Rune: 'P', KeySlug: "P", Name: "Flatpaks",
		Action: s.handleFilterFlatpaksEvent, HideFromLegend: true,
	}
	s.ActionHideOtherOS = &InputAction{
		Key: tcell.KeyRune, Rune: 'p', KeySlug: "p", Name: "This OS Only",
		Action: s.handleHideOtherOSEvent, HideFromLegend: true,
	}
	s.ActionSort = &InputAction{
		Key: tcell.KeyRune, Rune: 's', KeySlug: "s", Name: "Sort",
		Action: s.handleSortEvent,
	}
	s.ActionOpenHomepage = &InputAction{
		Key: tcell.KeyRune, Rune: 'h', KeySlug: "h", Name: "Homepage",
		Action: s.handleOpenHomepageEvent, HideFromLegend: true,
	}
	s.ActionExport = &InputAction{
		Key: tcell.KeyRune, Rune: 'e', KeySlug: "e", Name: "Export",
		Action: s.handleExportEvent,
	}
	s.ActionVulnScan = &InputAction{
		Key: tcell.KeyRune, Rune: 'v', KeySlug: "v", Name: "Vuln Scan",
		Action: s.handleVulnScanEvent,
	}
	s.ActionInstall = &InputAction{
		Key: tcell.KeyRune, Rune: 'i', KeySlug: "i", Name: "Install",
		Action: s.handleInstallPackageEvent,
	}
	s.ActionUpdate = &InputAction{
		Key: tcell.KeyRune, Rune: 'u', KeySlug: "u", Name: "Update",
		Action: s.handleUpdatePackageEvent,
	}
	s.ActionRemove = &InputAction{
		Key: tcell.KeyRune, Rune: 'r', KeySlug: "r", Name: "Remove",
		Action: s.handleRemovePackageEvent,
	}
	s.ActionPin = &InputAction{
		Key: tcell.KeyRune, Rune: 't', KeySlug: "t", Name: "Pin/Unpin",
		Action: s.handlePinEvent, HideFromLegend: true,
	}
	s.ActionUpdateAll = &InputAction{
		Key: tcell.KeyCtrlU, Rune: 0, KeySlug: "ctrl+u", Name: "Update All",
		Action: s.handleUpdateAllPackagesEvent, HideFromLegend: true,
	}
	s.ActionInstallAll = &InputAction{
		Key: tcell.KeyCtrlA, Rune: 0, KeySlug: "ctrl+a", Name: "Install All (Brewfile)",
		Action: s.handleInstallAllPackagesEvent,
	}
	s.ActionRemoveAll = &InputAction{
		Key: tcell.KeyCtrlR, Rune: 0, KeySlug: "ctrl+r", Name: "Remove All (Brewfile)",
		Action: s.handleRemoveAllPackagesEvent,
	}
	s.ActionHelp = &InputAction{
		Key: tcell.KeyRune, Rune: '?', KeySlug: "?", Name: "Help",
		Action: s.handleHelpEvent,
	}
	s.ActionBack = &InputAction{
		Key: tcell.KeyEsc, Rune: 0, KeySlug: "esc", Name: "Back to Table",
		Action: s.handleBack, HideFromLegend: true,
	}
	s.ActionQuit = &InputAction{
		Key: tcell.KeyRune, Rune: 'q', KeySlug: "q", Name: "Quit",
		Action: s.handleQuitEvent, HideFromLegend: true,
	}

	// Build keyActions slice (InstallAll/RemoveAll added dynamically in Brewfile mode)
	s.keyActions = []*InputAction{
		s.ActionSearch, s.ActionFilterInstalled, s.ActionFilterOutdated,
		s.ActionFilterLeaves, s.ActionFilterCasks, s.ActionFilterFormulae, s.ActionFilterFlatpaks,
		s.ActionSort, s.ActionOpenHomepage, s.ActionExport, s.ActionVulnScan, s.ActionInstall,
		s.ActionUpdate, s.ActionRemove, s.ActionPin, s.ActionUpdateAll, s.ActionHelp,
		s.ActionBack, s.ActionQuit, s.ActionToggleSelection,
	}
	// The platform toggle is a filter key without a legend entry.
	s.keyActions = append(s.keyActions, s.ActionHideOtherOS)

	// Convert keyActions to legend entries
	s.updateLegendEntries()
	return s
}

// outputWriter returns a thread-safe writer that streams to the output panel.
func (s *InputService) outputWriter() io.Writer {
	return ui.NewThreadSafeWriter(s.appService.app, s.layout.GetOutput().View())
}

// updateLegendEntries updates the legend entries based on current keyActions
func (s *InputService) updateLegendEntries() {
	s.legendEntries = make([]struct{ KeySlug, Name string }, 0, len(s.keyActions))
	for _, input := range s.keyActions {
		if !input.HideFromLegend {
			s.legendEntries = append(s.legendEntries, struct{ KeySlug, Name string }{KeySlug: input.KeySlug, Name: input.Name})
		}
	}
	s.layout.GetLegend().SetLegend(s.legendEntries, "")
}

// EnableBrewfileMode enables Brewfile mode, adding Install All and Remove All actions to the legend
func (s *InputService) EnableBrewfileMode() {
	// Add Install All and Remove All actions after Update All
	newActions := []*InputAction{}
	for _, action := range s.keyActions {
		newActions = append(newActions, action)
		if action == s.ActionUpdateAll {
			newActions = append(newActions, s.ActionInstallAll, s.ActionRemoveAll)
		}
	}
	s.keyActions = newActions
	s.updateLegendEntries()
}

// HandleKeyEventInput processes key events and triggers the corresponding actions.
func (s *InputService) HandleKeyEventInput(event *tcell.EventKey) *tcell.EventKey {
	// In a confirmation dialog, Esc cancels it and every other key belongs to the
	// dialog (Tab, arrows, Enter): q must not quit and i/r must not stack another one.
	// Checked first: a background dialog can open over the help screen.
	if s.modalOpen {
		if event.Key() == tcell.KeyEsc {
			// The dialog's own cancel action, so whoever waits for the answer gets one
			if s.modalCancel != nil {
				s.modalCancel()
			} else {
				s.closeModal()
			}
			return nil
		}
		return event
	}

	// The search field takes text, and the help screen scrolls or closes on any key:
	// neither may trigger the shortcuts below (q would quit, f would filter unseen).
	if s.helpOpen || s.layout.GetSearch().Field().HasFocus() {
		return event
	}

	// Space only toggles selection in the table; elsewhere (e.g. modals) it keeps its default behavior.
	if event.Key() == tcell.KeyRune && event.Rune() == ' ' && !s.layout.GetTable().View().HasFocus() {
		return event
	}

	for _, input := range s.keyActions {
		if input.Action != nil && input.matches(event) {
			input.Action()
			return nil
		}
	}

	return event
}

// handleBack is called when the user presses the back key (Esc).
func (s *InputService) handleBack() {
	s.modalOpen = false
	s.modalCancel = nil
	// Esc also closes modals, and cancelling one must keep the selection.
	if s.layout.GetTable().View().HasFocus() {
		s.appService.clearSelection()
	}
	s.appService.GetApp().SetRoot(s.layout.Root(), true)
	s.appService.GetApp().SetFocus(s.layout.GetTable().View())
}

// handleSearchFieldEvent is called when the user presses the search key (/).
func (s *InputService) handleSearchFieldEvent() {
	s.appService.GetApp().SetFocus(s.layout.GetSearch().Field())
}

// handleQuitEvent is called when the user presses the quit key (q).
func (s *InputService) handleQuitEvent() {
	s.appService.GetApp().Stop()
}

// handleHelpEvent shows the help screen with all keyboard shortcuts.
func (s *InputService) handleHelpEvent() {
	helpScreen := s.layout.GetHelpScreen()
	helpScreen.SetBrewfileMode(s.appService.IsBrewfileMode())
	helpPages := helpScreen.Build(s.layout.Root(), func() {
		s.helpOpen = false
		s.appService.GetApp().SetRoot(s.layout.Root(), true)
		s.appService.GetApp().SetFocus(s.layout.GetTable().View())
	})

	s.helpOpen = true
	s.appService.GetApp().SetRoot(helpPages, true)
}

// handleHideOtherOSEvent toggles hiding packages that Homebrew marks as
// unsupported on this OS (for example macOS-only casks on Linux).
func (s *InputService) handleHideOtherOSEvent() {
	s.appService.hideOtherOS = !s.appService.hideOtherOS
	osName := osDisplayName(s.appService.goos)
	if s.appService.hideOtherOS {
		s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Showing only packages for %s", osName))
	} else {
		s.layout.GetNotifier().ShowSuccess("Showing packages for all platforms")
	}
	s.updateFilterUI()
	s.appService.search(s.layout.GetSearch().Field().GetText(), true)
}

// handleFilterEvent toggles the filter for packages based on the provided filter type.
func (s *InputService) handleFilterEvent(filterType FilterType) {
	// Toggle: if same filter is active, turn it off; otherwise switch to new filter
	if s.appService.activeFilter == filterType {
		s.appService.activeFilter = FilterNone
	} else {
		s.appService.activeFilter = filterType
	}

	// Update UI based on active filter
	s.updateFilterUI()
	s.appService.search(s.layout.GetSearch().Field().GetText(), true)
}

// updateFilterUI updates the search label and legend based on the current filter state.
func (s *InputService) updateFilterUI() {
	s.layout.GetLegend().SetLegend(s.legendEntries, "")

	// Every label below ends in "): "; add the platform toggle to it when on.
	defer func() {
		if s.appService.hideOtherOS {
			field := s.layout.GetSearch().Field()
			osName := osDisplayName(s.appService.goos)
			field.SetLabel(strings.TrimSuffix(field.GetLabel(), "): ") + ", " + osName + " only): ")
		}
	}()

	// Map filter types to their display config
	filterConfig := map[FilterType]struct {
		suffix  string
		keySlug string
	}{
		FilterInstalled: {"Installed", s.ActionFilterInstalled.KeySlug},
		FilterOutdated:  {"Outdated", s.ActionFilterOutdated.KeySlug},
		FilterLeaves:    {"Leaves", s.ActionFilterLeaves.KeySlug},
		FilterCasks:     {"Casks", s.ActionFilterCasks.KeySlug},
		FilterFormulae:  {"Formulae", s.ActionFilterFormulae.KeySlug},
		FilterFlatpaks:  {"Flatpaks", s.ActionFilterFlatpaks.KeySlug},
	}

	baseLabel := "Search"
	if s.appService.IsBrewfileMode() {
		baseLabel = "Search (Brewfile"
	}

	if cfg, exists := filterConfig[s.appService.activeFilter]; exists {
		if s.appService.IsBrewfileMode() {
			s.layout.GetSearch().Field().SetLabel(baseLabel + " - " + cfg.suffix + "): ")
		} else {
			s.layout.GetSearch().Field().SetLabel("Search (" + cfg.suffix + "): ")
		}
		s.layout.GetLegend().SetLegend(s.legendEntries, cfg.keySlug)
		return
	}

	// No filter active (FilterNone)
	if s.appService.IsBrewfileMode() {
		s.layout.GetSearch().Field().SetLabel(baseLabel + "): ")
	} else {
		s.layout.GetSearch().Field().SetLabel("Search (All): ")
	}
}

// handleFilterPackagesEvent toggles the filter for installed packages
func (s *InputService) handleFilterPackagesEvent() {
	s.handleFilterEvent(FilterInstalled)
}

// handleFilterOutdatedPackagesEvent toggles the filter for outdated packages
func (s *InputService) handleFilterOutdatedPackagesEvent() {
	s.handleFilterEvent(FilterOutdated)
}

// handleFilterLeavesEvent toggles the filter for leaf packages (installed on request)
func (s *InputService) handleFilterLeavesEvent() {
	s.handleFilterEvent(FilterLeaves)
}

// handleFilterCasksEvent toggles the filter for cask packages only
func (s *InputService) handleFilterCasksEvent() {
	s.handleFilterEvent(FilterCasks)
}

// handleFilterFormulaeEvent toggles the filter for formulae packages only
func (s *InputService) handleFilterFormulaeEvent() {
	s.handleFilterEvent(FilterFormulae)
}

// handleFilterFlatpaksEvent toggles the filter for Flatpak apps only
func (s *InputService) handleFilterFlatpaksEvent() {
	s.handleFilterEvent(FilterFlatpaks)
}

// handleSortEvent cycles through sort modes (None → Downloads → Name → Type).
func (s *InputService) handleSortEvent() {
	newSort := s.appService.CycleSortMode()
	s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Sort: %s", newSort))
}

// handleOpenHomepageEvent opens the homepage of the selected package in the default browser.
func (s *InputService) handleOpenHomepageEvent() {
	row, _ := s.layout.GetTable().View().GetSelection()
	if row <= 0 || row-1 >= len(*s.appService.filteredPackages) {
		return
	}

	info := (*s.appService.filteredPackages)[row-1]
	if info.Homepage == "" {
		s.layout.GetNotifier().ShowWarning("No homepage available for this package")
		return
	}
	if err := openBrowser(info.Homepage); err != nil {
		s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to open browser: %v", err))
		return
	}
	s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Opening homepage for %s...", info.Label()))
}

// handleExportEvent exports installed packages to ~/Brewfile.
// It asks before overwriting an existing file: ~/Brewfile may be hand-written
// (comments, mas and flatpak entries, options) or the Brewfile loaded with -f.
func (s *InputService) handleExportEvent() {
	export := func() {
		path, err := s.appService.ExportBrewfile()
		if err != nil {
			s.layout.GetNotifier().ShowError(fmt.Sprintf("Export failed: %v", err))
			return
		}
		s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Exported to %s", path))
	}

	path := exportPath()
	if _, err := os.Stat(path); err != nil {
		export() // nothing to overwrite
		return
	}

	message := fmt.Sprintf("%s already exists.\n\nOverwrite it with the installed Homebrew packages?", path)
	if loaded, err := filepath.Abs(s.appService.brewfilePath); err == nil && s.appService.IsBrewfileMode() && loaded == path {
		message = fmt.Sprintf("%s is the Brewfile you are viewing.\n\nOverwrite it with the installed Homebrew packages? Its comments, options and mas/flatpak entries will be lost.", path)
	}
	s.showModal(message, func() {
		s.closeModal()
		export()
	}, s.closeModal)
}

// handleVulnScanEvent scans the selected package for known vulnerabilities using brew vulns.
func (s *InputService) handleVulnScanEvent() {
	if !s.appService.vulnsService.IsAvailable() {
		s.handleVulnInstallPrompt()
		return
	}

	row, _ := s.layout.GetTable().View().GetSelection()
	if row <= 0 || row-1 >= len(*s.appService.filteredPackages) {
		return
	}

	info := (*s.appService.filteredPackages)[row-1]
	if info.Type != models.PackageTypeFormula {
		// brew vulns scans formulae only: for a cask it prints no JSON at all
		s.layout.GetNotifier().ShowWarning("Vulnerability scan is only available for Homebrew formulae")
		return
	}

	s.layout.GetOutput().Clear()
	go func() {
		s.appService.app.QueueUpdateDraw(func() {
			s.layout.GetNotifier().ShowWarning(fmt.Sprintf("Scanning %s for vulnerabilities...", info.Name))
		})

		// The tap-qualified name, so a tap formula is not confused with a core one
		vulns, err := s.appService.vulnsService.ScanPackage(info.BrewName(), s.outputWriter())

		s.appService.app.QueueUpdateDraw(func() {
			// The scan takes a while: only refresh the details if the user is still on this package
			stillSelected := s.isCurrentRow(info)

			if err != nil {
				s.layout.GetNotifier().ShowError(fmt.Sprintf("Vuln scan failed: %v", err))
				if stillSelected {
					s.layout.GetDetails().SetContent(&info, nil) // drop any earlier result
				}
				return
			}

			if len(vulns) == 0 {
				s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("%s: no vulnerabilities found", info.Name))
			} else {
				s.layout.GetNotifier().ShowError(fmt.Sprintf("%s: %d vulnerabilit%s found", info.Name, len(vulns), pluralY(len(vulns))))
			}

			// Refresh details panel with newly cached vulnerability data
			if stillSelected {
				s.appService.showDetails(&info)
			}
		})
	}()
}

// isCurrentRow reports whether pkg is the package under the table cursor.
func (s *InputService) isCurrentRow(pkg models.Package) bool {
	current, ok := s.appService.packageAtCursor()
	return ok && selectionKey(current) == selectionKey(pkg)
}

// handleVulnInstallPrompt asks the user to install brew vulns when it's not available.
func (s *InputService) handleVulnInstallPrompt() {
	s.showModal(
		"brew vulns is not installed.\n\nInstall it now to enable vulnerability scanning?",
		func() {
			s.closeModal()
			s.layout.GetOutput().Clear()
			go func() {
				s.appService.app.QueueUpdateDraw(func() {
					s.layout.GetNotifier().ShowWarning("Installing brew vulns...")
				})
				cmd := brewCommand("install", "homebrew/brew-vulns/brew-vulns") // #nosec G204
				if err := ExecuteCommand(cmd, s.outputWriter()); err != nil {
					s.appService.app.QueueUpdateDraw(func() {
						s.layout.GetNotifier().ShowError("Failed to install brew vulns")
					})
					return
				}
				s.appService.vulnsService.(*VulnsService).resetAvailability()
				s.appService.app.QueueUpdateDraw(func() {
					s.layout.GetNotifier().ShowSuccess("brew vulns installed! Press v again to scan.")
				})
			}()
		},
		s.closeModal,
	)
}

// showModal displays a modal dialog with the specified text and confirmation/cancellation actions.
// This is used for actions like installing, removing, or updating packages, invoking user confirmation.
func (s *InputService) showModal(text string, confirmFunc func(), cancelFunc func()) {
	modal := s.layout.GetModal().Build(text, confirmFunc, cancelFunc)
	s.helpOpen = false // the dialog replaces the help screen, if it was open
	s.modalOpen = true
	s.modalCancel = cancelFunc
	s.appService.app.SetRoot(modal, true)
}

// Confirm asks text with a confirmation dialog from a background goroutine and
// waits for the answer: Confirm, or Cancel/Esc. The dialog opens on its own, so it
// starts on Cancel: a key press meant for something else must not accept it.
func (s *InputService) Confirm(text string) bool {
	answer := make(chan bool, 1)
	s.appService.app.QueueUpdateDraw(func() {
		s.showModal(text, func() {
			s.closeModal()
			answer <- true
		}, func() {
			s.closeModal()
			answer <- false
		})
		s.layout.GetModal().View().SetFocus(1)
	})
	return <-answer
}

// closeModal closes the currently displayed modal dialog and returns focus to the main table view.
func (s *InputService) closeModal() {
	s.modalOpen = false
	s.modalCancel = nil
	s.appService.app.SetRoot(s.layout.Root(), true)
	s.appService.app.SetFocus(s.layout.GetTable().View())
}

// handleInstallPackageEvent is called when the user presses the installation key (i).
func (s *InputService) handleInstallPackageEvent() {
	if s.appService.hasSelection() {
		s.handleSelectedInstall()
		return
	}

	row, _ := s.layout.GetTable().View().GetSelection()
	if row > 0 && row-1 < len(*s.appService.filteredPackages) {
		info := (*s.appService.filteredPackages)[row-1]
		s.showModal(
			fmt.Sprintf("Are you sure you want to install the package: %s?", info.Label()),
			func() {
				s.closeModal()
				s.layout.GetOutput().Clear()
				go func() {
					s.appService.app.QueueUpdateDraw(func() {
						s.layout.GetNotifier().ShowWarning(fmt.Sprintf("Installing %s...", info.Label()))
					})
					err := s.installPackage(info)

					s.appService.app.QueueUpdateDraw(func() {
						if err != nil {
							s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to install %s", info.Label()))
							return
						}
						s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Installed %s", info.Label()))
					})
					if err == nil {
						s.appService.forceRefreshResults()
					}
				}()
			}, s.closeModal)
	}
}

// handleRemovePackageEvent is called when the user presses the removal key (r).
func (s *InputService) handleRemovePackageEvent() {
	if s.appService.hasSelection() {
		s.handleSelectedRemove()
		return
	}

	row, _ := s.layout.GetTable().View().GetSelection()
	if row > 0 && row-1 < len(*s.appService.filteredPackages) {
		info := (*s.appService.filteredPackages)[row-1]
		if info.Pinned {
			s.layout.GetNotifier().ShowWarning(fmt.Sprintf("%s is pinned: press t to unpin it before removing", info.Label()))
			return
		}
		s.showModal(
			fmt.Sprintf("Are you sure you want to remove the package: %s?", info.Label()),
			func() {
				s.closeModal()
				s.layout.GetOutput().Clear()
				go func() {
					s.appService.app.QueueUpdateDraw(func() {
						s.layout.GetNotifier().ShowWarning(fmt.Sprintf("Removing %s...", info.Label()))
					})
					err := s.removePackage(info)

					s.appService.app.QueueUpdateDraw(func() {
						if err != nil {
							s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to remove %s: may need sudo in terminal", info.Label()))
							return
						}
						s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Removed %s", info.Label()))
					})
					if err == nil {
						s.appService.forceRefreshResults()
					}
				}()
			}, s.closeModal)
	}
}

// handleUpdatePackageEvent is called when the user presses the update key (u).
func (s *InputService) handleUpdatePackageEvent() {
	if s.appService.hasSelection() {
		s.handleSelectedUpdate()
		return
	}

	row, _ := s.layout.GetTable().View().GetSelection()
	if row > 0 && row-1 < len(*s.appService.filteredPackages) {
		info := (*s.appService.filteredPackages)[row-1]
		if info.Pinned {
			s.layout.GetNotifier().ShowWarning(fmt.Sprintf("%s is pinned: press t to unpin it before updating", info.Label()))
			return
		}
		if info.Type == models.PackageTypeMas {
			// Updating used to report "Updated" without running anything
			s.layout.GetNotifier().ShowWarning("Mac App Store apps are updated through the App Store")
			return
		}
		s.showModal(
			fmt.Sprintf("Are you sure you want to update the package: %s?", info.Label()),
			func() {
				s.closeModal()
				s.layout.GetOutput().Clear()
				go func() {
					s.appService.app.QueueUpdateDraw(func() {
						s.layout.GetNotifier().ShowWarning(fmt.Sprintf("Updating %s...", info.Label()))
					})
					err := s.updatePackage(info)

					s.appService.app.QueueUpdateDraw(func() {
						if err != nil {
							s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to update %s", info.Label()))
							return
						}
						s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Updated %s", info.Label()))
					})
					if err == nil {
						s.appService.forceRefreshResults()
					}
				}()
			}, s.closeModal)
	}
}

// handleUpdateAllPackagesEvent is called when the user presses the update all key (Ctrl+U).
func (s *InputService) handleUpdateAllPackagesEvent() {
	s.showModal("Are you sure you want to update all Packages?", func() {
		s.closeModal()
		s.layout.GetOutput().Clear()
		go func() {
			s.appService.app.QueueUpdateDraw(func() {
				s.layout.GetNotifier().ShowWarning("Updating all Homebrew packages...")
			})
			// A failure in one step doesn't skip the next: brew may have upgraded
			// some packages before failing, and Flatpaks are independent.
			var failed []string
			if err := s.brewService.UpdateAllPackages(s.outputWriter()); err != nil {
				failed = append(failed, "Homebrew")
			}

			if s.flatpakService.IsFlatpakInstalled() {
				s.appService.app.QueueUpdateDraw(func() {
					s.layout.GetNotifier().ShowWarning("Updating all Flatpak packages...")
				})
				if err := s.flatpakService.UpdateAllPackages(s.outputWriter()); err != nil {
					failed = append(failed, "Flatpak")
				}
			}

			s.appService.forceRefreshResults()
			s.appService.app.QueueUpdateDraw(func() {
				if len(failed) > 0 {
					s.layout.GetNotifier().ShowError(fmt.Sprintf("Failed to update %s packages (see output)", strings.Join(failed, " and ")))
					return
				}
				s.layout.GetNotifier().ShowSuccess("Updated all Packages")
			})
		}()
	}, s.closeModal)
}

// batchOperation defines the configuration for a batch package operation.
type batchOperation struct {
	actionVerb    string // "Installing" or "Removing"
	actionTag     string // "INSTALL" or "REMOVE"
	skipCondition func(pkg models.Package) bool
	skipReason    string
	execute       func(pkg models.Package) error
}

// handleBatchPackageOperation processes multiple packages with progress notifications.
func (s *InputService) handleBatchPackageOperation(op batchOperation) {
	if !s.appService.IsBrewfileMode() {
		return
	}

	packages := *s.appService.GetBrewfilePackages()
	if len(packages) == 0 {
		s.layout.GetNotifier().ShowError("No packages found in Brewfile")
		return
	}

	// Count relevant packages
	actionable := 0
	for _, pkg := range packages {
		if !op.skipCondition(pkg) {
			actionable++
		}
	}

	if actionable == 0 {
		s.layout.GetNotifier().ShowWarning(fmt.Sprintf("No packages to process (%s)", op.skipReason))
		return
	}

	message := fmt.Sprintf("%s all packages from Brewfile?\n\nTotal: %d packages\nTo process: %d",
		op.actionVerb, len(packages), actionable)

	s.runBatch(packages, op, message)
}

// runBatch asks for confirmation and then applies op to each package in order.
func (s *InputService) runBatch(packages []models.Package, op batchOperation, message string) {
	s.showModal(message, func() {
		s.closeModal()
		s.layout.GetOutput().Clear()
		go func() {
			current := 0
			failed := 0
			total := len(packages)

			for _, pkg := range packages {
				current++
				pkgName := pkg.Label() // Capture for closures

				if op.skipCondition(pkg) {
					s.appService.app.QueueUpdateDraw(func() {
						s.layout.GetNotifier().ShowWarning(fmt.Sprintf("[%d/%d] Skipping %s (%s)", current, total, pkgName, op.skipReason))
						fmt.Fprintf(s.layout.GetOutput().View(), "[SKIP] %s (%s)\n", pkgName, op.skipReason)
					})
					continue
				}

				s.appService.app.QueueUpdateDraw(func() {
					s.layout.GetNotifier().ShowWarning(fmt.Sprintf("[%d/%d] %s %s...", current, total, op.actionVerb, pkgName))
					fmt.Fprintf(s.layout.GetOutput().View(), "\n[%s] %s %s...\n", op.actionTag, op.actionVerb, pkgName)
				})

				if err := op.execute(pkg); err != nil {
					failed++
					s.appService.app.QueueUpdateDraw(func() {
						s.layout.GetNotifier().ShowError(fmt.Sprintf("[%d/%d] Failed to process %s", current, total, pkgName))
						fmt.Fprintf(s.layout.GetOutput().View(), "[ERROR] Failed to process %s: %v\n", pkgName, err)
					})
					continue
				}

				s.appService.app.QueueUpdateDraw(func() {
					fmt.Fprintf(s.layout.GetOutput().View(), "[SUCCESS] %s processed successfully\n", pkgName)
				})
			}

			s.appService.app.QueueUpdateDraw(func() {
				if failed > 0 {
					s.layout.GetNotifier().ShowError(fmt.Sprintf("Completed with %d failure(s) out of %d packages", failed, total))
					return
				}
				s.layout.GetNotifier().ShowSuccess(fmt.Sprintf("Completed! Processed %d packages", total))
			})
			s.appService.forceRefreshResults()
		}()
	}, s.closeModal)
}

// handleInstallAllPackagesEvent is called when the user presses the install all key (Ctrl+A).
func (s *InputService) handleInstallAllPackagesEvent() {
	s.handleBatchPackageOperation(batchOperation{
		actionVerb:    "Installing",
		actionTag:     "INSTALL",
		skipCondition: func(pkg models.Package) bool { return pkg.LocallyInstalled },
		skipReason:    "already installed",
		execute:       s.installPackage,
	})
}

// handleRemoveAllPackagesEvent is called when the user presses the remove all key (Ctrl+R).
func (s *InputService) handleRemoveAllPackagesEvent() {
	s.handleBatchPackageOperation(batchOperation{
		actionVerb:    "Removing",
		actionTag:     "REMOVE",
		skipCondition: skipRemoveOrPinned,
		skipReason:    "not installed or " + pinnedSkipReason,
		execute:       s.removePackage,
	})
}
