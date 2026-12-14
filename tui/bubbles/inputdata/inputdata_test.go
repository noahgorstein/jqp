package inputdata

import (
	"fmt"
	"strings"
	"testing"

	"github.com/noahgorstein/jqp/tui/theme"
)

// ndjson returns NDJSON lines numbered from to to, inclusive.
func ndjson(from, to int) string {
	s := ""
	for i := from; i <= to; i++ {
		s += fmt.Sprintf("{\"i\":%d}\n", i)
	}
	return s
}

func add(t *testing.T, b *Bubble, data string) {
	t.Helper()
	msg, ok := b.Append([]byte(data), true)().(ContentMsg)
	if !ok {
		t.Fatal("Append did not return a ContentMsg")
	}
	b.AddContent(msg)
}

func TestKeepsLastLines(t *testing.T) {
	b, _ := New("STDIN", theme.Theme{}, 2, 3)
	add(t, &b, ndjson(1, 5))
	if got := string(b.GetInputJSON()); got != ndjson(3, 5) {
		t.Fatalf("one batch over the cap: kept %q, want lines 3-5", got)
	}
	add(t, &b, ndjson(6, 7))
	if got := string(b.GetInputJSON()); got != ndjson(5, 7) || b.Base() != len(ndjson(3, 4)) {
		t.Fatalf("kept %q from offset %d; want lines 5-7", got, b.Base())
	}
	if b.End() != len(ndjson(3, 7)) {
		t.Fatalf("End = %d, want the offset past everything kept so far", b.End())
	}
}

func TestLabelShowsDroppedLines(t *testing.T) {
	b, _ := New("STDIN", theme.Theme{}, 2, 3)
	b.SetSize(60, 20)
	add(t, &b, ndjson(1, 3))
	if strings.Contains(b.View(), "last") {
		t.Fatal("nothing dropped yet: want the plain label")
	}
	add(t, &b, ndjson(4, 9))
	if !strings.Contains(b.View(), "(last 3 lines)") {
		t.Fatalf("lines dropped from one big batch: want the label to say so, got:\n%s", b.View())
	}
}

func TestSmallBatchAfterBigOneKeepsMostLines(t *testing.T) {
	b, _ := New("STDIN", theme.Theme{}, 2, 100)
	add(t, &b, ndjson(1, 100))
	add(t, &b, ndjson(101, 110))
	if b.records < 90 || b.records > 100 {
		t.Fatalf("kept %d lines, want 90 to 100", b.records)
	}
	if !strings.HasSuffix(string(b.GetInputJSON()), ndjson(101, 110)) {
		t.Fatal("want the newest lines kept")
	}
}
