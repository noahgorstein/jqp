package jqplayground

import (
	"bufio"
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

type queryResultMsg struct {
	rawResults         string
	highlightedResults string
}

type writeToFileMsg struct{}

type copyQueryToClipboardMsg struct{}

type copyResultsToClipboardMsg struct{}

// stdinLineMsg is delivered when a new line is read from streaming stdin.
// It carries the raw line bytes (including the trailing newline, when present)
// and any error encountered while reading (e.g. io.EOF at end of stream).
type stdinLineMsg struct {
	line []byte
	err  error
}

// readStdinLineCmd reads a single line from the bubble's persistent stdin reader
// and returns it as a stdinLineMsg. The caller is responsible for re-invoking it
// to keep reading subsequent lines until the stream ends.
func readStdinLineCmd(stdin *bufio.Reader) tea.Cmd {
	return func() tea.Msg {
		line, err := stdin.ReadBytes('\n')
		return stdinLineMsg{line: line, err: err}
	}
}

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

func (b *Bubble) executeQueryOnInput(ctx context.Context) (string, error) {
	var results strings.Builder
	query, err := gojq.Parse(b.queryinput.GetInputValue())
	if err != nil {
		return "", err
	}

	processor := processJSONWithQuery

	if b.isJSONLines {
		processor = processJSONLinesWithQuery
	}
	if err := processor(ctx, &results, query, b.inputdata.GetInputJSON()); err != nil {
		return "", err
	}
	return results.String(), nil
}

func (b *Bubble) executeQueryCommand(ctx context.Context) tea.Cmd {
	return func() tea.Msg {
		results, err := b.executeQueryOnInput(ctx)
		if err != nil {
			return errorMsg{error: err}
		}
		highlightedOutput, err := utils.Prettify([]byte(results), b.theme.ChromaStyle, true, b.indent)
		if err != nil {
			return errorMsg{error: err}
		}
		return queryResultMsg{
			rawResults:         results,
			highlightedResults: highlightedOutput.String(),
		}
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
		err := clipboard.WriteAll(b.results)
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
		err := os.WriteFile(b.fileselector.GetInput(), []byte(b.results), 0o600)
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
