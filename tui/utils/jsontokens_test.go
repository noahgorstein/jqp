package utils

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// TestJSONTokensMatchChroma checks the fast tokenizer colors JSON exactly as
// chroma's JSON lexer does.
func TestJSONTokensMatchChroma(t *testing.T) {
	inputs := []string{
		`{"a":1,"b":-2.5e+10,"c":[true,false,null,{}],"d":[],"e":0.5,"f":1E3}`,
		`{"k\"ey":"v\\","u":"é ✓ \u00e9","nested":{"x":[1,[2,[3]]],"s":"a:b"},"n":-0}`,
		`["a",1,"b:",{"c" : "d"}]`, `"just a string"`, `42`, `null`, `[]`, `{}`,
	}
	style := styles.Get("monokai")
	for _, in := range inputs {
		var indented bytes.Buffer
		if err := json.Indent(&indented, []byte(in), "", "  "); err != nil {
			t.Fatal(err)
		}
		src := indented.String()
		it, err := chroma.Coalesce(lexers.Get("json")).Tokenise(nil, src)
		if err != nil {
			t.Fatal(err)
		}
		var want, got bytes.Buffer
		_ = formatters.TTY16m.Format(&want, style, it)
		_ = formatters.TTY16m.Format(&got, style, jsonTokens(src))
		if got.String() != want.String() {
			t.Errorf("%s:\n got %q\nwant %q", in, got.String(), want.String())
		}
	}
}
