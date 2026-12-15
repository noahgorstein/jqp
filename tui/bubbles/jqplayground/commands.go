package jqplayground

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf16"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/itchyny/gojq"

	"github.com/noahgorstein/jqp/tui/utils"
)

type errorMsg struct {
	error error
}

// queryResultMsg carries the results of query on the input bytes from:to,
// counted from the start of all input read. Results from a later offset than
// 0 are for newly read NDJSON lines. gen numbers the run, so results of a run
// that was canceled or replaced are ignored.
type queryResultMsg struct {
	// parts are the results, split where parts of the input end, so they
	// can be dropped with their input.
	parts         []resultPart
	query         string
	from, to, gen int
	err           error
	// failed counts NDJSON lines the query failed on, and lineErr is the
	// first such error; results from the other lines are kept, as jq does.
	failed  int
	lineErr error
}

// resultPart is the results for the input up to offset to, raw and
// indented.
type resultPart struct {
	to, failed    int
	raw, indented string
}

// resultChunk is results added at once: the input offset they cover up to,
// and their length in results.
type resultChunk struct {
	to, raw, failed int
}

type writeToFileMsg struct{}

type copyQueryToClipboardMsg struct{}

type copyResultsToClipboardMsg struct{}

// processQueryResults iterates through the results of a gojq query on the provided JSON object
// and appends the formatted results to the provided string builder.
func processQueryResults(ctx context.Context, results *strings.Builder, query *gojq.Query, obj any) error {
	iter := query.RunWithContext(ctx, obj)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}

		if err, ok := v.(error); ok {
			return err
		}

		if r, err := gojq.Marshal(v); err == nil {
			fmt.Fprintf(results, "%s\n", string(r))
		}
	}
	return nil
}

func processJSONWithQuery(ctx context.Context, results *strings.Builder, query *gojq.Query, data []byte) error {
	var obj any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&obj); err != nil {
		return err
	}
	err := processQueryResults(ctx, results, query, obj)
	if err != nil {
		return err
	}

	return nil
}

// lineErrors reports the NDJSON lines a query failed on.
type lineErrors struct {
	n     int
	first error
}

func (e *lineErrors) Error() string {
	return fmt.Sprintf("query failed on %d lines, first: %v", e.n, e.first)
}

// processJSONLinesWithQuery runs query on each line and, like jq, goes on
// past lines it fails on, keeping their results from before the error. It
// returns a *lineErrors if there were any.
func processJSONLinesWithQuery(ctx context.Context, results *strings.Builder, query *gojq.Query, data []byte) error {
	var failed lineErrors
	for line := range bytes.Lines(data) {
		err := processJSONWithQuery(ctx, results, query, bytes.TrimRight(line, "\r\n"))
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			failed.n++
			failed.first = cmp.Or(failed.first, err)
		}
	}
	if failed.n > 0 {
		return &failed
	}
	return nil
}

func executeQueryOnInput(ctx context.Context, queryString string, data []byte, isJSONLines bool) (string, error) {
	query, err := gojq.Parse(queryString)
	if err != nil {
		return "", err
	}
	return runQueryOnInput(ctx, query, data, isJSONLines)
}

// runQueryOnInput runs a parsed query on data.
func runQueryOnInput(ctx context.Context, query *gojq.Query, data []byte, isJSONLines bool) (string, error) {
	var results strings.Builder
	processor := processJSONWithQuery
	if isJSONLines {
		processor = processJSONLinesWithQuery
	}
	err := processor(ctx, &results, query, data)
	var failed *lineErrors
	if errors.As(err, &failed) {
		return results.String(), err
	}
	if err != nil {
		return "", err
	}
	return results.String(), nil
}

// executeQueryCommand runs query on the input from byte offset from on,
// each part of the input on its own. A query that is canceled, by ctrl+c or
// a newer query, returns no message.
func (b *Bubble) executeQueryCommand(ctx context.Context, query string, from int) tea.Cmd {
	isJSONLines := b.isJSONLines
	indent := b.indent
	data, base := b.inputdata.GetInputJSON(), b.inputdata.Base()
	data = data[:b.inputdata.QueryEnd()-base]
	msg := queryResultMsg{query: query, from: from, to: base + len(data), gen: b.gen}
	pieces := splitInput(data, base, max(from, base), b.inputdata.PartEnds())
	return func() tea.Msg {
		if !msg.run(ctx, pieces, isJSONLines, indent) {
			return nil
		}
		return msg
	}
}

// run runs the message's query on each piece of input in turn, until one
// fails the query. It reports false if the query was canceled.
func (m *queryResultMsg) run(ctx context.Context, pieces []inputPiece, isJSONLines bool, indent int) bool {
	query, err := gojq.Parse(m.query)
	if err != nil {
		m.err = err
		return true
	}
	for _, p := range pieces {
		results, err := runQueryOnInput(ctx, query, p.data, isJSONLines)
		if ctx.Err() != nil {
			return false
		}
		if m.addResults(p.to, results, err, indent); m.err != nil {
			break
		}
	}
	return true
}

// inputPiece is input to query, ending at offset to.
type inputPiece struct {
	data []byte
	to   int
}

// splitInput splits data, which starts at offset base, into pieces from
// offset from on that end at ends, and at the end of data.
func splitInput(data []byte, base, from int, ends []int) []inputPiece {
	var pieces []inputPiece
	for _, end := range ends {
		if end > from && end < base+len(data) {
			pieces = append(pieces, inputPiece{data[from-base : end-base], end})
			from = end
		}
	}
	return append(pieces, inputPiece{data[from-base:], base + len(data)})
}

// addResults adds the results for the input up to offset to, indented,
// unless an earlier part failed the query. Lines the query failed on are
// counted, and don't fail it.
func (m *queryResultMsg) addResults(to int, results string, err error, indent int) {
	var failed *lineErrors
	n := 0
	if errors.As(err, &failed) {
		n, m.failed = failed.n, m.failed+failed.n
		m.lineErr, err = cmp.Or(m.lineErr, failed.first), nil
	}
	if err != nil {
		m.err = err
		return
	}
	m.parts = append(m.parts, resultPart{to, n, results, utils.Indent([]byte(results), true, indent)})
}

func (b Bubble) saveOutput() tea.Cmd {
	if b.fileselector.GetInput() == "" {
		return b.copyOutputToClipboard()
	}
	return b.writeOutputToFile()
}

func (b Bubble) copyOutputToClipboard() tea.Cmd {
	return func() tea.Msg {
		err := writeClipboard(string(b.results))
		if err != nil {
			return errorMsg{
				error: err,
			}
		}
		return copyResultsToClipboardMsg{}
	}
}

func (b Bubble) writeOutputToFile() tea.Cmd {
	return func() tea.Msg {
		err := os.WriteFile(b.fileselector.GetInput(), b.results, 0o600)
		if err != nil {
			return errorMsg{
				error: err,
			}
		}
		return writeToFileMsg{}
	}
}

func (b Bubble) copyQueryToClipboard() tea.Cmd {
	return func() tea.Msg {
		err := writeClipboard(b.queryinput.GetInputValue())
		if err != nil {
			return errorMsg{
				error: err,
			}
		}
		return copyQueryToClipboardMsg{}
	}
}

// writeClipboard copies text to the system clipboard. In WSL that is the
// Windows clipboard, which only clip.exe reaches; without it, such as with
// Windows interop off, the Linux tools are tried as elsewhere.
func writeClipboard(text string) error {
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		clipErr := clipExe(text)
		if clipErr == nil {
			return nil
		}
		if err := clipboard.WriteAll(text); err != nil {
			return errors.Join(clipErr, err)
		}
		return nil
	}
	return clipboard.WriteAll(text)
}

func clipExe(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	clip := exec.CommandContext(ctx, "clip.exe")
	clip.Stdin = bytes.NewReader(utf16LE(text))
	return clip.Run()
}

// utf16LE encodes text as UTF-16 after a byte order mark, which clip.exe
// reads as Unicode. Other input it reads in the console's code page.
func utf16LE(text string) []byte {
	b := make([]byte, 0, 2+2*len(text))
	b = binary.LittleEndian.AppendUint16(b, 0xFEFF)
	var units [2]uint16
	for _, r := range text {
		for _, u := range utf16.AppendRune(units[:0], r) {
			b = binary.LittleEndian.AppendUint16(b, u)
		}
	}
	return b
}
