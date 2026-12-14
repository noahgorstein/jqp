package utils

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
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
// wraps the text that is new. Only lines wider than width are wrapped;
// measuring the rest is much cheaper.
func (l *Lines) Append(text string, width int, h Highlighter) {
	text = strings.TrimSuffix(text, "\n")
	// The replacer always copies, so only use it when needed: lines that
	// aren't wrapped then share text's memory.
	if strings.ContainsAny(text, "\r\t") {
		text = strings.NewReplacer("\r\n", "\n", "\t", "    ").Replace(text)
	}
	for line := range strings.SplitSeq(text, "\n") {
		if width > 0 && ansi.StringWidth(line) > width {
			l.addWrapped(h.Line(line), width)
		} else {
			l.add(line, false)
		}
	}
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

// View renders v, which shows these lines, coloring only the lines on
// screen.
func (l Lines) View(v viewport.Model, h Highlighter) string {
	v.StyleLineFunc = func(i int) lipgloss.Style {
		return lipgloss.NewStyle().Transform(func(s string) string {
			if i >= len(l.colored) || l.colored[i] {
				return s
			}
			return h.Line(s)
		})
	}
	return v.View()
}
