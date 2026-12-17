package components

import (
	"bbrew/internal/ui/theme"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Table struct {
	view  *tview.Table
	theme *theme.Theme
}

func NewTable(theme *theme.Theme) *Table {
	table := &Table{
		view:  tview.NewTable(),
		theme: theme,
	}
	table.view.SetBorders(false)
	table.view.SetSelectable(true, false)
	table.view.SetFixed(1, 0)

	// Use reverse video for selection to ensure visibility on any terminal theme
	table.view.SetSelectedStyle(tcell.StyleDefault.Reverse(true))

	return table
}

func (t *Table) SetSelectionHandler(handler func(row, column int)) {
	t.view.SetSelectionChangedFunc(handler)
}

func (t *Table) View() *tview.Table {
	return t.view
}

func (t *Table) Clear() {
	t.view.Clear()
}

func (t *Table) SetTableHeaders(headers ...string) {
	for i, header := range headers {
		t.view.SetCell(0, i, &tview.TableCell{
			Text:            header,
			NotSelectable:   true,
			Align:           tview.AlignLeft,
			Color:           t.theme.TableHeaderColor,
			BackgroundColor: t.theme.DefaultBgColor,
		})
	}
}

// HighlightRow marks or unmarks a row as part of a multi-selection.
func (t *Table) HighlightRow(row int, highlighted bool) {
	// The cursor style replaces the cell background, so selected rows get their own
	// cursor style: reversed selection color, distinct from both states.
	cursorStyle := tcell.StyleDefault.Foreground(t.theme.SelectionBgColor).Reverse(true).Bold(true)

	for col := 0; col < t.view.GetColumnCount(); col++ {
		cell := t.view.GetCell(row, col)
		if highlighted {
			cell.SetBackgroundColor(t.theme.SelectionBgColor).SetSelectedStyle(cursorStyle)
		} else {
			cell.SetBackgroundColor(t.theme.DefaultBgColor).SetTransparency(true).SetSelectedStyle(tcell.StyleDefault)
		}
	}
}
