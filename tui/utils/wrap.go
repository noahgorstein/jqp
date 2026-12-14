package utils

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// AppendWrapped wraps text to width and appends its lines to lines, so a
// panel that grows only wraps the text that is new. Only lines wider than
// width are wrapped; measuring the rest is much cheaper.
func AppendWrapped(lines []string, text string, width int) []string {
	text = strings.TrimSuffix(text, "\n")
	// The replacer always copies, so only use it when needed: lines that
	// aren't wrapped then share text's memory.
	if strings.ContainsAny(text, "\r\t") {
		text = strings.NewReplacer("\r\n", "\n", "\t", "    ").Replace(text)
	}
	for line := range strings.SplitSeq(text, "\n") {
		if width > 0 && ansi.StringWidth(line) > width {
			lines = append(lines, strings.Split(lipgloss.Wrap(line, width, ""), "\n")...)
		} else {
			lines = append(lines, line)
		}
	}
	return lines
}
