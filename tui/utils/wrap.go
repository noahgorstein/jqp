package utils

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Lines is indented JSON wrapped to a panel's width. Lines are colored as
// they are shown, except the few wrapped from a longer line, which are
// colored whole before wrapping so a key or number split across lines
// keeps its color.
type Lines struct {
	Text []string
	// colored is set for lines colored already.
	colored []bool
}

// Append wraps text to width and adds its lines, so a panel that grows only
// wraps the text that is new. Only lines wider than width are wrapped.
func (l *Lines) Append(text string, width int, h Highlighter) {
	text = strings.TrimSuffix(text, "\n")
	// The replacer always copies, so only use it when needed: lines that
	// aren't wrapped then share text's memory.
	if strings.ContainsAny(text, "\r\t") {
		text = strings.NewReplacer("\r\n", "\n", "\t", "    ").Replace(text)
	}
	for line := range strings.SplitSeq(text, "\n") {
		if tooWide(line, width) {
			l.addWrapped(h.Line(line), width)
		} else {
			l.add(line, false)
		}
	}
}

// tooWide reports whether line needs wrapping at width, where 0 means no
// wrapping. Measured by grapheme, as ansi.StringWidth does, a line is never
// wider than its length in bytes, so short lines need no measuring.
func tooWide(line string, width int) bool {
	return width > 0 && len(line) > width && ansi.StringWidth(line) > width
}

// addWrapped adds a colored line too wide for width as the lines it wraps
// to.
func (l *Lines) addWrapped(colored string, width int) {
	for piece := range strings.SplitSeq(lipgloss.Wrap(colored, width, ""), "\n") {
		l.add(piece, true)
	}
}

func (l *Lines) add(line string, colored bool) {
	l.Text = append(l.Text, line)
	l.colored = append(l.colored, colored)
}

// Drop removes the first n lines.
func (l *Lines) Drop(n int) {
	l.Text, l.colored = l.Text[n:], l.colored[n:]
}

// Len returns the number of lines.
func (l Lines) Len() int {
	return len(l.Text)
}
