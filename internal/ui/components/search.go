package components

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"bbrew/internal/ui/theme"
)

type Search struct {
	field   *tview.InputField
	counter *tview.TextView
	theme   *theme.Theme
}

func NewSearch(theme *theme.Theme) *Search {
	search := &Search{
		field:   tview.NewInputField(),
		counter: tview.NewTextView(),
		theme:   theme,
	}

	search.field.SetLabel(tview.Escape("Search (All): "))
	search.field.SetLabelColor(theme.SearchLabelColor)
	search.field.SetFieldStyle(tcell.StyleDefault.Italic(true).Underline(true))
	search.field.SetFieldBackgroundColor(theme.DefaultBgColor)
	search.field.SetFieldTextColor(theme.DefaultTextColor)
	search.counter.SetDynamicColors(true)
	search.counter.SetTextAlign(tview.AlignRight)
	return search
}

func (s *Search) SetHandlers(done func(key tcell.Key), changed func(text string)) {
	s.field.SetDoneFunc(done)
	s.field.SetChangedFunc(changed)
}

func (s *Search) UpdateCounter(total, filtered, selected int) {
	text := fmt.Sprintf("Total: %d | Filtered: %d", total, filtered)
	if selected > 0 {
		text += fmt.Sprintf(" | Selected: %d", selected)
	}
	s.counter.SetText(text)
}

func (s *Search) Field() *tview.InputField {
	return s.field
}

func (s *Search) Counter() *tview.TextView {
	return s.counter
}
