package jqplayground

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/bubbles/state"
)

func (b Bubble) View() tea.View {
	v := tea.NewView(b.render())
	v.AltScreen = true
	// Cursors hide while the terminal isn't focused.
	v.ReportFocus = true
	if b.mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (b Bubble) render() string {
	var inputoutput []string

	if b.showInputPanel {
		inputoutput = []string{b.inputdata.View()}
		if b.width%2 != 0 {
			inputoutput = append(inputoutput, " ")
		}
		inputoutput = append(inputoutput, b.output.View())
	} else {
		inputoutput = []string{b.output.View()}
	}

	if b.state == state.History {
		// The search takes the query box's place; the query is kept for esc.
		return lipgloss.JoinVertical(
			lipgloss.Left,
			b.historysearch.View(),
			lipgloss.JoinHorizontal(lipgloss.Top, inputoutput...),
			b.statusbar.View(),
			b.help.View())
	}

	if b.state == state.Save {
		return lipgloss.JoinVertical(
			lipgloss.Left,
			b.queryinput.View(),
			lipgloss.JoinHorizontal(lipgloss.Top, inputoutput...),
			b.fileselector.View(),
			b.statusbar.View(),
			b.help.View())
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		b.queryinput.View(),
		lipgloss.JoinHorizontal(lipgloss.Top, inputoutput...),
		b.statusbar.View(),
		b.help.View())
}
