package jqplayground

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/noahgorstein/jqp/tui/bubbles/inputdata"
	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/theme"
)

func newLoading(t *testing.T) Bubble {
	t.Helper()
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	return update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
}

func shown(b Bubble) string { return string(b.inputdata.GetInputJSON()) }

func TestNDJSONStreamsCompleteLines(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("{\"a\":1}\n{\"b\"")})
	if got := shown(b); got != "{\"a\":1}\n" || !b.isJSONLines {
		t.Fatalf("after first batch: input %q, NDJSON %v; want the complete line as NDJSON", got, b.isJSONLines)
	}
	b = update(t, b, inputMsg{data: []byte(":2}\n")})
	if got := shown(b); got != "{\"a\":1}\n{\"b\":2}\n" {
		t.Fatalf("after second batch: input %q", got)
	}
	b = update(t, b, inputMsg{data: []byte(`{"c":3}`), eof: true})
	if got := shown(b); got != "{\"a\":1}\n{\"b\":2}\n{\"c\":3}\n" {
		t.Fatalf("at end: input %q, want the last line, without a newline, too", got)
	}
}

func TestWaitingThenLoading(t *testing.T) {
	b := newLoading(t)
	if !strings.Contains(b.inputdata.View(), "Waiting for input...") {
		t.Fatal("before any input: want the input panel to say it is waiting")
	}
	b = update(t, b, inputMsg{data: []byte("{\n")})
	if !strings.Contains(b.inputdata.View(), "Loading...") {
		t.Fatal("after input that cannot be shown yet: want Loading...")
	}
}

func TestPrettyJSONWaitsForEnd(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("{\n  \"a\": 1\n")})
	if got := shown(b); got != "" {
		t.Fatalf("before end: input %q, want nothing shown yet", got)
	}
	b = update(t, b, inputMsg{data: []byte("}\n"), eof: true})
	if got := shown(b); got != "{\n  \"a\": 1\n}\n" || b.isJSONLines {
		t.Fatalf("at end: input %q, NDJSON %v; want the whole document as JSON", got, b.isJSONLines)
	}
}

func TestInvalidInputExits(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("not json\n"), eof: true})
	if b.ExitMessage == "" {
		t.Fatal("want an exit message for invalid input")
	}
}

func TestNewLineResultsAppendAndKeepFocus(t *testing.T) {
	b := newReady(t, true)
	b.results = []byte("1\n")
	b.state = state.Input
	b = update(t, b, result("2\n", 8, 16))
	if b.state != state.Input || string(b.results) != "1\n2\n" || b.queriedTo != 16 {
		t.Fatalf("state %v, results %q, queried to %d; want focus kept, results appended, 16", b.state, b.results, b.queriedTo)
	}
}

func TestCatchUpQueriesOnlyNewLines(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("{\"a\":1}\n")})
	b.query, b.queriedTo, b.state = ".a", 8, state.Query
	b = update(t, b, inputMsg{data: []byte("{\"a\":2}\n")})
	var cmds []tea.Cmd
	b.catchUp(&cmds)
	if len(cmds) != 1 {
		t.Fatalf("got %d commands, want one query for the new line", len(cmds))
	}
	got, ok := cmds[0]().(queryResultMsg)
	if !ok {
		t.Fatal("want a query result")
	}
	got.parts[0].indented = "2\n"
	if want := withGen(result("2\n", 8, 16), b.gen); !reflect.DeepEqual(got, withQuery(want, ".a")) {
		t.Fatalf("got %+v; want results for the new line only, from 8 to 16", got)
	}
}

// content is the highlighted input for data, as Append returns it.
func content(data []byte, records int) inputdata.ContentMsg {
	return inputdata.ContentMsg{Parts: []inputdata.Part{{Content: string(data), Bytes: len(data), Records: records}}}
}

// lines returns n NDJSON lines.
func lines(n int) []byte {
	return bytes.Repeat([]byte("{\"a\":1}\n"), n)
}

func TestLiveStreamFollows(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: lines(100)})
	b = update(t, b, content(lines(100), 100))
	if b.live || strings.Contains(b.inputdata.View(), "100%") {
		t.Fatal("input that arrived without a pause: want it shown from the top")
	}
	b = update(t, b, inputMsg{data: lines(1), idle: true})
	b = update(t, b, content(lines(1), 1))
	if !b.live || !strings.Contains(b.inputdata.View(), "100%") {
		t.Fatal("input after a pause: want the input panel following at the bottom")
	}
}

func TestResultsDroppedWithTheirInput(t *testing.T) {
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	batch := lines(2)
	for i, want := range []string{"r1\n", "r2\n"} {
		b = update(t, b, inputMsg{data: batch})
		b = update(t, b, content(batch, 2))
		b = update(t, b, result(want, i*len(batch), (i+1)*len(batch)))
		if string(b.results) != want {
			t.Fatalf("batch %d: results %q, want %q, with results for dropped input gone", i+1, b.results, want)
		}
	}
}

func TestSkipsLinesThatArentJSON(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("starting server\n{\"a\":1}\n")})
	b = update(t, b, inputMsg{data: []byte("oops\n\n{\"a\":2}\n")})
	if got := shown(b); got != "{\"a\":1}\n{\"a\":2}\n" || !strings.Contains(b.inputdata.View(), "(2 skipped)") {
		t.Fatalf("input %q, panel:\n%s\nwant the JSON lines only, and 2 skipped in the label", got, b.inputdata.View())
	}
}

func TestStaleResultsIgnored(t *testing.T) {
	b := newReady(t, true)
	b.results = []byte("old\n")
	var cmds []tea.Cmd
	b.runQuery(&cmds, ".a", 0, false)
	b.handleCtrlC(&cmds)
	b = update(t, b, withGen(result("canceled\n", 0, 0), b.gen-1))
	if string(b.results) != "old\n" {
		t.Fatalf("results %q; want a canceled query's results ignored", b.results)
	}
}

func TestFailedQueryKeepsShownQuery(t *testing.T) {
	b := newReady(t, true)
	b.query, b.queriedTo, b.results = ".a", 8, []byte("1\n")
	var cmds []tea.Cmd
	b.runQuery(&cmds, ".[", 0, false)
	b = update(t, b, queryResultMsg{query: ".[", err: errors.New("bad query"), gen: b.gen})
	if b.query != ".a" || b.queriedTo != 8 || string(b.results) != "1\n" {
		t.Fatalf("query %q to %d, results %q; want the shown results and their query kept", b.query, b.queriedTo, b.results)
	}
}

func TestLongBannerThenJSONShows(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: bytes.Repeat([]byte("banner\n"), 30)})
	b = update(t, b, inputMsg{data: []byte("{\"a\":1}\n")})
	if got := shown(b); got != "{\"a\":1}\n" {
		t.Fatalf("input %q; want the first JSON line shown despite a long banner", got)
	}
}

func TestPrettyJSONPrefixIsNotNDJSON(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("{\n  \"tags\": [\n    \"a\",\n    \"b\"\n")})
	if b.isJSONLines {
		t.Fatal("part of a pretty-printed document: want it not taken for NDJSON")
	}
}

func TestCtrlCResumesCatchUp(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("{\"a\":1}\n{\"a\":2}\n")})
	b.query, b.queriedTo, b.state = ".a", 8, state.Running
	var cmds []tea.Cmd
	b.runQuery(&cmds, ".b", 0, false)
	cmds = nil
	b.handleCtrlC(&cmds)
	if len(cmds) != 1 || b.cancel == nil {
		t.Fatalf("got %d commands; want the shown query run on the lines it hasn't covered", len(cmds))
	}
}

func TestQueryGoesOnPastFailingLines(t *testing.T) {
	data := []byte("{\"a\":{\"b\":2}}\n{\"a\":\"str\"}\n{\"a\":{\"b\":3}}\n")
	results, err := executeQueryOnInput(context.Background(), ".a.b", data, true)
	var failed *lineErrors
	if results != "2\n3\n" || !errors.As(err, &failed) || failed.n != 1 {
		t.Fatalf("results %q, err %v; want results from the good lines and 1 failed line", results, err)
	}
}

func TestJSONAfterLinePrefixShows(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("2026-12-14T12:00:00Z {\"a\":1}\n[pod/web-1/app] {\"a\":2}\n")})
	if got := shown(b); got != "{\"a\":1}\n{\"a\":2}\n" {
		t.Fatalf("input %q; want the JSON after each line's prefix", got)
	}
}

func TestNoJSONWaitsWithoutHoldingIt(t *testing.T) {
	for _, line := range []string{"plain text\n", "[pod/web-1/app] starting worker\n"} {
		checkTextSkipped(t, line)
	}
}

func checkTextSkipped(t *testing.T, line string) {
	t.Helper()
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte(strings.Repeat(line, noJSONAfter))})
	if b.ExitMessage != "" || len(b.pending) != 0 {
		t.Fatalf("%q: exit %q, %d bytes held; want text let go of while waiting", line, b.ExitMessage, len(b.pending))
	}
	b = update(t, b, inputMsg{data: []byte(line + `{"a":1}` + "\n")})
	if got := shown(b); got != `{"a":1}`+"\n" || !strings.Contains(b.inputdata.View(), "1001 skipped") {
		t.Fatalf("%q: input %q; want the JSON shown and every text line counted as skipped", line, got)
	}
}

func TestMostlyTextWithJSONShows(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte(strings.Repeat("one\ntwo\n{\"a\":1}\n", noJSONAfter/3+1))})
	if !b.isJSONLines || b.ExitMessage != "" {
		t.Fatalf("NDJSON %v, exit %q; want a stream with some JSON shown", b.isJSONLines, b.ExitMessage)
	}
}

func TestFirstLineJSONThenTextIsLetGo(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte(`{"event":"start"}` + "\nplain text\nplain text\n")})
	b = update(t, b, inputMsg{data: []byte(strings.Repeat("plain text\n", 2*noJSONAfter))})
	if !b.isJSONLines || len(b.pending) != 0 {
		t.Fatalf("NDJSON %v, %d bytes held; want a JSON first line not to hold the text after it", b.isJSONLines, len(b.pending))
	}
}

func TestSkippedTextCountsTowardWaiting(t *testing.T) {
	text := strings.Repeat("banner\n", noJSONAfter)
	mixed := strings.Repeat("one\ntwo\n{\"a\":1}\n", 200)
	one := update(t, newLoading(t), inputMsg{data: []byte(text + mixed), eof: true})
	two := update(t, newLoading(t), inputMsg{data: []byte(text)})
	two = update(t, two, inputMsg{data: []byte(mixed), eof: true})
	if !one.isJSONLines || !two.isJSONLines {
		t.Fatalf("NDJSON in one read %v, in two reads %v; want the same input shown either way", one.isJSONLines, two.isJSONLines)
	}
}

func TestLongPrettyJSONWaits(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: append([]byte("{\n"), bytes.Repeat([]byte("  \"a\": 1,\n"), 2*noJSONAfter)...)})
	if b.ExitMessage != "" || b.isJSONLines {
		t.Fatalf("exit %q, NDJSON %v; want a long pretty-printed document to wait for its end", b.ExitMessage, b.isJSONLines)
	}
}

func TestStartsDocument(t *testing.T) {
	for line, want := range map[string]bool{
		"{": true, "[{": true, `{"a": 1,`: true, "[": true,
		"[pod/web-1/app] text": false, "[2026-12-14 12:00:01] app.INFO: x": false, "starting server": false,
		"12345": false, `{"event":"start"}`: false,
	} {
		if got := startsDocument([]byte(line)); got != want {
			t.Errorf("startsDocument(%q) = %v, want %v", line, got, want)
		}
	}
}

// result is a query result for the input from:to, with raw as its results.
func result(raw string, from, to int) queryResultMsg {
	return queryResultMsg{parts: []resultPart{{to: to, raw: raw, indented: raw}}, from: from, to: to}
}

func withQuery(m queryResultMsg, query string) queryResultMsg {
	m.query = query
	return m
}

func withGen(m queryResultMsg, gen int) queryResultMsg {
	m.gen = gen
	return m
}

func TestResultsSplitAtInputParts(t *testing.T) {
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	for i := range 2 {
		batch := []byte(fmt.Sprintf("{\"a\":%d}\n{\"a\":%d}\n", 2*i, 2*i+1))
		b = update(t, b, inputMsg{data: batch})
		b = update(t, b, content(batch, 2))
	}
	var cmds []tea.Cmd
	b.runQuery(&cmds, ".a", 0, false)
	b = update(t, b, cmds[0]())
	if len(b.resultChunks) != 2 || string(b.results) != "0\n1\n2\n3\n" {
		t.Fatalf("chunks %v, results %q; want one chunk per input part", b.resultChunks, b.results)
	}
}

func TestFailedCountDroppedWithInput(t *testing.T) {
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	batch := lines(2)
	for i := range 2 {
		b = update(t, b, inputMsg{data: batch})
		b = update(t, b, content(batch, 2))
		msg := result("", i*len(batch), (i+1)*len(batch))
		msg.parts[0].failed = 2
		b = update(t, b, msg)
	}
	if b.failed != 2 || !strings.Contains(b.output.View(), "(2 failed)") {
		t.Fatalf("failed %d; want only the kept lines' failures counted", b.failed)
	}
}

func TestQueryStatusCountsKeptFailures(t *testing.T) {
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	batch := lines(2)
	for range 2 {
		b = update(t, b, inputMsg{data: batch})
		b = update(t, b, content(batch, 2))
	}
	// A new query's result for both batches, after the first was dropped.
	msg := result("", 0, 2*len(batch))
	msg.parts = []resultPart{{to: len(batch), failed: 2}, {to: 2 * len(batch), failed: 2}}
	msg.failed, msg.lineErr = 4, errors.New("boom")
	b = update(t, b, msg)
	if !strings.Contains(b.statusbar.View(), "failed on 2 lines") {
		t.Fatalf("status %q; want only the kept lines' failures counted", b.statusbar.View())
	}
}

func TestFastInputBatchIsCapped(t *testing.T) {
	chunks, done := make(chan []byte), make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case chunks <- make([]byte, 64*1024):
			case <-done:
				return
			}
		}
	}()
	if msg := collectInput(nil, chunks); len(msg.data) > maxInputBatch+64*1024 {
		t.Fatalf("batch of %d bytes; want it to end once it reaches %d", len(msg.data), maxInputBatch)
	}
}

func TestLongLineSkipped(t *testing.T) {
	b := newLoading(t)
	b = update(t, b, inputMsg{data: []byte("{\"a\":1}\n")})
	chunk := bytes.Repeat([]byte("x"), maxLineBytes/2+1)
	for range 3 {
		b = update(t, b, inputMsg{data: chunk})
	}
	if len(b.pending) > maxLineBytes {
		t.Fatalf("%d bytes held; want a line past %d bytes let go of", len(b.pending), maxLineBytes)
	}
	b = update(t, b, inputMsg{data: []byte("xx\n{\"b\":2}\n")})
	if got := shown(b); got != "{\"a\":1}\n{\"b\":2}\n" || !strings.Contains(b.inputdata.View(), "1 skipped") {
		t.Fatalf("input %q; want the long line skipped and the lines around it kept", got)
	}
}

func TestTextAfterDocumentStartLetGo(t *testing.T) {
	for _, start := range []string{"{\n", "{\n  \"port\": 80\n}\n"} {
		b := newLoading(t)
		b = update(t, b, inputMsg{data: []byte(start + strings.Repeat("not json\n", 2*noJSONAfter))})
		if b.scan.document || len(b.pending) != 0 {
			t.Fatalf("%q: document %v, %d bytes held; want text after it let go of", start, b.scan.document, len(b.pending))
		}
	}
}

func TestQueryRunsOnEachLine(t *testing.T) {
	for _, tt := range []struct{ input, want, err string }{
		{"{\"a\":1}\n{\"a\":2}\n", "1\n2\n", "<nil>"},
		{"{\"a\":1}\r\n{\"a\":2}\r\n", "1\n2\n", "<nil>"},
		{"{\"a\":1}\n{\"a\":2}", "1\n2\n", "<nil>"},
		{"{\"a\":1}\n\n{\"a\":2}\n", "1\n2\n", "query failed on 1 lines, first: EOF"},
	} {
		got, err := executeQueryOnInput(context.Background(), ".a", []byte(tt.input), true)
		if got != tt.want || fmt.Sprint(err) != tt.err {
			t.Errorf("%q: results %q, err %v; want %q, %s", tt.input, got, err, tt.want, tt.err)
		}
	}
}

// behindBubble returns a playground whose catch-up queries fell behind: the
// input moved on to 32-64 while the catch-up for 16-32 ran. It returns the
// next catch-up's result, for the newest part of the input.
func behindBubble(t *testing.T) (Bubble, queryResultMsg) {
	t.Helper()
	b, err := New(strings.NewReader(""), "STDIN", "", theme.Theme{}, 0, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	b = update(t, b, tea.WindowSizeMsg{Width: 80, Height: 24})
	b = update(t, b, inputMsg{data: lines(2)})
	b = update(t, b, content(lines(2), 2))
	b = update(t, b, withQuery(result("1\n1\n", 0, 16), ".a"))
	for range 3 {
		b = update(t, b, inputMsg{data: lines(2)})
		b = update(t, b, content(lines(2), 2))
	}
	var cmds []tea.Cmd
	b.handleQueryResultMsg(withGen(withQuery(result("1\n1\n", 16, 32), ".a"), b.gen), &cmds)
	return b, runCmd(t, cmds)
}

func TestCatchUpSkipsAheadWhenBehind(t *testing.T) {
	b, got := behindBubble(t)
	if got.from != 48 || b.skippedTo != 48 {
		t.Fatalf("catch-up from %d, skipped to %d; want only the newest part, 48-64, queried", got.from, b.skippedTo)
	}
}

func TestSkippedLinesFilledInAtEnd(t *testing.T) {
	b, got := behindBubble(t)
	b.state = state.Input
	var cmds []tea.Cmd
	b.handleQueryResultMsg(got, &cmds)
	cmds = nil
	b.handleInput(inputMsg{eof: true}, &cmds)
	got = runCmd(t, cmds)
	b.handleQueryResultMsg(got, &cmds)
	if !got.refill || string(b.results) != "1\n1\n1\n1\n" || b.state != state.Input {
		t.Fatalf("refill %v, results %q, state %v; want the skipped lines filled in at the end, focus kept", got.refill, b.results, b.state)
	}
}

func TestNoFillInBeforeLastInputShows(t *testing.T) {
	b, got := behindBubble(t)
	var cmds []tea.Cmd
	b.handleInput(inputMsg{data: lines(2), eof: true}, &cmds)
	cmds = nil
	b.handleQueryResultMsg(got, &cmds)
	if len(cmds) > 0 {
		t.Fatal("input ended but its last lines aren't shown yet: want the fill-in to wait for them")
	}
}

// runCmd runs the last command and returns its query result.
func runCmd(t *testing.T, cmds []tea.Cmd) queryResultMsg {
	t.Helper()
	if len(cmds) == 0 {
		t.Fatal("want a query")
	}
	got, ok := cmds[len(cmds)-1]().(queryResultMsg)
	if !ok {
		t.Fatal("want a query result")
	}
	return got
}
