package jqplayground

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v2"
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
	rawResults         string
	highlightedResults string
	query              string
	from, to, gen      int
	err                error
	// failed counts NDJSON lines the query failed on, and lineErr is the
	// first such error; results from the other lines are kept, as jq does.
	failed  int
	lineErr error
}

// resultChunk is results added at once: the input offset they cover up to,
// and their length in results.
type resultChunk struct {
	to, raw int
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
	const maxBufferSize = 100 * 1024 * 1024 // 100MB max buffer size

	var failed lineErrors
	processLine := func(line []byte) error {
		err := processJSONWithQuery(ctx, results, query, line)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			failed.n++
			failed.first = cmp.Or(failed.first, err)
		}
		return nil
	}

	if err := utils.ScanLinesWithDynamicBufferSize(data, maxBufferSize, processLine); err != nil {
		return err
	}
	if failed.n > 0 {
		return &failed
	}
	return nil
}

func executeQueryOnInput(ctx context.Context, queryString string, data []byte, isJSONLines bool) (string, error) {
	var results strings.Builder
	query, err := gojq.Parse(queryString)
	if err != nil {
		return "", err
	}

	processor := processJSONWithQuery
	if isJSONLines {
		processor = processJSONLinesWithQuery
	}
	err = processor(ctx, &results, query, data)
	var failed *lineErrors
	if errors.As(err, &failed) {
		return results.String(), err
	}
	if err != nil {
		return "", err
	}
	return results.String(), nil
}

// executeQueryCommand runs query on the input from byte offset from on. A
// query that is canceled, by ctrl+c or a newer query, returns no message.
func (b *Bubble) executeQueryCommand(ctx context.Context, query string, from int) tea.Cmd {
	isJSONLines := b.isJSONLines
	style, indent := b.theme.ChromaStyle, b.indent
	data, base := b.inputdata.GetInputJSON(), b.inputdata.Base()
	msg := queryResultMsg{query: query, from: from, to: base + len(data), gen: b.gen}
	data = data[max(from-base, 0):]
	return func() tea.Msg {
		results, err := executeQueryOnInput(ctx, query, data, isJSONLines)
		if ctx.Err() != nil {
			return nil
		}
		msg.setResults(results, err, style, indent)
		return msg
	}
}

// setResults sets the message's results and highlights them. Lines the
// query failed on are counted, and don't fail the results.
func (m *queryResultMsg) setResults(results string, err error, style *chroma.Style, indent int) {
	var failed *lineErrors
	if errors.As(err, &failed) {
		m.failed, m.lineErr, err = failed.n, failed.first, nil
	}
	m.rawResults, m.err = results, err
	if err != nil {
		return
	}
	highlighted, err := utils.Prettify([]byte(results), style, true, indent)
	m.err = err
	if highlighted != nil {
		m.highlightedResults = highlighted.String()
	}
}

func (b Bubble) saveOutput() tea.Cmd {
	if b.fileselector.GetInput() == "" {
		return b.copyOutputToClipboard()
	}
	return b.writeOutputToFile()
}

func (b Bubble) copyOutputToClipboard() tea.Cmd {
	return func() tea.Msg {
		err := clipboard.WriteAll(string(b.results))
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
		err := clipboard.WriteAll(b.queryinput.GetInputValue())
		if err != nil {
			return errorMsg{
				error: err,
			}
		}
		return copyQueryToClipboardMsg{}
	}
}
