package queryinput

import (
	"charm.land/lipgloss/v2"
)

type Styles struct {
	containerStyle lipgloss.Style
}

func DefaultStyles() (s Styles) {
	s.containerStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
	return s
}
