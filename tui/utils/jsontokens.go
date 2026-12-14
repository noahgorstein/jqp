package utils

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
)

// jsonTokens splits valid JSON into the tokens chroma's JSON lexer would
// produce, without its regular expressions, which cost most of the time spent
// highlighting.
func jsonTokens(src string) chroma.Iterator {
	var tokens []chroma.Token
	for i := 0; i < len(src); {
		n, typ := jsonToken(src, i)
		if last := len(tokens) - 1; last >= 0 && tokens[last].Type == typ {
			tokens[last].Value += src[i : i+n]
		} else {
			tokens = append(tokens, chroma.Token{Type: typ, Value: src[i : i+n]})
		}
		i += n
	}
	return chroma.Literator(tokens...)
}

// jsonToken returns the length and type of the token at src[i].
func jsonToken(src string, i int) (int, chroma.TokenType) {
	if src[i] == '"' {
		return stringToken(src, i)
	}
	if n := spanOf(src[i:], " \t\r\n"); n > 0 {
		return n, chroma.Text
	}
	if n := spanOf(src[i:], "truefalsn"); n > 0 {
		return n, chroma.KeywordConstant
	}
	if n := spanOf(src[i:], "-+.eE0123456789"); n > 0 {
		return n, numberType(src[i : i+n])
	}
	return 1, chroma.Punctuation
}

// stringToken returns the length of the string at src[i], and whether it is
// an object key.
func stringToken(src string, i int) (int, chroma.TokenType) {
	n := stringEnd(src, i) - i
	if strings.HasPrefix(strings.TrimLeft(src[i+n:], " \t\r\n"), ":") {
		return n, chroma.NameTag
	}
	return n, chroma.LiteralStringDouble
}

func numberType(number string) chroma.TokenType {
	if strings.ContainsAny(number, ".eE") {
		return chroma.LiteralNumberFloat
	}
	return chroma.LiteralNumberInteger
}

// spanOf returns how many bytes at the start of s are in chars.
func spanOf(s, chars string) int {
	return len(s) - len(strings.TrimLeft(s, chars))
}

// stringEnd returns the index just past the JSON string starting at src[i].
func stringEnd(src string, i int) int {
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '"':
			return j + 1
		default:
		}
	}
	return len(src)
}
