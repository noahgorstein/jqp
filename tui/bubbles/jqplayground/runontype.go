package jqplayground

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// typeDelay is how long the query must stay unchanged before it is run,
// so typing doesn't start a run for every key.
const typeDelay = 150 * time.Millisecond

// runOnTypeMsg runs query as typed, if it is still the one in the query box.
type runOnTypeMsg struct{ query string }

// SetRunOnType sets whether the query runs as it is typed.
func (b *Bubble) SetRunOnType(on bool) {
	b.runOnType = on
	b.help.SetRunOnType(on)
}

// toggleRunOnType switches between running the query as it is typed and on
// enter, running the query in the box when switched on.
func (b *Bubble) toggleRunOnType(cmds *[]tea.Cmd) {
	b.SetRunOnType(!b.runOnType)
	b.ranOnType = ""
	if b.runOnType {
		b.scheduleRunOnType(cmds)
		*cmds = append(*cmds, b.statusbar.NewStatusMessage("Running the query as you type.", true))
		return
	}
	*cmds = append(*cmds, b.statusbar.NewStatusMessage("Running the query on enter.", true))
}

// queryChanged looks up completions for the query in the box, and runs it
// once it stays unchanged, if the query runs as it is typed.
func (b *Bubble) queryChanged(cmds *[]tea.Cmd) {
	b.completeQuery(cmds)
	b.scheduleRunOnType(cmds)
}

func (b *Bubble) scheduleRunOnType(cmds *[]tea.Cmd) {
	if !b.runOnType {
		return
	}
	query := b.queryinput.GetInputValue()
	*cmds = append(*cmds, tea.Tick(typeDelay, func(time.Time) tea.Msg { return runOnTypeMsg{query} }))
}

// handleRunOnType runs the query in the box, unless it changed since msg was
// scheduled, is empty, or was the last one run. Runs as it is typed leave the
// history alone: only queries run with enter are kept.
func (b *Bubble) handleRunOnType(msg runOnTypeMsg, cmds *[]tea.Cmd) {
	if !b.runOnType || msg.query == "" || msg.query != b.queryinput.GetInputValue() || msg.query == b.ranOnType {
		return
	}
	b.ranOnType = msg.query
	b.runQuery(cmds, msg.query, 0)
}
