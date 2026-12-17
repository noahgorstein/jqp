package keys

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func TestDefaultsCheck(t *testing.T) {
	m := Default()
	if err := m.Set(nil); err != nil {
		t.Fatalf("default keys: %v", err)
	}
}

func TestSetReplacesDefaults(t *testing.T) {
	m := Default()
	// Viper gives the config's keys in lower case.
	if err := m.Set(map[string][]string{"togglewrap": {"ctrl+g"}}); err != nil {
		t.Fatal(err)
	}
	ctrlG, ctrlO := tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl}
	if !key.Matches(ctrlG, m.ToggleWrap) || key.Matches(ctrlO, m.ToggleWrap) {
		t.Error("want ctrl+g, in place of ctrl+o, to toggle wrapping")
	}
}

func TestSetUnbinds(t *testing.T) {
	m := Default()
	if err := m.Set(map[string][]string{"bottom": {}}); err != nil {
		t.Fatal(err)
	}
	if key.Matches(tea.KeyPressMsg{Code: 'G', Text: "G"}, m.Bottom) || m.Bottom.Enabled() {
		t.Error("want bottom, set to no keys, unbound")
	}
}

func TestSetErrors(t *testing.T) {
	for _, tc := range []struct {
		bindings map[string][]string
		want     string
	}{
		{map[string][]string{"wrap": {"ctrl+g"}}, `no action "wrap"`},
		{map[string][]string{"toggleWrap": {"w"}}, `toggleWrap: "w" would be typed`},
		{map[string][]string{"copyQuery": {"space"}}, `"space" would be typed`},
		{map[string][]string{"toggleWrap": {"ctrl+r"}}, `"ctrl+r" is bound to both toggleWrap and searchHistory`},
		{map[string][]string{"toggleWrap": {"ctrl+d"}}, `"ctrl+d" is bound to both toggleWrap and halfPageDown`},
		{map[string][]string{"top": {"j"}}, `"j" is bound to both scrollDown and top`},
		{map[string][]string{"nextCompletion": {"up"}}, `"up" is bound to both prevQuery and nextCompletion`},
		{map[string][]string{"copyQuery": {"ctrl+a"}}, `"ctrl+a" is bound to both copyQuery and editing the query`},
		{map[string][]string{"nextSection": {"ctrl+n"}}, `"ctrl+n" is bound to both nextSection and nextCompletion`},
		{map[string][]string{"nextCompletion": {"ctrl+j"}, "nextSection": {"ctrl+n"}}, `"ctrl+n" is bound to both nextSection and searching history`},
		{map[string][]string{"prevQuery": {"ctrl+a"}}, `"ctrl+a" is bound to both prevQuery and editing the query`},
		{map[string][]string{"toggleWrap": {"ctrl-o"}}, `no key "ctrl-o"`},
		{map[string][]string{"toggleWrap": {"Ctrl+O"}}, `no key "Ctrl+O"`},
		{map[string][]string{"toggleWrap": {"alt+ctrl+o"}}, `no key "alt+ctrl+o"`},
		{map[string][]string{"quit": {}}, `quit needs a key`},
	} {
		m := Default()
		if err := m.Set(tc.bindings); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Set(%v) = %v; want an error with %q", tc.bindings, err, tc.want)
		}
	}
}

func TestQueryBoxSharesKeysWithGlobal(t *testing.T) {
	m := Default()
	// The query box gets keys first, so tab can take a completion while one
	// shows, and move to the next section otherwise.
	if err := m.Set(map[string][]string{"acceptCompletion": {"tab", "right"}}); err != nil {
		t.Fatal(err)
	}
}

func TestLabel(t *testing.T) {
	m := Default()
	if got := Label(m.AcceptCompletion) + " " + Label(m.ScrollUp) + " " + Label(m.HalfPageUp); got != "→ ↑ ctrl+u" {
		t.Errorf("labels %q", got)
	}
	m.Top.SetEnabled(false)
	if got := Label(m.Top); got != "" {
		t.Errorf("unbound: label %q; want none", got)
	}
}
