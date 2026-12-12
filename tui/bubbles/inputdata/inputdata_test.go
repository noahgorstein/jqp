package inputdata

import (
	"testing"

	"github.com/noahgorstein/jqp/tui/theme"
)

func TestAppendInputJSON(t *testing.T) {
	jqtheme, _ := theme.GetTheme("", nil)
	b, err := New([]byte(`{"a":1}`), "test.json", jqtheme, 4)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	b.AppendInputJSON([]byte(`{"b":2}`))
	b.AppendInputJSON([]byte("\n"))

	want := []byte(`{"a":1}{"b":2}` + "\n")
	if got := b.GetInputJSON(); string(got) != string(want) {
		t.Errorf("GetInputJSON() = %q, want %q", got, want)
	}
}
