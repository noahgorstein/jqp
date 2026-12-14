package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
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

// Indent indents JSON, or each line of NDJSON when isJSONLines is true,
// with indent spaces a level; values below 1 fall back to DefaultIndent.
// Input that isn't valid JSON is kept as it is. Panels color it as they
// show it.
func Indent(input []byte, isJSONLines bool, indent int) string {
	unit := indentUnit(indent)
	var buf bytes.Buffer
	if !isJSONLines {
		indentOne(&buf, input, unit)
		return buf.String()
	}
	for line := range bytes.Lines(input) {
		indentOne(&buf, bytes.TrimRight(line, "\r\n"), unit)
		buf.WriteByte('\n')
	}
	return buf.String()
}

func indentOne(buf *bytes.Buffer, input []byte, unit string) {
	if json.Indent(buf, input, "", unit) != nil {
		buf.Write(input)
	}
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
