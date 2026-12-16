package jqplayground

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/itchyny/gojq"
)

const (
	// completionValues is how many input values keys are looked up in.
	completionValues = 100
	// completionOutputs is how many outputs of the query so far are looked at.
	completionOutputs = 1000
	completionTimeout = 100 * time.Millisecond
	// completionBytes is how much of the input keys are looked up in, as the
	// values decoded are kept. ponytail: a single JSON value bigger than this
	// gets no completions; decode just the keys along the path if it matters.
	completionBytes = 8 << 20
)

// keyAtEnd matches a query ending in a key being written, such as .us in
// .users[] | .us: what comes before the dot, and the start of the key.
var keyAtEnd = regexp.MustCompile(`^(.*)\.([A-Za-z_][A-Za-z0-9_]*)?$`)

// quotedKeyAtEnd matches a query ending in a quoted key being written, such
// as ."first n or .["first n: what comes before, the dot or bracket, and
// the start of the key.
var quotedKeyAtEnd = regexp.MustCompile(`^(.*)(\.|\[)"([^"\\]*)$`)

// identifier matches the keys that can follow a dot as they are.
var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// plain matches the keys that can be quoted without escapes.
var plain = regexp.MustCompile(`^[^"\\\x00-\x1f]*$`)

// completionMsg has the completions for query.
type completionMsg struct {
	query       string
	completions []string
}

// inputValues are the input values keys are completed from, decoded once,
// by the first completion that needs them, and shared by those after it.
type inputValues struct {
	once   sync.Once
	data   []byte
	values []any
}

func (v *inputValues) get() []any {
	v.once.Do(func() {
		v.values = decodeValues(v.data[:min(len(v.data), completionBytes)], completionValues)
	})
	return v.values
}

// keyInQuery is a key being written at the end of a query.
type keyInQuery struct {
	// path is the query for the value whose keys complete it.
	path string
	// start is the start of the key, as written.
	start string
	// end closes the key: nothing after a dot, the quote, or the quote and
	// bracket.
	end string
}

// findKey finds the key being written at the end of query, if any.
func findKey(query string) (keyInQuery, bool) {
	if m := quotedKeyAtEnd.FindStringSubmatch(query); m != nil {
		if m[2] == "[" {
			// After a value, ["key"] picks a key; anywhere else it is an array.
			return keyInQuery{valueOf(m[1]), m[3], `"]`}, !startsValue(m[1])
		}
		return keyInQuery{valueOf(m[1]), m[3], `"`}, !strings.HasSuffix(m[1], ".")
	}
	if m := keyAtEnd.FindStringSubmatch(query); m != nil {
		return keyInQuery{valueOf(m[1]), m[2], ""}, !strings.HasSuffix(m[1], ".")
	}
	return keyInQuery{}, false
}

// valueOf is the query for the value text ends in, such as .a in .a.b, or
// for the input of the value that starts after text, such as after .a + or
// in select(. That input is the input of the pipe the value is in, through
// each bracket it is in, and in map( and the like each element of it.
// ponytail: in reduce, foreach, with_entries( and the like, the input is
// taken to be that of the bracket, not what they give their arguments, and
// pipes in if and try aren't told apart from those around them, which gets
// no completions; parse the query if those matter.
func valueOf(text string) string {
	start := pathStart(text)
	before, path := text[:start], text[start:]
	if !startsValue(before) {
		return text
	}
	input := inputAt(before)
	if path == "" {
		return input
	}
	return input + " | " + path
}

// inputAt is the query for the input of a value starting after before.
func inputAt(before string) string {
	input := "."
	levels := openBrackets(before)
	for i, l := range levels {
		if l.pipe >= 0 {
			input += " | " + before[l.start:l.pipe]
		}
		if i+1 < len(levels) && eachElement.MatchString(before[:levels[i+1].start]) {
			input += " | .[]"
		}
	}
	return input
}

// level is the text in a bracket still open, or all of it at the top.
type level struct {
	// start is where its last part starts: after the bracket, or after the
	// last ; or, in an object, the last : or ,.
	start int
	// pipe is where the last pipe in the part is, or -1.
	pipe int
	// object reports whether the bracket is {.
	object bool
}

// part starts a new part of the level after offset i.
func (l *level) part(i int) {
	l.start, l.pipe = i+1, -1
}

// openBrackets returns the levels of text: the top, then each bracket still
// open at its end, in order. Pipes in brackets closed and in strings are
// skipped.
//
//nolint:revive // one scan, clearest as one switch
func openBrackets(text string) []level {
	levels := []level{{0, -1, false}}
	for i := 0; i < len(text); i++ {
		top := &levels[len(levels)-1]
		switch c := text[i]; c {
		case '"':
			i = stringEnd(text, i)
		case '(', '[', '{':
			levels = append(levels, level{i + 1, -1, c == '{'})
		case ')', ']', '}':
			if len(levels) > 1 {
				levels = levels[:len(levels)-1]
			}
		case ';':
			top.part(i)
		case ':', ',':
			if top.object {
				top.part(i)
			}
		case '|':
			top.pipe = i
		default:
			// Part of a value.
		}
	}
	return levels
}

// stringEnd returns where the string starting at i in text ends, going over
// escapes and interpolations in it, or the end of text.
//
//nolint:revive // one scan, clearest as one switch
func stringEnd(text string, i int) int {
	depth := 0
	for i++; i < len(text); i++ {
		switch {
		case text[i] == '\\' && depth == 0:
			if strings.HasPrefix(text[i:], `\(`) {
				depth++
			}
			i++
		case text[i] == '(' && depth > 0:
			depth++
		case text[i] == ')' && depth > 0:
			depth--
		case text[i] == '"' && depth == 0:
			return i
		default:
			// Inside the string.
		}
	}
	return len(text)
}

// pathStart is where the path text ends in starts, such as the .a in
// [.a["b"].c, going back over brackets and quoted keys.
//
//nolint:revive // one scan back, clearest as one switch
func pathStart(text string) int {
	depth := 0
	for i := len(text) - 1; i >= 0; i-- {
		switch c := text[i]; {
		case c == '"':
			i = max(strings.LastIndex(text[:i], `"`), 0)
		case c == ')' || c == ']':
			depth++
		case c == '(' || c == '[':
			if depth == 0 {
				return i + 1
			}
			depth--
		case depth == 0 && !inPath(c):
			return i + 1
		default:
			// Part of the path, or inside brackets in it.
		}
	}
	return 0
}

// pathChars are those a path has outside brackets and quotes.
const pathChars = ".$?_abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func inPath(c byte) bool {
	return strings.IndexByte(pathChars, c) >= 0
}

// operatorAtEnd matches text ending in what a value follows: an operator,
// a comma, an opening bracket, or a keyword such as and or then.
var operatorAtEnd = regexp.MustCompile(`(^|[|,([{:;+\-*/%=<>!]|(^|[^\w$.])(and|or|if|then|elif|else|try))\s*$`)

// eachElement matches text ending in a function that runs its argument on
// each element of its input.
var eachElement = regexp.MustCompile(`(^|[^\w$.])(map|map_values|sort_by|group_by|unique_by|min_by|max_by|any|all)\s*\(\s*$`)

// startsValue reports whether a value starts after before.
func startsValue(before string) bool {
	return operatorAtEnd.MatchString(before)
}

// completeKeys looks up the keys that can complete query in values. A query
// it can't complete gets no completions.
func completeKeys(query string, values *inputValues) tea.Cmd {
	k, ok := findKey(query)
	if !ok {
		return nil
	}
	return func() tea.Msg {
		return completionMsg{query, k.completions(query, keysAt(k.path, values.get()))}
	}
}

// completions are query with each key in keys that completes the key being
// written in its place, closed. Keys that can't be written as the key is,
// after a dot or in quotes without escapes, are left out.
func (k keyInQuery) completions(query string, keys []string) []string {
	prefix := query[:len(query)-len(k.start)]
	var out []string
	for _, key := range keys {
		if k.completedBy(key) {
			out = append(out, prefix+key+k.end)
		}
	}
	return out
}

// completedBy reports whether key completes the key being written, and can
// be written as it is.
func (k keyInQuery) completedBy(key string) bool {
	fits := identifier
	if k.end != "" {
		fits = plain
	}
	return strings.HasPrefix(key, k.start) && key+k.end != k.start && fits.MatchString(key)
}

// decodeValues decodes the first n JSON values in data, as many as it can.
func decodeValues(data []byte, n int) []any {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var values []any
	for len(values) < n {
		var v any
		if d.Decode(&v) != nil {
			break
		}
		values = append(values, v)
	}
	return values
}

// keysAt returns the keys of the objects path gives for values, sorted.
func keysAt(path string, values []any) []string {
	query, err := gojq.Parse(path)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), completionTimeout)
	defer cancel()
	seen := map[string]bool{}
	outputs := 0
	for _, v := range values {
		outputs = addKeys(seen, query.RunWithContext(ctx, v), outputs)
	}
	return slices.Sorted(maps.Keys(seen))
}

// addKeys adds the keys of the objects iter gives to seen, until there have
// been completionOutputs outputs, counting from outputs, and returns the count.
func addKeys(seen map[string]bool, iter gojq.Iter, outputs int) int {
	for out, ok := iter.Next(); ok && outputs < completionOutputs; out, ok = iter.Next() {
		outputs++
		if obj, isObject := out.(map[string]any); isObject {
			for k := range obj {
				seen[k] = true
			}
		}
	}
	return outputs
}
