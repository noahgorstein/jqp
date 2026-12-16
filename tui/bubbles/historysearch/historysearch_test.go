package historysearch

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/theme"
)

func search(t *testing.T, typed string) Bubble {
	t.Helper()
	b := New(theme.Theme{})
	b.SetSize(60, 10)
	b.Open([]string{".users[0].name", "keys", ".users[] | .name", ".a"})
	b, _ = b.Update(tea.PasteMsg{Content: typed})
	return b
}

func TestEmptySearchListsNewestFirst(t *testing.T) {
	b := search(t, "")
	if got, _ := b.Selected(); got != ".users[0].name" {
		t.Fatalf("selected %q; want the newest query", got)
	}
	view := ansi.Strip(b.View())
	if strings.Index(view, "keys") > strings.Index(view, ".a") {
		t.Errorf("want newest first:\n%s", view)
	}
}

func TestFuzzySearchAndSelect(t *testing.T) {
	b := search(t, "usnm")
	for _, key := range []string{"down", "down", "up", "down"} {
		b, _ = b.Update(tea.KeyPressMsg{Code: map[string]rune{"up": tea.KeyUp, "down": tea.KeyDown}[key]})
	}
	if got, ok := b.Selected(); !ok || got != ".users[] | .name" {
		t.Fatalf("selected %q; want the second of the two matches, down stopping at the last", got)
	}
	if view := ansi.Strip(b.View()); strings.Contains(view, "keys") {
		t.Errorf("want queries that don't match hidden:\n%s", view)
	}
}

func TestNoMatch(t *testing.T) {
	b := search(t, "zzz")
	if _, ok := b.Selected(); ok {
		t.Fatal("want nothing selected when nothing matches")
	}
	if !strings.Contains(ansi.Strip(b.View()), "no matching queries") {
		t.Error("want a note that nothing matches")
	}
}

func TestRuneIndexes(t *testing.T) {
	// fuzzy reports byte offsets; é takes two bytes.
	got := runeIndexes(".café.x", []int{3, 7})
	if len(got) != 2 || got[0] != 3 || got[1] != 6 {
		t.Fatalf("runeIndexes = %v; want [3 6]", got)
	}
}
