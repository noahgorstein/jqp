package help

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
)

func shows(t *testing.T, b Bubble, want string) {
	t.Helper()
	b.SetWidth(400)
	if view := ansi.Strip(b.View()); !strings.Contains(view, want) {
		t.Errorf("help %q; want %q", view, want)
	}
}

func TestWrapLabelFollowsToggle(t *testing.T) {
	b := New(theme.Theme{})
	b.SetState(state.Output)
	shows(t, b, "ctrl+o unwrap lines")
	b.SetWrap(false)
	shows(t, b, "ctrl+o wrap lines")
}

func TestHelpShowsKeysSet(t *testing.T) {
	m := keys.Default()
	if err := m.Set(map[string][]string{"toggleWrap": {"ctrl+g"}, "scrollUp": {"k"}, "nextSection": {}}); err != nil {
		t.Fatal(err)
	}
	b := New(theme.Theme{})
	b.SetKeys(m)
	b.SetState(state.Output)
	shows(t, b, "ctrl+g unwrap lines")
	shows(t, b, "k/↓ scroll")
	if view := ansi.Strip(b.View()); strings.Contains(view, "section") {
		t.Errorf("help %q; want nextSection, unbound, left out", view)
	}
}
