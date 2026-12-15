package output

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/theme"
)

func press(b Bubble, k tea.KeyPressMsg) Bubble {
	b, _ = b.Update(k)
	return b
}

func TestFollowOnlyAfterGoToBottom(t *testing.T) {
	more := strings.Repeat("line\n", 50)
	b := New(theme.Theme{})
	b.SetSize(40, 20)
	b.AppendContent(more)

	b.AppendContent(more)
	if b.pager.AtBottom() {
		t.Fatal("new content moved the view before G was pressed")
	}

	b = press(b, tea.KeyPressMsg{Code: 'g', Text: "G", Mod: tea.ModShift})
	b.AppendContent(more)
	if !b.pager.AtBottom() {
		t.Fatal("after G, new content should keep the view at the bottom")
	}

	b = press(b, tea.KeyPressMsg{Code: tea.KeyUp})
	b.AppendContent(more)
	if b.pager.AtBottom() {
		t.Fatal("after scrolling up, new content should leave the view alone")
	}
}

func TestDropFirstThenReflow(t *testing.T) {
	b := New(theme.Theme{})
	b.SetSize(40, 10)
	b.AppendContent("first\n")
	b.AppendContent("second\n")
	b.DropFirst()
	b.SetSize(30, 10)
	b.Reflow()
	if v := ansi.Strip(b.View()); strings.Contains(v, "first") || !strings.Contains(v, "second") {
		t.Fatalf("after dropping the first content and reflowing, view:\n%s", v)
	}
}

func TestEmptyChunkAddsNoLine(t *testing.T) {
	b := New(theme.Theme{})
	b.SetSize(40, 10)
	b.AppendContent("", "a\n")
	if b.lines.Len() != 1 || b.lines.Text[0] != "a" || len(b.chunks) != 2 {
		t.Fatalf("lines %q, %d chunks; want just the line a, and both chunks", b.lines.Text, len(b.chunks))
	}
	b.SetSize(60, 10)
	b.Reflow()
	if b.lines.Len() != 1 {
		t.Fatalf("lines %q after reflow; want the empty chunk still to add no line", b.lines.Text)
	}
}

// unwrapped returns a 40-wide panel showing two lines too long for it,
// not wrapped, and how many rows one of them takes wrapped.
func unwrapped() (b Bubble, wrapped int) {
	long := "start" + strings.Repeat("x", 100) + "end\n"
	b = New(theme.Theme{})
	b.SetSize(40, 20)
	b.AppendContent(long)
	wrapped = b.lines.Len()
	b.SetWrap(false)
	b.AppendContent(long)
	return b, wrapped
}

func shows(b Bubble, s string) bool { return strings.Contains(ansi.Strip(b.View()), s) }

func TestUnwrappedLinesScrollSideways(t *testing.T) {
	b, _ := unwrapped()
	b.SetSize(60, 20)
	b.Reflow()
	if b.lines.Len() != 2 || shows(b, "end") {
		t.Fatalf("%d lines; want 2 lines cut at the panel's edge, even after a resize", b.lines.Len())
	}
	if b = press(b, tea.KeyPressMsg{Code: tea.KeyRight}); shows(b, "start") {
		t.Fatal("want → to scroll the lines sideways")
	}
}

func TestWrapAgainScrollsBack(t *testing.T) {
	b, wrapped := unwrapped()
	b = press(b, tea.KeyPressMsg{Code: tea.KeyRight})
	b.SetWrap(true)
	if b.lines.Len() != 2*wrapped || !shows(b, "start") {
		t.Fatalf("%d lines; want %d, wrapped again and scrolled back to the start", b.lines.Len(), 2*wrapped)
	}
}

// sideThumb returns where the sideways thumb is on the bottom border, or -1.
func sideThumb(b Bubble) int {
	rows := strings.Split(ansi.Strip(b.View()), "\n")
	return strings.Index(rows[len(rows)-1], "▄")
}

func TestSideThumbFollowsScroll(t *testing.T) {
	b, _ := unwrapped()
	if at := sideThumb(b); at != 3 {
		t.Fatalf("thumb at byte %d; want it at the bottom border's start", at)
	}
	start := sideThumb(b)
	for range 30 {
		b = press(b, tea.KeyPressMsg{Code: tea.KeyRight})
	}
	if sideThumb(b) <= start {
		t.Fatal("want the thumb to move right as the lines scroll right")
	}
	b.SetWrap(true)
	if sideThumb(b) != -1 {
		t.Fatal("want no sideways thumb when lines wrap")
	}
}
