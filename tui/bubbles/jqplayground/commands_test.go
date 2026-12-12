package jqplayground

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestReadStdinLineCmd(t *testing.T) {
	input := "line one\nline two\n"
	r := bufio.NewReader(strings.NewReader(input))

	next := func() tea.Msg {
		return readStdinLineCmd(r)()
	}

	got, ok := next().(stdinLineMsg)
	if !ok {
		t.Fatalf("expected stdinLineMsg, got %T", next())
	}
	if string(got.line) != "line one\n" {
		t.Errorf("first line = %q, want %q", got.line, "line one\n")
	}
	if got.err != nil {
		t.Errorf("first line err = %v, want nil", got.err)
	}

	got, ok = next().(stdinLineMsg)
	if !ok {
		t.Fatalf("expected stdinLineMsg, got %T", next())
	}
	if string(got.line) != "line two\n" {
		t.Errorf("second line = %q, want %q", got.line, "line two\n")
	}

	msg := next()
	if _, ok := msg.(stdinLineMsg); !ok {
		t.Fatalf("expected stdinLineMsg at EOF, got %T", msg)
	}
	// At EOF there is no trailing partial line.
	if len(msg.(stdinLineMsg).line) != 0 {
		t.Errorf("EOF line = %q, want empty", msg.(stdinLineMsg).line)
	}
	if !errors.Is(msg.(stdinLineMsg).err, io.EOF) {
		t.Errorf("EOF err = %v, want io.EOF", msg.(stdinLineMsg).err)
	}
}
