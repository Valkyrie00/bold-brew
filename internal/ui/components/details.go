package components

import (
	"bbrew/internal/models"
	"bbrew/internal/ui/theme"
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type Details struct {
	view  *tview.TextView
	theme *theme.Theme
}

func NewDetails(theme *theme.Theme) *Details {
	details := &Details{
		view:  tview.NewTextView(),
		theme: theme,
	}

	details.view.SetDynamicColors(true)
	details.view.SetTextAlign(tview.AlignLeft)
	details.view.SetBorder(false)
	details.view.SetBorderPadding(0, 0, 3, 1)
	details.view.SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		borderStyle := tcell.StyleDefault.Foreground(theme.BorderColor)
		titleStyle := tcell.StyleDefault.Foreground(theme.TitleColor)
		for row := y; row < y+height; row++ {
			screen.SetContent(x, row, tview.Borders.Vertical, nil, borderStyle)
		}
		title := "Details"
		for i, ch := range title {
			screen.SetContent(x+2+i, y, ch, nil, titleStyle)
		}
		return x + 3, y + 2, width - 3, height - 2
	})
	return details
}

func (d *Details) SetContent(pkg *models.Package, vulns []models.Vulnerability) {
	if pkg == nil {
		d.view.SetText("")
		return
	}

	// Installation status with colors
	installedStatus := "[red]Not installed[-::-]"
	if pkg.LocallyInstalled {
		installedStatus = "[green]Installed[-::-]"
		if pkg.Outdated {
			installedStatus = "[orange]Update available[-::-]"
		}
		if pkg.Pinned {
			installedStatus += " [blue](pinned: press t to unpin)[-::-]"
		}
	}

	// Health warning inline (shown next to status)
	healthInline := ""
	if pkg.Disabled {
		healthInline = " [red::b]⚠ DISABLED[-::-]"
	} else if pkg.Deprecated {
		healthInline = " [olive::b]⚠ DEPRECATED[-::-]"
	}

	// Type tag with escaped brackets
	var typeTag, typeLabel string
	switch pkg.Type {
	case models.PackageTypeCask:
		typeTag = tview.Escape("[C]")
		typeLabel = "Cask"
	case models.PackageTypeFlatpak:
		typeTag = tview.Escape("[P]")
		typeLabel = "Flatpak"
	case models.PackageTypeMas:
		typeTag = tview.Escape("[M]")
		typeLabel = "Mac App Store"
	default:
		typeTag = tview.Escape("[F]")
		typeLabel = "Formula"
	}

	// Section separator
	separator := "[::d]────────────────────────[-::-]"

	// Basic information with status
	nameLabel := "Name"
	if pkg.Type == models.PackageTypeMas || pkg.Type == models.PackageTypeFlatpak {
		nameLabel = "App ID"
	}
	basicInfo := fmt.Sprintf(
		"[olive::b]%s[-::-]\n%s\n"+
			"[blue]• Type:[-::-] %s %s\n"+
			"[blue]• %s:[-::-] %s\n"+
			"[blue]• Display Name:[-::-] %s\n"+
			"[blue]• Version:[-::-] %s\n"+
			"[blue]• Status:[-::-] %s%s\n"+
			"[blue]• Homepage:[-::-] %s\n\n"+
			"[olive::b]Description[-::-]\n%s\n%s",
		tview.Escape(pkg.Label()), separator,
		typeTag, typeLabel,
		nameLabel, tview.Escape(pkg.Name),
		tview.Escape(pkg.DisplayName),
		tview.Escape(pkg.Version),
		installedStatus, healthInline,
		tview.Escape(pkg.Homepage),
		separator,
		tview.Escape(pkg.Description),
	)

	// Health section (only for deprecated/disabled)
	healthSection := d.getHealthInfo(pkg)

	// Installation details
	installDetails := d.getPackageInstallationDetails(pkg)

	// Dependencies (only for formulae)
	dependenciesInfo := ""
	if pkg.Type == models.PackageTypeFormula && pkg.Formula != nil {
		dependenciesInfo = d.getDependenciesInfo(pkg.Formula)
	}

	vulnInfo := d.getVulnInfo(vulns)
	analyticsInfo := d.getAnalyticsInfo(pkg)

	parts := []string{basicInfo}
	if healthSection != "" {
		parts = append(parts, healthSection)
	}
	if vulnInfo != "" {
		parts = append(parts, vulnInfo)
	}
	parts = append(parts, installDetails)
	if dependenciesInfo != "" {
		parts = append(parts, dependenciesInfo)
	}
	parts = append(parts, analyticsInfo)

	d.view.SetText(strings.Join(parts, "\n\n"))
}

func (d *Details) getHealthInfo(pkg *models.Package) string {
	if !pkg.Deprecated && !pkg.Disabled {
		return ""
	}

	separator := "[::d]────────────────────────[-::-]"

	var title, reason, date, replacement string

	if pkg.Disabled {
		title = "[red::b]⚠ Package Disabled[-::-]"
		if pkg.Formula != nil {
			reason = interfaceToString(pkg.Formula.DisableReason)
			date = interfaceToString(pkg.Formula.DisableDate)
			replacement = replacementName(pkg.Formula.DisableReplacementFormula, pkg.Formula.DisableReplacementCask)
		} else if pkg.Cask != nil {
			reason = interfaceToString(pkg.Cask.DisableReason)
			date = interfaceToString(pkg.Cask.DisableDate)
			replacement = replacementName(pkg.Cask.DisableReplacementFormula, pkg.Cask.DisableReplacementCask)
		}
	} else {
		title = "[olive::b]⚠ Package Deprecated[-::-]"
		if pkg.Formula != nil {
			reason = interfaceToString(pkg.Formula.DeprecationReason)
			date = interfaceToString(pkg.Formula.DeprecationDate)
			replacement = replacementName(pkg.Formula.DeprecationReplacementFormula, pkg.Formula.DeprecationReplacementCask)
		} else if pkg.Cask != nil {
			reason = interfaceToString(pkg.Cask.DeprecationReason)
			date = interfaceToString(pkg.Cask.DeprecationDate)
			replacement = replacementName(pkg.Cask.DeprecationReplacementFormula, pkg.Cask.DeprecationReplacementCask)
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n%s\n", title, separator)

	if reason != "" {
		fmt.Fprintf(&sb, "[blue]• Reason:[-::-] %s\n", tview.Escape(reason))
	}
	if date != "" {
		fmt.Fprintf(&sb, "[blue]• Since:[-::-] %s\n", tview.Escape(date))
	}
	if replacement != "" {
		fmt.Fprintf(&sb, "[blue]• Replacement:[-::-] [green]%s[-::-]\n", tview.Escape(replacement))
	}

	switch {
	case pkg.Disabled:
		sb.WriteString("\n[::d]This package can no longer be installed.[-::-]")
	case replacement != "":
		sb.WriteString("\n[::d]Consider migrating to the replacement before this package is removed.[-::-]")
	default:
		sb.WriteString("\n[::d]It may be removed from Homebrew in the future.[-::-]")
	}

	return sb.String()
}

// replacementName returns the suggested replacement, marking casks so they are
// not mistaken for a formula with the same name.
func replacementName(formula, cask string) string {
	switch {
	case formula != "":
		return formula
	case cask != "":
		return cask + " (cask)"
	}
	return ""
}

func interfaceToString(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func (d *Details) getPackageInstallationDetails(pkg *models.Package) string {
	separator := "[::d]────────────────────────[-::-]"

	if !pkg.LocallyInstalled {
		return fmt.Sprintf("[olive::b]Installation[-::-]\n%s\nNot installed", separator)
	}

	// For formulae, show detailed installation info
	if pkg.Type == models.PackageTypeFormula && pkg.Formula != nil && pkg.Formula.CurrentInstall() != nil {
		packagePrefix := pkg.Formula.LocalPath
		current := pkg.Formula.CurrentInstall()

		// Current Homebrew no longer reports installed_as_dependency (null), so
		// derive it: a keg not installed on request was pulled in as a dependency.
		installedOnRequest, installedAsDependency := "No", "Yes"
		if current.InstalledOnRequest {
			installedOnRequest, installedAsDependency = "Yes", "No"
		}

		return fmt.Sprintf(
			"[olive::b]Installation Details[-::-]\n%s\n"+
				"[blue]• Path:[-::-] %s\n"+
				"[blue]• Installed on request:[-::-] %s\n"+
				"[blue]• Installed as dependency:[-::-] %s\n"+
				"[blue]• Installed version:[-::-] %s",
			separator,
			tview.Escape(packagePrefix),
			installedOnRequest,
			installedAsDependency,
			tview.Escape(current.Version),
		)
	}

	// For casks, show simpler installation info
	if pkg.Type == models.PackageTypeCask && pkg.Cask != nil {
		installedVersion := "Unknown"
		if pkg.Cask.Installed != nil {
			installedVersion = *pkg.Cask.Installed
		}

		return fmt.Sprintf(
			"[olive::b]Installation Details[-::-]\n%s\n"+
				"[blue]• Type:[-::-] Desktop Application\n"+
				"[blue]• Installed version:[-::-] %s",
			separator,
			tview.Escape(installedVersion),
		)
	}

	return fmt.Sprintf("[olive::b]Installation[-::-]\n%s\nInstalled", separator)
}

func (d *Details) getDependenciesInfo(info *models.Formula) string {
	separator := "[::d]────────────────────────[-::-]"
	title := fmt.Sprintf("[olive::b]Dependencies[-::-]\n%s\n", separator)

	if len(info.Dependencies) == 0 {
		return title + "No dependencies"
	}

	// Format dependencies in multiple columns or with separators
	deps := ""
	for i, dep := range info.Dependencies {
		deps += dep
		if i < len(info.Dependencies)-1 {
			if (i+1)%3 == 0 {
				deps += "\n"
			} else {
				deps += ", "
			}
		}
	}

	return title + tview.Escape(deps)
}

func (d *Details) getAnalyticsInfo(pkg *models.Package) string {
	separator := "[::d]────────────────────────[-::-]"
	p := message.NewPrinter(language.English)

	return fmt.Sprintf(
		"[olive::b]Analytics[-::-]\n%s\n"+
			"[blue]• 90d Global Rank:[-::-] %s\n"+
			"[blue]• 90d Downloads:[-::-] %s",
		separator,
		p.Sprintf("%d", pkg.Analytics90dRank),
		p.Sprintf("%d", pkg.Analytics90dDownloads),
	)
}

func (d *Details) getVulnInfo(vulns []models.Vulnerability) string {
	if vulns == nil {
		return ""
	}

	separator := "[::d]────────────────────────[-::-]"

	if len(vulns) == 0 {
		return fmt.Sprintf("[olive::b]Security[-::-]\n%s\n[green]✓ No known vulnerabilities[-::-]", separator)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "[red::b]⚠ Security (%d vulnerabilit", len(vulns))
	if len(vulns) == 1 {
		sb.WriteString("y")
	} else {
		sb.WriteString("ies")
	}
	fmt.Fprintf(&sb, ")[-::-]\n%s\n", separator)

	// Most severe first; the slice is cached by the vulns service, so sort a copy
	sorted := slices.Clone(vulns)
	slices.SortStableFunc(sorted, func(a, b models.Vulnerability) int {
		return cmp.Compare(vulnSeverityRank(a.Severity), vulnSeverityRank(b.Severity))
	})

	for _, v := range sorted {
		sevColor := vulnSeverityColor(v.Severity)
		// Escape everything coming from brew vulns, or tview reads "[...]" as a tag and drops it.
		fmt.Fprintf(&sb, "  [%s]%s[-::-] %s\n", sevColor, tview.Escape("["+v.Severity+"]"), tview.Escape(v.ID))
		if v.Summary != "" {
			fmt.Fprintf(&sb, "    [::d]%s[-::-]\n", tview.Escape(v.Summary))
		}
	}

	return sb.String()
}

func vulnSeverityColor(severity string) string {
	switch strings.ToUpper(severity) {
	case "CRITICAL":
		return "red::b"
	case "HIGH":
		return "red"
	case "MEDIUM", "MODERATE":
		return "orange"
	case "LOW":
		return "olive"
	default:
		return "-"
	}
}

// vulnSeverityRank orders findings from most to least severe; unknown severities go last.
func vulnSeverityRank(severity string) int {
	switch strings.ToUpper(severity) {
	case "CRITICAL":
		return 0
	case "HIGH":
		return 1
	case "MEDIUM", "MODERATE":
		return 2
	case "LOW":
		return 3
	default:
		return 4
	}
}

func (d *Details) View() *tview.TextView {
	return d.view
}

func (d *Details) Clear() {
	d.view.Clear()
}
