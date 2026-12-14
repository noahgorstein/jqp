package utils

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/charmbracelet/x/ansi"
)

func TestAppendSharesText(t *testing.T) {
	text := strings.Repeat("{\"a\": 1}\n", 10)
	start := uintptr(unsafe.Pointer(unsafe.StringData(text)))
	var l Lines
	l.Append(text, 80)
	for _, line := range l.Text {
		p := uintptr(unsafe.Pointer(unsafe.StringData(line)))
		if p < start || p >= start+uintptr(len(text)) {
			t.Fatal("want lines that aren't wrapped to share text's memory")
		}
	}
}

func TestWrappedStringColoredAsString(t *testing.T) {
	var l Lines
	l.Append(`"msg": "one two three \"four\" five six seven", "n": 1`, 12)
	h := NewHighlighter(nil)
	str := h.Line(`"x"`, outsideString)
	strColor := str[:strings.Index(str, `"`)]
	if l.Len() < 3 {
		t.Fatalf("lines %q; want the string wrapped", l.Text)
	}
	for i := 1; i < l.Len()-1; i++ {
		if colored := l.Color(i, h); !strings.HasPrefix(colored, strColor) || ansi.Strip(colored) != l.Text[i] {
			t.Errorf("line %d %q colored %q: want it colored as the string it is inside", i, l.Text[i], colored)
		}
	}
}
