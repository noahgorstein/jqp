package cmd

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestFinish(t *testing.T) {
	for _, tt := range []struct {
		name, exitMessage string
		print, wantErr    bool
		want              string
	}{
		{"printed", "", true, false, "1\n2\n"},
		{"not printed", "", false, false, ""},
		{"failed", "bad input", true, true, ""},
	} {
		var out bytes.Buffer
		var w io.Writer
		if tt.print {
			w = &out
		}
		if err := finish(tt.exitMessage, []byte("1\n2\n"), w); (err != nil) != tt.wantErr || out.String() != tt.want {
			t.Errorf("%s: wrote %q, err %v; want %q, error %v", tt.name, out.String(), err, tt.want, tt.wantErr)
		}
	}
}

func TestHistoryFile(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	t.Setenv("JQP_HISTFILE", "/tmp/h")
	if got := historyFile(); got != "/tmp/h" {
		t.Errorf("JQP_HISTFILE set: %q", got)
	}
	t.Setenv("JQP_HISTFILE", "")
	if got := historyFile(); got != "" {
		t.Errorf("JQP_HISTFILE empty: %q; want no history file", got)
	}
	if err := os.Unsetenv("JQP_HISTFILE"); err != nil {
		t.Fatal(err)
	}
	if got := historyFile(); got != "/home/me/.jqp_history" {
		t.Errorf("JQP_HISTFILE unset: %q; want ~/.jqp_history", got)
	}
}
