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

// Line colors a line of indented JSON that starts in state st.
func (h Highlighter) Line(line string, st StringState) string {
	var b strings.Builder
	i := 0
	if st != outsideString {
		i = len(line) - len(stringRest(line, st))
		h.write(&b, stringType(line[i:]), line[:i])
	}
	for i < len(line) {
		n, typ := jsonToken(line, i)
		h.write(&b, typ, line[i:i+n])
		i += n
	}
	return b.String()
}

func (h Highlighter) write(b *strings.Builder, typ chroma.TokenType, s string) {
	codes := h.codes[typ]
	b.WriteString(codes[0])
	b.WriteString(s)
	b.WriteString(codes[1])
}

// StringState is where a line of JSON starts: outside a string, inside one,
// or inside one just after a backslash. Only a line wrapped from a longer
// one starts inside a string.
type StringState uint8

const (
	outsideString StringState = iota
	inString
	afterBackslash
)

// next returns the state after s, for s starting in state st.
func (st StringState) next(s string) StringState {
	for i := range len(s) {
		st = st.step(s[i])
	}
	return st
}

// step returns the state after byte c.
func (st StringState) step(c byte) StringState {
	switch st {
	case afterBackslash:
		return inString
	case inString:
		return stringStep(c)
	default:
	}
	if c == '"' {
		return inString
	}
	return outsideString
}

func stringStep(c byte) StringState {
	switch c {
	case '"':
		return outsideString
	case '\\':
		return afterBackslash
	default:
		return inString
	}
}
