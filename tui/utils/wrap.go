package utils

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Lines is indented JSON wrapped to a panel's width, with the state each
// line starts in, so each line can be colored on its own as it is shown.
type Lines struct {
	Text   []string
	states []StringState
}

// Append wraps text to width and adds its lines, so a panel that grows only
// wraps the text that is new. Only lines wider than width are wrapped;
// measuring the rest is much cheaper.
func (l *Lines) Append(text string, width int) {
	text = strings.TrimSuffix(text, "\n")
	// The replacer always copies, so only use it when needed: lines that
	// aren't wrapped then share text's memory.
	if strings.ContainsAny(text, "\r\t") {
		text = strings.NewReplacer("\r\n", "\n", "\t", "    ").Replace(text)
	}
	for line := range strings.SplitSeq(text, "\n") {
		if width > 0 && ansi.StringWidth(line) > width {
			l.addWrapped(line, width)
		} else {
			l.add(line, outsideString)
		}
	}
}

// addWrapped adds a line too wide for width as the lines it wraps to,
// noting which start inside a string.
func (l *Lines) addWrapped(line string, width int) {
	st := outsideString
	for piece := range strings.SplitSeq(lipgloss.Wrap(line, width, ""), "\n") {
		l.add(piece, st)
		st = st.next(piece)
	}
}

func (l *Lines) add(line string, st StringState) {
	l.Text = append(l.Text, line)
	l.states = append(l.states, st)
}

// Drop removes the first n lines.
func (l *Lines) Drop(n int) {
	l.Text, l.states = l.Text[n:], l.states[n:]
}

// Len returns the number of lines.
func (l Lines) Len() int {
	return len(l.Text)
}

// Color returns line i colored by h.
func (l Lines) Color(i int, h Highlighter) string {
	return h.Line(l.Text[i], l.states[i])
}

// View renders v, which shows these lines, coloring only the lines on
// screen.
func (l Lines) View(v viewport.Model, h Highlighter) string {
	v.StyleLineFunc = func(i int) lipgloss.Style {
		return lipgloss.NewStyle().Transform(func(s string) string {
			if i >= len(l.states) {
				return s
			}
			return h.Line(s, l.states[i])
		})
	}
	return v.View()
}
