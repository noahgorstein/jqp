package output

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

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
	b.SetContent(more)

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
