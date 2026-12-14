package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// DefaultIndent is the number of spaces used to indent prettified JSON when the
// configured indent is unset or invalid.
const DefaultIndent = 4

// indentUnit returns the string used to indent one level of prettified JSON for
// the given number of spaces, falling back to DefaultIndent when spaces is not a
// positive number.
func indentUnit(spaces int) string {
	if spaces < 1 {
		spaces = DefaultIndent
	}
	return strings.Repeat(" ", spaces)
}

// IsValidInput checks the validity of input data as JSON or JSON lines.
// It takes a byte slice 'data' and returns two boolean values indicating
// whether the data is valid JSON and valid JSON lines, along with an error
// if the data is not valid in either format.
func IsValidInput(data []byte) (isValidJSON bool, isValidJSONLines bool, err error) {
	if len(data) == 0 {
		err = errors.New("data is not valid JSON or NDJSON")
		return false, false, err
	}

	isValidJSON = IsValidJSON(data) == nil
	isValidJSONLines = IsValidJSONLines(data) == nil

	if !isValidJSON && !isValidJSONLines {
		err = errors.New("data is not valid JSON or NDJSON")
		return false, false, err
	}

	return isValidJSON, isValidJSONLines, nil
}

func highlightJSON(w io.Writer, source string, style *chroma.Style) error {
	l := lexers.Get("json")
	if l == nil {
		l = lexers.Fallback
	}
	l = chroma.Coalesce(l)

	it, err := l.Tokenise(nil, source)
	if err != nil {
		return err
	}
	return formatTokens(w, it, style)
}

func formatTokens(w io.Writer, it chroma.Iterator, style *chroma.Style) error {
	f := formatters.Get(getTerminalColorSupport())
	if f == nil {
		f = formatters.Fallback
	}
	if style == nil {
		style = styles.Fallback
	}
	return f.Format(w, style, it)
}

func IsValidJSON(input []byte) error {
	var js json.RawMessage
	return json.Unmarshal(input, &js)
}

func IsValidJSONLines(input []byte) error {
	maxBufferSize := 100 * 1024 * 1024 // 100MB
	err := ScanLinesWithDynamicBufferSize(input, maxBufferSize, IsValidJSON)
	if err != nil {
		return err
	}
	return nil
}

func indentJSON(input *[]byte, output *bytes.Buffer, indent string) error {
	err := IsValidJSON(*input)
	if err != nil {
		return nil
	}
	err = json.Indent(output, []byte(*input), "", indent)
	if err != nil {
		return err
	}
	return nil
}

func prettifyJSON(input []byte, chromaStyle *chroma.Style, indent string) (*bytes.Buffer, error) {
	var indentedBuf bytes.Buffer
	err := indentJSON(&input, &indentedBuf, indent)
	if err != nil {
		return nil, err
	}
	if indentedBuf.Len() == 0 {
		err := highlightJSON(&indentedBuf, string(input), chromaStyle)
		if err != nil {
			return nil, err
		}
		return &indentedBuf, nil
	}
	var highlightedBuf bytes.Buffer
	err = formatTokens(&highlightedBuf, jsonTokens(indentedBuf.String()), chromaStyle)
	if err != nil {
		return nil, err
	}
	return &highlightedBuf, nil
}

// Prettify indents and syntax-highlights the input JSON (or NDJSON when
// isJSONLines is true). The indent argument is the number of spaces used for
// each indentation level; values below 1 fall back to DefaultIndent.
func Prettify(inputJSON []byte, chromaStyle *chroma.Style, isJSONLines bool, indent int) (*bytes.Buffer, error) {
	unit := indentUnit(indent)
	if !isJSONLines {
		return prettifyJSON(inputJSON, chromaStyle, unit)
	}

	var buf bytes.Buffer
	processLine := func(line []byte) error {
		hightlighedLine, err := prettifyJSON(line, chromaStyle, unit)
		if err != nil {
			return err
		}
		buf.Write(hightlighedLine.Bytes())
		return buf.WriteByte('\n')
	}

	const maxBufferSize = 100 * 1024 * 1024 // 100MB max buffer size
	err := ScanLinesWithDynamicBufferSize(inputJSON, maxBufferSize, processLine)
	if err != nil {
		return nil, err
	}
	return &buf, nil
}

// JSONLines returns the JSON in each line of data, as JSONInLine finds it,
// each ending in a newline, and how many other non-blank lines it left out.
func JSONLines(data []byte) (kept []byte, skipped int) {
	for line := range bytes.Lines(data) {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		js, ok := JSONInLine(trimmed)
		if !ok {
			skipped++
			continue
		}
		if len(js) == len(trimmed) {
			js = bytes.TrimRight(line, "\r\n")
		}
		kept = append(append(kept, js...), '\n')
	}
	return kept, skipped
}

// logPrefix matches the prefixes log tools put before each line, in the
// order they combine: a `docker compose logs` service name (`app-1  | `),
// a `kubectl logs --prefix` source (`[pod/web-1/app] `), and a timestamp
// from `--timestamps` (`2026-12-14T12:00:00.123456789Z `). At least one is
// required, and a JSON object must follow.
var logPrefix = regexp.MustCompile(`^(?:[\w.-]+ +\| +)?(?:\[[^\]\s]+\] +)?(?:\d{4}-\d\d-\d\dT[\d:.]+(?:Z|[+-]\d\d:?\d\d) +)?\{`)

// maxLogPrefix is how far into a line a prefix may go.
const maxLogPrefix = 256

// JSONInLine returns the JSON in a trimmed line: all of it, or a JSON
// object after a prefix that log tools add, as logPrefix matches.
func JSONInLine(trimmed []byte) ([]byte, bool) {
	if json.Valid(trimmed) {
		return trimmed, true
	}
	m := logPrefix.FindIndex(trimmed[:min(len(trimmed), maxLogPrefix)])
	if m == nil || m[1] == 1 || trimmed[len(trimmed)-1] != '}' {
		return nil, false
	}
	obj := trimmed[m[1]-1:]
	return obj, json.Valid(obj)
}
