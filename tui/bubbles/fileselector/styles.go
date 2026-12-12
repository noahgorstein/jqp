package fileselector

import (
	"charm.land/lipgloss/v2"
)

type Styles struct {
	containerStyle  lipgloss.Style
	inputLabelStyle lipgloss.Style
	promptStyle     lipgloss.Style
}

func DefaultStyles() (s Styles) {
	s.containerStyle = lipgloss.NewStyle().Align(lipgloss.Left).PaddingLeft(1)
	s.inputLabelStyle = lipgloss.NewStyle().Bold(true)
	s.promptStyle = lipgloss.NewStyle().Bold(true)

	return s
}
