package utils

import (
	"strings"
	"testing"
)

func TestIndentUnit(t *testing.T) {
	tests := []struct {
		name   string
		spaces int
		want   string
	}{
		{name: "two spaces", spaces: 2, want: "  "},
		{name: "four spaces", spaces: 4, want: "    "},
		{name: "one space", spaces: 1, want: " "},
		{name: "zero falls back to default", spaces: 0, want: "    "},
		{name: "negative falls back to default", spaces: -3, want: "    "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := indentUnit(tt.spaces); got != tt.want {
				t.Errorf("indentUnit(%d) = %q, want %q", tt.spaces, got, tt.want)
			}
		})
	}
}

func TestIndent(t *testing.T) {
	tests := []struct {
		input       string
		isJSONLines bool
		indent      int
		want        string
	}{
		{`{"a":{"b":1}}`, false, 2, "{\n  \"a\": {\n    \"b\": 1\n  }\n}"},
		{`{"a":{"b":1}}`, false, 4, "{\n    \"a\": {\n        \"b\": 1\n    }\n}"},
		{"not json", false, 2, "not json"},
		{"{\"a\":1}\n[1]\r\n", true, 2, "{\n  \"a\": 1\n}\n[\n  1\n]\n"},
	}
	for _, tt := range tests {
		if got := Indent([]byte(tt.input), tt.isJSONLines, tt.indent); got != tt.want {
			t.Errorf("Indent(%q, %v, %d) = %q, want %q", tt.input, tt.isJSONLines, tt.indent, got, tt.want)
		}
	}
}

func TestJSONInLine(t *testing.T) {
	tests := []struct{ line, want string }{
		{`{"a":1}`, `{"a":1}`},
		{`2026-12-14T12:00:00.123456789Z {"a":1}`, `{"a":1}`},
		{`[pod/web-1/app] {"a":1}`, `{"a":1}`},
		{`[pod/web-1/app] 2026-12-14T12:00:00+01:00 {"a":1}`, `{"a":1}`},
		{`app-1  | {"a":1}`, `{"a":1}`},
		{`app-1  | 2026-12-14T12:00:00Z {"a":1}`, `{"a":1}`},
		{`starting server`, ``},
		{`[pod/web-1/app] plain text`, ``},
		{`[pod/web-1/app] [1,2]`, ``},
		{`Loaded plugins: []`, ``},
		{`retrying request [3]`, ``},
		{`state: {}`, ``},
		{`level=info msg={"a":1}`, ``},
		{`[2026-12-14 12:00:01] production.INFO: User logged in {"user":1} []`, ``},
		{"ts\tERROR\tmain.go:10\tfailed\t{\"a\":1}", ``},
	}
	for _, tt := range tests {
		got, ok := JSONInLine([]byte(tt.line))
		if string(got) != tt.want || ok != (tt.want != "") {
			t.Errorf("JSONInLine(%q) = %q, %v; want %q", tt.line, got, ok, tt.want)
		}
	}
}

func BenchmarkJSONInLineWorstCase(b *testing.B) {
	line := []byte(strings.Repeat("[", 256) + strings.Repeat("1,", 500_000))
	for b.Loop() {
		JSONInLine(line)
	}
}
