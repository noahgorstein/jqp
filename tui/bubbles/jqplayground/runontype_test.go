package jqplayground

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/theme"
)

func newRunOnType(t *testing.T, query string) Bubble {
	t.Helper()
	b := newReady(t, true)
	b.SetRunOnType(true)
	b.queryinput.SetQuery(query)
	return b
}

func TestRunOnTypeRunsQueryInBox(t *testing.T) {
	b := newRunOnType(t, ".a")
	gen := b.gen
	b = update(t, b, runOnTypeMsg{".a"})
	if b.gen != gen+1 || b.cancel == nil {
		t.Fatal("want the query in the box run")
	}
	if b.state != state.Query || len(b.queryinput.History()) != 0 {
		t.Errorf("state %v, history %q; want the query box focused and no history kept", b.state, b.queryinput.History())
	}
}

func TestRunOnTypeResultsLeaveFocus(t *testing.T) {
	b := update(t, newRunOnType(t, ".a"), runOnTypeMsg{".a"})
	b.state = state.Output
	b = update(t, b, withGen(withQuery(result("1", 0, 7), ".a"), b.gen))
	if b.state != state.Output || b.query != ".a" {
		t.Errorf("state %v, query %q; want .a shown and focus kept on the output", b.state, b.query)
	}
}

func TestRunOnTypeSkipsWhatItNeedNotRun(t *testing.T) {
	for _, tc := range []struct {
		name, box, msg string
		on, ranAlready bool
	}{
		{"query changed since", ".ab", ".a", true, false},
		{"empty query", "", "", true, false},
		{"same query again", ".a", ".a", true, true},
		{"run on type off", ".a", ".a", false, false},
	} {
		b := newRunOnType(t, tc.box)
		b.SetRunOnType(tc.on)
		if tc.ranAlready {
			b = update(t, b, runOnTypeMsg{tc.msg})
		}
		gen := b.gen
		if b = update(t, b, runOnTypeMsg{tc.msg}); b.gen != gen {
			t.Errorf("%s: want no run", tc.name)
		}
	}
}

func TestToggleRunOnType(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".a")
	b = update(t, b, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if !b.runOnType {
		t.Fatal("ctrl+l: want the query run as it is typed")
	}
	if help := ansi.Strip(b.help.View()); !strings.Contains(help, "ctrl+l run on enter") {
		t.Errorf("help %q; want ctrl+l to say it goes back to running on enter", help)
	}
	if b = update(t, b, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}); b.runOnType {
		t.Error("ctrl+l again: want queries run on enter")
	}
}

func TestEnterStillKeepsHistoryWhenRunOnType(t *testing.T) {
	b := newRunOnType(t, ".a")
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEnter})
	if b.state != state.Running || len(b.queryinput.History()) != 1 {
		t.Errorf("state %v, history %q; want enter to run .a and keep it", b.state, b.queryinput.History())
	}
}

func TestRunOnTypeRunClearsFailure(t *testing.T) {
	b := newRunOnType(t, ".a |")
	b = update(t, b, runOnTypeMsg{".a |"})
	b = update(t, b, queryResultMsg{gen: b.gen, err: errors.New("unexpected EOF")})
	if !strings.Contains(ansi.Strip(b.statusbar.View()), "unexpected EOF") {
		t.Fatal("want the failure shown")
	}
	b.queryinput.SetQuery(".a")
	b = update(t, b, runOnTypeMsg{".a"})
	b = update(t, b, withGen(withQuery(result("1", 0, 7), ".a"), b.gen))
	if status := ansi.Strip(b.statusbar.View()); strings.Contains(status, "unexpected EOF") {
		t.Errorf("status %q; want the failure gone once the query runs", status)
	}
}

func TestEnterRunIsNotRunAgainOnType(t *testing.T) {
	b := newRunOnType(t, ".a")
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEnter})
	gen := b.gen
	if b = update(t, b, runOnTypeMsg{".a"}); b.gen != gen {
		t.Error("want enter's query not run again on type")
	}
}

func TestTurningOnLeavesARunningQuery(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".a")
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEnter})
	b = update(t, b, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	gen := b.gen
	if b = update(t, b, runOnTypeMsg{".a"}); b.gen != gen {
		t.Error("ctrl+l while .a runs: want .a left running, not run again")
	}
}

func TestRunOnTypeLeavesOtherFailures(t *testing.T) {
	b := newRunOnType(t, ".a")
	b = update(t, b, runOnTypeMsg{".a"})
	gen := b.gen
	b = update(t, b, errorMsg{error: errors.New("open /nope/out.json: no such file or directory")})
	if !strings.Contains(ansi.Strip(b.statusbar.View()), "no such file") {
		t.Fatal("save error not shown")
	}
	b = update(t, b, withGen(withQuery(result("1", 0, 7), ".a"), gen))
	if !strings.Contains(ansi.Strip(b.statusbar.View()), "no such file") {
		t.Errorf("status %q; want the save error kept once the query runs", ansi.Strip(b.statusbar.View()))
	}
}

func TestRunOnTypeWaitsForInput(t *testing.T) {
	b, err := New(strings.NewReader(""), "STDIN", ".a", theme.Theme{}, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	b = update(t, b, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	gen := b.gen
	b = update(t, b, runOnTypeMsg{".a"})
	if b.gen != gen {
		t.Errorf("state %v; want .a not run before input arrives", b.state)
	}
}

func TestCanceledQueryRunsOnType(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".a")
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEnter})
	b = update(t, b, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	b = update(t, b, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	gen := b.gen
	b = update(t, b, runOnTypeMsg{".a"})
	if b.gen == gen {
		t.Errorf("results for %q; want .a, canceled, run once turned on", b.query)
	}
}
