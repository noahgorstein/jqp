package jqplayground

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/bubbles/state"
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
