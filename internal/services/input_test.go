package services

import (
	"testing"

	"github.com/gdamore/tcell/v2"

	"bbrew/internal/ui"
	"bbrew/internal/ui/theme"
)

func TestHandleKeyEventInput_Bindings(t *testing.T) {
	var triggered string
	action := func(name string) func() { return func() { triggered = name } }

	s := &InputService{
		layout: ui.NewLayout(theme.NewTheme()),
		keyActions: []*InputAction{
			{Key: tcell.KeyRune, Rune: '/', Action: action("search")},
			{Key: tcell.KeyRune, Rune: 'f', Action: action("installed")},
			{Key: tcell.KeyRune, Rune: 'F', Action: action("formulae")},
			{Key: tcell.KeyCtrlU, Action: action("update-all")},
			{Key: tcell.KeyEsc, Action: action("back")},
		},
	}

	tests := []struct {
		name  string
		event *tcell.EventKey
		want  string // empty: the event must be passed through untouched
	}{
		{"plain rune", tcell.NewEventKey(tcell.KeyRune, 'f', tcell.ModNone), "installed"},
		{"uppercase rune", tcell.NewEventKey(tcell.KeyRune, 'F', tcell.ModNone), "formulae"},
		{"uppercase rune with shift", tcell.NewEventKey(tcell.KeyRune, 'F', tcell.ModShift), "formulae"},
		{"ctrl key", tcell.NewEventKey(tcell.KeyCtrlU, 0, tcell.ModCtrl), "update-all"},
		{"esc", tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone), "back"},
		{"alt+bound rune", tcell.NewEventKey(tcell.KeyRune, 'f', tcell.ModAlt), ""},
		{"alt+unbound rune", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModAlt), ""},
		{"unbound rune", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			triggered = ""
			result := s.HandleKeyEventInput(tt.event)

			if triggered != tt.want {
				t.Errorf("triggered %q, want %q", triggered, tt.want)
			}
			if passedThrough := result != nil; passedThrough != (tt.want == "") {
				t.Errorf("event passed through = %v, want %v", passedThrough, tt.want == "")
			}
		})
	}
}
