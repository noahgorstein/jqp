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
	// cont is set for lines that continue the line above, wrapped from it.
	cont []bool
}

// longLine is the length past which an unwrapped line is colored once, as
// it is added, rather than each time it is shown.
const longLine = 1000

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
		l.addLine(line, width, h)
	}
}

func (l *Lines) addLine(line string, width int, h Highlighter) {
	switch {
	case tooWide(line, width):
		l.addWrapped(h.Line(line), width)
	case width == 0 && len(line) > longLine:
		l.add(h.Line(line), true, false)
	default:
		l.add(line, false, false)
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
	cont := false
	for piece := range strings.SplitSeq(lipgloss.Wrap(colored, width, ""), "\n") {
		l.add(piece, true, cont)
		cont = true
	}
}

func (l *Lines) add(line string, colored, cont bool) {
	l.Text = append(l.Text, line)
	l.colored = append(l.colored, colored)
	l.cont = append(l.cont, cont)
}

// Drop removes the first n lines.
func (l *Lines) Drop(n int) {
	l.Text, l.colored, l.cont = l.Text[n:], l.colored[n:], l.cont[n:]
}

// source returns which line of the text, before wrapping, line i is from.
func (l Lines) source(i int) int {
	n := -1
	for _, cont := range l.cont[:min(i+1, len(l.cont))] {
		if !cont {
			n++
		}
	}
	return max(n, 0)
}

// wrapped returns the first line wrapped from line n of the text.
func (l Lines) wrapped(n int) int {
	for i, cont := range l.cont {
		if !cont {
			if n--; n < 0 {
				return i
			}
		}
	}
	return len(l.cont)
}

// Len returns the number of lines.
func (l Lines) Len() int {
	return len(l.Text)
}
