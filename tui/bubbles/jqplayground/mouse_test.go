package jqplayground

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
)

func update(t *testing.T, b Bubble, msg tea.Msg) Bubble {
	t.Helper()
	m, _ := b.Update(msg)
	next, ok := m.(Bubble)
	if !ok {
		t.Fatalf("Update returned %T, want Bubble", m)
	}
	return next
}

// newReady returns an 80x24 playground whose input has finished loading.
func newReady(t *testing.T, mouse bool) Bubble {
	t.Helper()
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 0, mouse)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	b = update(t, b, inputMsg{data: []byte(`{"a":1}`), eof: true})
	return update(t, b, content(nil, 0))
}

func TestMouseSetting(t *testing.T) {
	if got := newReady(t, true).View().MouseMode; got != tea.MouseModeCellMotion {
		t.Errorf("mouse on: MouseMode = %v, want cell motion", got)
	}
	if got := newReady(t, false).View().MouseMode; got != tea.MouseModeNone {
		t.Errorf("mouse off: MouseMode = %v, want none", got)
	}
}

func TestClickFocusesPanel(t *testing.T) {
	b := newReady(t, true)
	click := func(x, y int) state.State {
		b = update(t, b, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		return b.state
	}

	// The query box is rows 0-2; the panels start below it and split at x=40.
	for _, tc := range []struct {
		name string
		x, y int
		want state.State
	}{
		{"input panel", 5, 8, state.Input},
		{"output panel", 60, 8, state.Output},
		{"query box", 5, 1, state.Query},
		{"below the panels does nothing", 5, 23, state.Query},
	} {
		if got := click(tc.x, tc.y); got != tc.want {
			t.Errorf("%s: state = %v, want %v", tc.name, got, tc.want)
		}
	}

	b.showInputPanel = false
	b.resizeBubbles()
	if got := click(5, 8); got != state.Output {
		t.Errorf("input hidden: left click state = %v, want output", got)
	}

	b.state = state.Save
	if got := click(60, 8); got != state.Save {
		t.Errorf("save prompt open: click changed state to %v", got)
	}
}

func onBorder(row []rune, x int) bool {
	return x < len(row) && strings.ContainsRune("│█", row[x])
}

func TestRightBorderX(t *testing.T) {
	for _, tt := range []struct {
		width  int
		hidden bool
		panel  state.State
	}{
		{80, false, state.Input}, {80, false, state.Output}, {81, false, state.Input},
		{81, false, state.Output}, {80, true, state.Output}, {81, true, state.Output},
	} {
		b := newReady(t, true)
		b.showInputPanel = !tt.hidden
		b = update(t, b, tea.WindowSizeMsg{Width: tt.width, Height: 30})
		row := []rune(ansi.Strip(strings.Split(b.render(), "\n")[5]))
		if x := b.rightBorderX(tt.panel); !onBorder(row, x) {
			t.Errorf("%+v: border at x=%d, but row is %q", tt, x, string(row))
		}
		if x := b.leftBorderX(tt.panel); !onBorder(row, x) {
			t.Errorf("%+v: left border at x=%d, but row is %q", tt, x, string(row))
		}
	}
}

func TestDragSidewaysThumb(t *testing.T) {
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	long := `{"k":"start` + strings.Repeat("x", 200) + `end"}`
	b = update(t, b, inputMsg{data: []byte(long), eof: true})
	b = update(t, b, content([]byte(long), 1))
	b = update(t, b, tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
	y := b.bottomBorderY()
	b = update(t, b, tea.MouseClickMsg{X: 1, Y: y, Button: tea.MouseLeft})
	b = update(t, b, tea.MouseMotionMsg{X: 38, Y: y, Button: tea.MouseLeft})
	if in := ansi.Strip(b.inputdata.View()); !strings.Contains(in, "end") || strings.Contains(in, "start") {
		t.Fatalf("dragged the bottom thumb to the right; want the end of the line in view, got\n%s", in)
	}
	b = update(t, b, tea.MouseMotionMsg{X: 1, Y: y, Button: tea.MouseLeft})
	if !strings.Contains(ansi.Strip(b.inputdata.View()), "start") {
		t.Fatal("dragged the bottom thumb back; want the start of the line in view")
	}
}

func TestWrapSetting(t *testing.T) {
	b := update(t, newReady(t, true), tea.KeyPressMsg{Code: tea.KeyTab})
	b.SetWrap(false)
	b.SetWrap(false)
	if help := ansi.Strip(b.help.View()); !b.noWrap || !strings.Contains(help, "wrap lines") || strings.Contains(help, "unwrap") {
		t.Fatal("SetWrap(false): want lines unwrapped and ctrl+o to offer wrapping them")
	}
	b.SetWrap(true)
	if b.noWrap {
		t.Fatal("SetWrap(true): want lines wrapped")
	}
}

// showsCursor reports whether s draws the cursor, a reverse-video cell.
func showsCursor(s string) bool {
	return regexp.MustCompile(`\x1b\[(0;)?7m`).MatchString(s)
}

func TestQueryCursorFollowsTerminalFocus(t *testing.T) {
	b := newReady(t, true)
	if !b.View().ReportFocus {
		t.Fatal("want focus reported, so the query cursor can hide while the terminal isn't focused")
	}
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyTab})
	b = update(t, b, tea.BlurMsg{})
	if showsCursor(b.queryinput.View()) {
		t.Fatal("terminal unfocused: want the query cursor hidden")
	}
	b = update(t, b, tea.FocusMsg{})
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if b.state != state.Query || !showsCursor(b.queryinput.View()) {
		t.Fatal("focused again in a panel, then back to the query: want the query cursor shown")
	}
}

func TestSaveCursorFollowsTerminalFocus(t *testing.T) {
	b := newReady(t, true)
	b = update(t, b, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	b = update(t, b, tea.BlurMsg{})
	if showsCursor(b.fileselector.View()) {
		t.Fatal("terminal unfocused: want the save prompt's cursor hidden")
	}
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEscape})
	b = update(t, b, tea.FocusMsg{})
	b = update(t, b, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if b.state != state.Save || !showsCursor(b.fileselector.View()) {
		t.Fatal("focused again after leaving the save prompt, then reopened: want its cursor shown")
	}
}

func TestCtrlRPicksQueryFromHistory(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.LoadHistory("")
	for _, query := range []string{".users[] | .name", "keys"} {
		b.queryinput.SetQuery(query)
		b.queryinput.RotateHistory()
	}
	b.queryinput.SetQuery(".draft")
	b = update(t, b, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	b = update(t, b, tea.PasteMsg{Content: "usnm"})
	checkHistorySearchShown(t, b)
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEnter})
	if b.state != state.Query || b.queryinput.GetInputValue() != ".users[] | .name" {
		t.Fatalf("state %v, query %q after enter; want .users[] | .name in the query box, not run", b.state, b.queryinput.GetInputValue())
	}
	if got := strings.Join(b.queryinput.History(), " "); got != "keys .users[] | .name" {
		t.Errorf("history %q; want it unchanged, as the query picked wasn't run", got)
	}
}

func TestHistorySearchLeavesPanelsShown(t *testing.T) {
	b := newReady(t, true)
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 50})
	b = update(t, b, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	view := b.View().Content
	if got, want := lipgloss.Height(b.historysearch.View()), historyHeight+lipgloss.Height(b.queryinput.View()); got != want {
		t.Errorf("history search %d rows high; want %d, the query box's and 10 queries", got, want)
	}
	if got := lipgloss.Height(view); got != 50 {
		t.Errorf("view %d rows high; want the 50 of the terminal", got)
	}
	if lipgloss.Height(b.output.View()) < 10 {
		t.Errorf("output panel %d rows high; want it still shown below the search", lipgloss.Height(b.output.View()))
	}
}

func TestEscFromHistorySearchKeepsQuery(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".draft")
	b = update(t, b, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	b = update(t, b, tea.PasteMsg{Content: "usnm"})
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEscape})
	if b.state != state.Query || b.queryinput.GetInputValue() != ".draft" {
		t.Fatalf("state %v, query %q after esc; want the query box back with .draft", b.state, b.queryinput.GetInputValue())
	}
}

func checkHistorySearchShown(t *testing.T, b Bubble) {
	t.Helper()
	if b.state != state.History {
		t.Fatalf("state %v after ctrl+r; want the history search", b.state)
	}
	if view := ansi.Strip(b.View().Content); strings.Contains(view, "jq >") || !strings.Contains(view, "back to query") {
		t.Fatalf("want the search in the query box's place, and esc in the help:\n%s", view)
	}
}

func TestSavedResultsLeaveHistorySearchOpen(t *testing.T) {
	b := newReady(t, true)
	b = update(t, b, tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyEscape})
	b = update(t, b, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	b = update(t, b, copyResultsToClipboardMsg{})
	if b.state != state.History {
		t.Fatalf("state %v after the copy finished; want the history search still open", b.state)
	}
}

func TestQueryCompletesKeys(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".")
	b = update(t, b, completeKeys(".", &inputValues{data: []byte(`{"a":1,"apple":2}`)})())
	if view := ansi.Strip(b.queryinput.View()); !strings.Contains(view, ".a") {
		t.Fatalf("want the first key shown after the query:\n%s", view)
	}
	if b = update(t, b, tea.KeyPressMsg{Code: tea.KeyRight}); b.queryinput.GetInputValue() != ".a" {
		t.Fatalf("query %q after →; want the completion .a taken", b.queryinput.GetInputValue())
	}
	b = update(t, b, completionMsg{query: ".stale", completions: []string{".stale_key"}})
	if b = update(t, b, tea.KeyPressMsg{Code: tea.KeyRight}); b.queryinput.GetInputValue() != ".a" {
		t.Errorf("query %q; want completions for an older query ignored", b.queryinput.GetInputValue())
	}
}

func TestHelpSaysHowToComplete(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".")
	b = update(t, b, completionMsg{query: ".", completions: []string{".apple"}})
	if !strings.Contains(ansi.Strip(b.help.View()), "→ complete") {
		t.Errorf("completion shown: want the help to say how to take it: %q", ansi.Strip(b.help.View()))
	}
	b = update(t, b, tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	if b.queryinput.GetInputValue() != ".apple" || strings.Contains(ansi.Strip(b.help.View()), "complete") {
		t.Errorf("query %q, help %q after ctrl+f; want .apple taken, and the hint gone", b.queryinput.GetInputValue(), ansi.Strip(b.help.View()))
	}
}

func TestPickingFromHistoryDropsCompletions(t *testing.T) {
	b := newReady(t, true)
	b.queryinput.SetQuery(".users[] | .n")
	b = update(t, b, completionMsg{query: ".users[] | .n", completions: []string{".users[] | .name"}})
	b.queryinput.SetQuery(".users")
	if b.queryinput.CompletionShown() {
		t.Errorf("want completions for the query before dropped: %q", ansi.Strip(b.queryinput.View()))
	}
}

func withKeys(t *testing.T, b Bubble, bindings map[string][]string) Bubble {
	t.Helper()
	m := keys.Default()
	if err := m.Set(bindings); err != nil {
		t.Fatal(err)
	}
	b.SetKeys(m)
	return b
}

func TestTabTakesCompletionWhenBound(t *testing.T) {
	b := withKeys(t, newReady(t, true), map[string][]string{"acceptCompletion": {"tab", "right"}})
	b.queryinput.SetQuery(".")
	b = update(t, b, completionMsg{query: ".", completions: []string{".apple"}})
	if !strings.Contains(ansi.Strip(b.help.View()), "tab complete") {
		t.Errorf("want the help to show tab: %q", ansi.Strip(b.help.View()))
	}
	b = update(t, b, tea.KeyPressMsg{Code: tea.KeyTab})
	if b.state != state.Query || b.queryinput.GetInputValue() != ".apple" {
		t.Fatalf("state %v, query %q after tab; want .apple taken, still in the query", b.state, b.queryinput.GetInputValue())
	}
	if b = update(t, b, tea.KeyPressMsg{Code: tea.KeyTab}); b.state == state.Query {
		t.Error("tab with no completion shown: want the next section")
	}
}

func TestRemappedKeysAct(t *testing.T) {
	b := withKeys(t, newReady(t, true), map[string][]string{"toggleWrap": {"ctrl+l"}, "searchHistory": {}})
	b = update(t, b, tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl})
	if b.noWrap {
		t.Error("ctrl+o, unbound: want wrapping left on")
	}
	if b = update(t, b, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}); !b.noWrap {
		t.Error("ctrl+l: want wrapping toggled off")
	}
	if b = update(t, b, tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}); b.state != state.Query {
		t.Errorf("ctrl+r with searchHistory unbound: state %v; want the query", b.state)
	}
}
