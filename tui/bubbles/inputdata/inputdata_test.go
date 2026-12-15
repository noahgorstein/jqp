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

func TestReflowWrapsForNewWidth(t *testing.T) {
	b, _ := New("STDIN", theme.Theme{}, 2, 0)
	b.SetSize(40, 20)
	b.Reflow()
	if !strings.Contains(b.View(), "Waiting for input...") {
		t.Fatal("reflow before any input: want the placeholder kept")
	}
	add(t, &b, `{"msg":"`+strings.Repeat("word ", 30)+`"}`+"\n")
	narrow := b.lines.Len()
	b.SetSize(200, 20)
	b.Reflow()
	if b.lines.Len() >= narrow || b.segments[0].lines != b.lines.Len() {
		t.Fatalf("got %d lines (segment says %d), want fewer than %d at a wider width", b.lines.Len(), b.segments[0].lines, narrow)
	}
}

func TestQueryEndWaitsForShownInput(t *testing.T) {
	b, _ := New("STDIN", theme.Theme{}, 2, 100)
	add(t, &b, ndjson(1, 2))
	b.Append([]byte(ndjson(3, 4)), true)
	if b.QueryEnd() != len(ndjson(1, 2)) || b.End() != len(ndjson(1, 4)) {
		t.Fatalf("QueryEnd %d, End %d; want queries to stop where shown input ends", b.QueryEnd(), b.End())
	}
}

func TestWrapToggle(t *testing.T) {
	b, _ := New("STDIN", theme.Theme{}, 2, 0)
	b.SetSize(40, 20)
	line := `{"msg":"` + strings.Repeat("word ", 30) + `"}` + "\n"
	add(t, &b, line)
	if b.lines.Len() <= 3 {
		t.Fatal("want the long line wrapped at first")
	}
	b.SetWrap(false)
	add(t, &b, line)
	// Each line is indented to 3 rows: {, "msg", }.
	if b.lines.Len() != 6 || b.segments[0].lines != 3 {
		t.Fatalf("got %d rows (first segment says %d); want 3 a line, none wrapped", b.lines.Len(), b.segments[0].lines)
	}
}
