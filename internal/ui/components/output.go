package components

import (
	"bbrew/internal/ui/theme"

	"github.com/rivo/tview"
)

type Output struct {
	view  *tview.TextView
	theme *theme.Theme
}

func NewOutput(theme *theme.Theme) *Output {
	output := &Output{
		view:  tview.NewTextView(),
		theme: theme,
	}

	// Plain text: brew/flatpak output and the [SKIP]/[ERROR]/[SUCCESS] labels
	// written here would otherwise be read as color tags and vanish.
	output.view.SetDynamicColors(false)
	output.view.SetScrollable(true)
	output.view.SetWrap(true)
	output.view.SetTextAlign(tview.AlignLeft)
	output.view.SetBorder(false)
	output.view.SetBorderPadding(0, 0, 1, 1)
	return output
}

func (o *Output) View() *tview.TextView {
	return o.view
}

func (o *Output) Clear() {
	o.view.Clear()
}

func (o *Output) Write(text string) {
	o.view.SetText(text)
}

func (o *Output) Append(text string) {
	currentText := o.view.GetText(true)
	o.view.SetText(currentText + text)
}

func (o *Output) ScrollToEnd() {
	o.view.ScrollToEnd()
}
