package utils

import (
	"strings"
	"testing"
	"unsafe"
)

func TestAppendWrappedSharesText(t *testing.T) {
	text := strings.Repeat("{\"a\": 1}\n", 10)
	start := uintptr(unsafe.Pointer(unsafe.StringData(text)))
	for _, line := range AppendWrapped(nil, text, 80) {
		p := uintptr(unsafe.Pointer(unsafe.StringData(line)))
		if p < start || p >= start+uintptr(len(text)) {
			t.Fatal("want lines that aren't wrapped to share text's memory")
		}
	}
}
