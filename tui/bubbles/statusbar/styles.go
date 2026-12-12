package statusbar

import (
	"charm.land/lipgloss/v2"
)

type styles struct {
	containerStyle      lipgloss.Style
	errorMessageStyle   lipgloss.Style
	successMessageStyle lipgloss.Style
}

func defaultStyles() (s styles) {
	s.containerStyle = lipgloss.NewStyle().PaddingLeft(1)
	s.errorMessageStyle = lipgloss.NewStyle()
	s.successMessageStyle = lipgloss.NewStyle()

	return s
}
