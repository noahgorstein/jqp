package queryinput

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/noahgorstein/jqp/tui/theme"
)

func withHistory(t *testing.T, content string) (Bubble, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".jqp_history")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b := New(theme.Theme{})
	b.LoadHistory(path)
	return b, path
}

func press(b Bubble, code rune) Bubble {
	b, _ = b.Update(tea.KeyPressMsg{Code: code})
	return b
}

func run(b Bubble, query string) Bubble {
	b.SetQuery(query)
	b.RotateHistory()
	return b
}

func TestHistoryLoadsAndBrowses(t *testing.T) {
	b, _ := withHistory(t, ".a\n.c\n\n.b\r\n.c\n")
	var seen []string
	for _, key := range []rune{tea.KeyUp, tea.KeyUp, tea.KeyUp, tea.KeyUp, tea.KeyDown} {
		b = press(b, key)
		seen = append(seen, b.GetInputValue())
	}
	if got := strings.Join(seen, " "); got != ".c .b .a .a .b" {
		t.Fatalf("4 ups then a down showed %q; want .c .b .a .a .b", got)
	}
}

func TestHistorySavesQueriesRun(t *testing.T) {
	b, path := withHistory(t, "")
	for _, query := range []string{".a", ".a", "", ".b"} {
		b = run(b, query)
	}
	checkHistoryFile(t, path, ".a\n.b\n")
	if b = press(b, tea.KeyUp); b.GetInputValue() != ".a" {
		t.Errorf("up after running .b showed %q; want .a, the query before it", b.GetInputValue())
	}
	b = run(b, ".a")
	if got := strings.Join(b.History(), " "); got != ".a .b" {
		t.Errorf("history %q after running .a again; want .a moved to the front, kept once", got)
	}
}

func TestHistoryFileIsTrimmed(t *testing.T) {
	var content strings.Builder
	for i := range 520 {
		fmt.Fprintf(&content, ".q%d\n.q0\n", i)
	}
	_, path := withHistory(t, content.String())
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != 512 || lines[0] != ".q9" || lines[511] != ".q0" {
		t.Fatalf("trimmed to %d queries, %q to %q; want the newest 512 different ones, .q9 to .q0", len(lines), lines[0], lines[len(lines)-1])
	}
}

func TestNoHistoryFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	b := New(theme.Theme{})
	b.LoadHistory("")
	run(b, ".a")
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("wrote %v with no history file set; want nothing written", entries)
	}
}

func checkHistoryFile(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("history file %q, err %v; want %q, without repeats or empty queries", data, err, want)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("history file mode %v; want 0600, as queries can hold secrets", info.Mode().Perm())
	}
}
