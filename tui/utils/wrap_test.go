package utils

import (
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestAppendSharesText(t *testing.T) {
	text := strings.Repeat("{\"a\": 1}\n", 10)
	start := uintptr(unsafe.Pointer(unsafe.StringData(text)))
	var l Lines
	l.Append(text, 80, NewHighlighter(nil))
	for _, line := range l.Text {
		p := uintptr(unsafe.Pointer(unsafe.StringData(line)))
		if p < start || p >= start+uintptr(len(text)) {
			t.Fatal("want lines that aren't wrapped to share text's memory")
		}
	}
}

func TestWrappedTokensKeepTheirColor(t *testing.T) {
	h := NewHighlighter(nil)
	for _, tt := range []struct {
		line  string
		width int
		// like is a short line starting with a token of the same type.
		like string
	}{
		{`"one two three \"four\" five six seven"`, 12, `"x"`},
		{`"kubectl.kubernetes.io/last-applied-configuration": "{}"`, 20, `"k":`},
		{`12345678e10`, 8, `1.5`},
	} {
		checkWrappedColor(t, h, tt.line, tt.width, tt.like)
	}
}

func checkWrappedColor(t *testing.T, h Highlighter, line string, width int, like string) {
	t.Helper()
	var l Lines
	l.Append(line, width, h)
	if l.Len() < 2 {
		t.Fatalf("%q: lines %q; want it wrapped", line, l.Text)
	}
	want := colorOf(h.Line(like))
	for i := range l.Len() - 1 {
		if got := colorOf(l.Text[i]); got != want {
			t.Errorf("%q line %d %q starts in color %q; want %q, as in %q", line, i, l.Text[i], got, want, like)
		}
	}
}

// colorOf returns the colors s starts with, as sorted SGR parameters
// without repeats.
func colorOf(s string) string {
	var params []string
	for strings.HasPrefix(s, "\x1b[") {
		end := strings.IndexByte(s, 'm')
		params = append(params, strings.Split(s[2:end], ";")...)
		s = s[end+1:]
	}
	slices.Sort(params)
	return strings.Join(slices.Compact(params), ";")
}

func TestTooWide(t *testing.T) {
	for _, tt := range []struct {
		line  string
		width int
		want  bool
	}{
		{"abcdef", 6, false}, {"abcdefg", 6, true}, {"abcdefg", 0, false},
		{"日本語", 6, false}, {"日本語", 5, true}, {"\x1b[31mred\x1b[0m", 3, false},
	} {
		if got := tooWide(tt.line, tt.width); got != tt.want {
			t.Errorf("tooWide(%q, %d) = %v, want %v", tt.line, tt.width, got, tt.want)
		}
	}
}
