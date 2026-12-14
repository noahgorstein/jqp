package utils

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/styles"
)

// Highlighter colors indented JSON one line at a time, so a panel colors
// only the lines it shows.
type Highlighter struct {
	// codes holds the escape codes before and after each token type.
	codes map[chroma.TokenType][2]string
}

// NewHighlighter returns a Highlighter for style, or chroma's fallback
// style if style is nil.
func NewHighlighter(style *chroma.Style) Highlighter {
	if style == nil {
		style = styles.Fallback
	}
	f := formatters.Get(getTerminalColorSupport())
	if f == nil {
		f = formatters.Fallback
	}
	h := Highlighter{codes: map[chroma.TokenType][2]string{}}
	for _, typ := range []chroma.TokenType{
		chroma.Text, chroma.Punctuation, chroma.KeywordConstant, chroma.NameTag,
		chroma.LiteralStringDouble, chroma.LiteralNumberInteger, chroma.LiteralNumberFloat,
	} {
		var b strings.Builder
		_ = f.Format(&b, style, chroma.Literator(chroma.Token{Type: typ, Value: "\x00"}))
		before, after, _ := strings.Cut(b.String(), "\x00")
		h.codes[typ] = [2]string{before, after}
	}
	return h
}

// Line colors a line of indented JSON.
func (h Highlighter) Line(line string) string {
	var b strings.Builder
	it := jsonTokens(line)
	for tok := it(); tok != chroma.EOF; tok = it() {
		codes := h.codes[tok.Type]
		b.WriteString(codes[0])
		b.WriteString(tok.Value)
		b.WriteString(codes[1])
	}
	return b.String()
}
