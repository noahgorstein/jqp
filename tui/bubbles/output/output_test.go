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
	if b.viewport.AtBottom() {
		t.Fatal("new content moved the view before G was pressed")
	}

	b = press(b, tea.KeyPressMsg{Code: 'g', Text: "G", Mod: tea.ModShift})
	b.AppendContent(more)
	if !b.viewport.AtBottom() {
		t.Fatal("after G, new content should keep the view at the bottom")
	}

	b = press(b, tea.KeyPressMsg{Code: tea.KeyUp})
	b.AppendContent(more)
	if b.viewport.AtBottom() {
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
