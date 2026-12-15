package cmd

import (
	"bytes"
	"io"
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
