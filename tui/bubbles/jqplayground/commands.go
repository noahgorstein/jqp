package jqplayground

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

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
	rawResults         string
	highlightedResults string
	query              string
	from, to, gen      int
	err                error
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

func processJSONLinesWithQuery(ctx context.Context, results *strings.Builder, query *gojq.Query, data []byte) error {
	const maxBufferSize = 100 * 1024 * 1024 // 100MB max buffer size

	processLine := func(line []byte) error {
		return processJSONWithQuery(ctx, results, query, line)
	}

	return utils.ScanLinesWithDynamicBufferSize(data, maxBufferSize, processLine)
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
	if err := processor(ctx, &results, query, data); err != nil {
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
		msg.rawResults, msg.err = results, err
		if err == nil {
			var highlighted *bytes.Buffer
			highlighted, msg.err = utils.Prettify([]byte(results), style, true, indent)
			if highlighted != nil {
				msg.highlightedResults = highlighted.String()
			}
		}
		return msg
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
