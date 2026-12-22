package jqplayground

import (
	"context"
	"fmt"
	"image/color"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/bubbles/inputdata"
	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/utils"
)

func (b Bubble) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	prevState := b.state
	b.handleMessage(msg, &cmds)
	b.updateState(prevState, &cmds)
	b.updateComponents(msg, &cmds)
	b.help.SetCompletionShown(b.queryinput.CompletionShown())

	return b, tea.Batch(cmds...)
}

func totalHeight(bubbles ...interface{ View() string }) int {
	var height int
	for _, bubble := range bubbles {
		height += lipgloss.Height(bubble.View())
	}
	return height
}

// wheelTarget is the component a message goes to: the focused one, but for
// the wheel the panel under the pointer. The history search sits over the
// panels, so it keeps the wheel.
func (b Bubble) wheelTarget(msg tea.Msg) (state.State, bool) {
	if wheel, isWheel := msg.(tea.MouseWheelMsg); isWheel && b.state != state.History {
		return b.panelAt(wheel.Mouse())
	}
	return b.state, true
}

// historyHeight is the most rows the history search's list of queries
// takes under the search, which is in the query box's place: 10 queries,
// with borders.
const historyHeight = 12

func (b *Bubble) resizeBubbles() {
	b.queryinput.SetWidth(b.width)
	b.statusbar.SetSize(b.width)
	b.help.SetWidth(b.width)
	height := b.height
	if b.state == state.History {
		// The search sits over shortened panels, as fzf --height does.
		list := min(historyHeight, (b.height-totalHeight(b.help, b.queryinput, b.statusbar))/2)
		b.historysearch.SetSize(b.width, list+lipgloss.Height(b.queryinput.View()))
		height -= list
	}
	if b.state == state.Save {
		b.fileselector.SetSize(b.width)
		height -= totalHeight(b.help, b.queryinput, b.statusbar, b.fileselector)
	} else {
		height -= totalHeight(b.help, b.queryinput, b.statusbar)
	}

	if b.showInputPanel {
		b.inputdata.SetSize(b.width/2, height)
		b.output.SetSize(b.width/2, height)
	} else {
		b.output.SetSize(b.width, height)
	}
}

//nolint:revive // don't see a more elegant way to reduce complexity here since types can't be keys in a map
func (b *Bubble) handleMessage(msg tea.Msg, cmds *[]tea.Cmd) {
	switch msg := msg.(type) {
	case inputMsg:
		b.handleInput(msg, cmds)
	case inputdata.ContentMsg:
		b.handleContent(msg, cmds)
	case tea.WindowSizeMsg:
		b.handleWindowSizeMsg(msg)
	case tea.KeyPressMsg:
		b.handleKeyMsg(msg, cmds)
	case tea.MouseClickMsg:
		b.handleClick(msg)
	case tea.MouseReleaseMsg:
		b.dragOn = false
	case tea.FocusMsg, tea.BlurMsg:
		b.focusCursors(msg, cmds)
	case queryResultMsg:
		b.handleQueryResultMsg(msg, cmds)
	case completionMsg:
		b.handleCompletion(msg)
	case runOnTypeMsg:
		b.handleRunOnType(msg, cmds)
	case writeToFileMsg:
		b.handleWriteToFileMsg(msg, cmds)
	case copyResultsToClipboardMsg:
		b.handleCopyResultsToClipboardMsg(cmds)
	case copyQueryToClipboardMsg:
		b.handleCopyQueryToClipboardMsg(cmds)
	case errorMsg:
		b.handleErrorMsg(msg, cmds)
	}
}

// handleQueryResultMsg shows the results of the latest query run. A new
// query that fails leaves the shown results, and the query that keeps them
// up to date, as they were. NDJSON lines the query fails on are counted in
// the output label; a new query also says why in the status bar.
func (b *Bubble) handleQueryResultMsg(msg queryResultMsg, cmds *[]tea.Cmd) {
	if msg.gen != b.gen {
		return
	}
	b.cancel = nil
	defer b.catchUp(cmds)
	if msg.err != nil {
		b.queryFailed(msg, cmds)
		return
	}
	b.query, b.queriedTo = msg.query, msg.to
	b.showResults(msg)
	// Results for new lines are added without moving focus or scrolling.
	if msg.from > 0 {
		return
	}
	b.scrollNewResults()
	b.endRun(msg.lineErr, cmds)
}

// endRun says a query run with enter ran, and goes back to the query box.
// A run made as the query is typed, says only why it failed, and
// leaves focus where it is.
func (b *Bubble) endRun(lineErr error, cmds *[]tea.Cmd) {
	if b.state == state.Running || b.failed > 0 {
		*cmds = append(*cmds, b.queryStatus(lineErr))
	} else {
		b.statusbar.ClearQueryFailure()
	}
	if b.state == state.Running {
		b.state = state.Query
	}
}

// showResults replaces the results with a new query's, or adds results for
// new lines, then drops those for input no longer kept.
func (b *Bubble) showResults(msg queryResultMsg) {
	if msg.from == 0 {
		b.results, b.resultChunks, b.failed = nil, nil, 0
		b.output.Clear()
	}
	b.addResults(msg.parts)
	b.dropOldResults()
}

// addResults adds results after the ones shown, one output chunk per part.
func (b *Bubble) addResults(parts []resultPart) {
	indented := make([]string, len(parts))
	for i, p := range parts {
		b.results = append(b.results, p.raw...)
		b.resultChunks = append(b.resultChunks, resultChunk{p.to, len(p.raw), p.failed})
		b.failed += p.failed
		indented[i] = p.indented
	}
	b.output.AppendContent(indented...)
	b.output.SetFailed(b.failed)
}

// queryFailed says why a query failed, leaving the results shown as they were.
func (b *Bubble) queryFailed(msg queryResultMsg, cmds *[]tea.Cmd) {
	if msg.from > 0 {
		b.queriedTo = msg.to
	}
	if b.state == state.Running {
		b.state = state.Query
	}
	*cmds = append(*cmds, b.statusbar.NewQueryFailure(msg.err.Error()))
}

// queryStatus says a new query ran, or why it failed on the lines kept.
func (b *Bubble) queryStatus(lineErr error) tea.Cmd {
	if b.failed > 0 {
		return b.statusbar.NewQueryFailure(fmt.Sprintf("Query failed on %d lines, first: %v", b.failed, lineErr))
	}
	return b.statusbar.NewStatusMessage("Successfully executed query.", true)
}

func (b *Bubble) handleWriteToFileMsg(_ writeToFileMsg, cmds *[]tea.Cmd) {
	b.leaveSave()
	*cmds = append(*cmds, b.statusbar.NewStatusMessage(fmt.Sprintf("Successfully wrote results to file: %s", b.fileselector.GetInput()), true))
	b.fileselector.SetInput(b.workingDirectory)
}

// leaveSave goes back to the query box once results are saved, unless
// focus moved on while they were, such as to the history search.
func (b *Bubble) leaveSave() {
	if b.state == state.Save {
		b.state = state.Query
	}
}

func (b *Bubble) handleCopyResultsToClipboardMsg(cmds *[]tea.Cmd) {
	b.leaveSave()
	*cmds = append(*cmds, b.statusbar.NewStatusMessage("Successfully copied results to system clipboard.", true))
}

func (b *Bubble) handleCopyQueryToClipboardMsg(cmds *[]tea.Cmd) {
	*cmds = append(*cmds, b.statusbar.NewStatusMessage("Successfully copied query to system clipboard.", true))
}

func (b *Bubble) handleErrorMsg(msg errorMsg, cmds *[]tea.Cmd) {
	if b.state == state.Running {
		b.state = state.Query
	}
	*cmds = append(*cmds, b.statusbar.NewStatusMessage(msg.error.Error(), false))
}

func (b *Bubble) handleWindowSizeMsg(msg tea.WindowSizeMsg) {
	b.width = msg.Width
	b.height = msg.Height
	b.resizeBubbles()
	// Re-wrap both panels for the new window dimensions
	b.inputdata.Reflow()
	b.output.Reflow()
}

// handleKeyMsg runs the action for keys bound for all of jqp, unless the
// query box, focused, takes the key.
func (b *Bubble) handleKeyMsg(msg tea.KeyPressMsg, cmds *[]tea.Cmd) {
	if b.state == state.Query && b.queryinput.Takes(msg) {
		return
	}
	k := b.keys
	for _, a := range []struct {
		keys key.Binding
		run  func()
	}{
		{k.Quit, func() { b.handleCtrlC(cmds) }},
		{k.NextSection, b.handleTab},
		{k.PrevSection, b.handleShiftTab},
		{k.Back, b.handleEsc},
		{k.Submit, func() { b.handleEnter(cmds) }},
		{k.SaveOutput, b.handleCtrlS},
		{k.CopyQuery, func() { b.handleCtrlY(cmds) }},
		{k.ToggleInput, b.handleCtrlT},
		{k.ToggleWrap, b.handleCtrlO},
		{k.SearchHistory, func() { b.handleCtrlR(cmds) }},
		{k.ToggleRunOnType, func() { b.toggleRunOnType(cmds) }},
	} {
		if key.Matches(msg, a.keys) {
			a.run()
			return
		}
	}
}

func (b *Bubble) handleInvalidInput(cmds *[]tea.Cmd, message string) {
	b.ExitMessage = message
	*cmds = append(*cmds, tea.Quit)
}

func (b *Bubble) handleCtrlC(cmds *[]tea.Cmd) {
	if b.state != state.Running {
		*cmds = append(*cmds, tea.Quit)
	}
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
		b.gen++
		// The canceled query never ran, so a run on type may run it.
		b.lastRun = ""
		// The canceled query may have replaced a run for new lines.
		b.catchUp(cmds)
	}
	b.state = state.Query
}

//nolint:revive // switch statement complexity is acceptable here
func (b *Bubble) handleTab() {
	if b.state != state.Save {
		if b.showInputPanel {
			switch b.state {
			case state.Query:
				b.state = state.Input
			case state.Input:
				b.state = state.Output
			case state.Output:
				b.state = state.Query
			default:
				// No state change for unknown states
			}
		} else {
			// When input panel is hidden, only toggle between Query and Output
			switch b.state {
			case state.Query:
				b.state = state.Output
			case state.Output:
				b.state = state.Query
			case state.Input:
				// If somehow we're in Input state with panel hidden, go to Output
				b.state = state.Output
			default:
				// No state change for unknown states
			}
		}
	}
}

//nolint:revive // switch statement complexity is acceptable here
func (b *Bubble) handleShiftTab() {
	if b.state != state.Save {
		if b.showInputPanel {
			switch b.state {
			case state.Query:
				b.state = state.Output
			case state.Input:
				b.state = state.Query
			case state.Output:
				b.state = state.Input
			default:
				// No state change for unknown states
			}
		} else {
			// When input panel is hidden, only toggle between Query and Output
			switch b.state {
			case state.Query:
				b.state = state.Output
			case state.Output:
				b.state = state.Query
			case state.Input:
				// If somehow we're in Input state with panel hidden, go to Query
				b.state = state.Query
			default:
				// No state change for unknown states
			}
		}
	}
}

func (b *Bubble) handleEsc() {
	if b.state == state.Save || b.state == state.History {
		b.state = state.Query
	}
}

// scrollNewResults shows the end of a new query's results while input is
// still streaming, and the start otherwise.
func (b *Bubble) scrollNewResults() {
	if b.live && !b.inputDone {
		b.output.Follow()
		return
	}
	b.output.ScrollToTop()
}

func (b *Bubble) executeQuery(cmds *[]tea.Cmd) {
	query := b.queryinput.GetInputValue()
	b.queryinput.RotateHistory()
	// A run on type still pending for this query would only run it again.
	b.lastRun = query
	b.state = state.Running
	b.runQuery(cmds, query, 0)
}

// dropOldResults drops results whose input lines were all dropped.
func (b *Bubble) dropOldResults() {
	for len(b.resultChunks) > 0 && b.resultChunks[0].to <= b.inputdata.Base() {
		b.results = b.results[b.resultChunks[0].raw:]
		b.failed -= b.resultChunks[0].failed
		b.resultChunks = b.resultChunks[1:]
		b.output.DropFirst()
	}
	b.output.SetFailed(b.failed)
}

// catchUp runs the shown results' query on NDJSON lines read since they were
// made. While a query runs it waits: that query's result calls it again.
func (b *Bubble) catchUp(cmds *[]tea.Cmd) {
	if b.cancel == nil && b.query != "" && b.isJSONLines && b.queriedTo < b.inputdata.QueryEnd() {
		b.runQuery(cmds, b.query, b.queriedTo)
	}
}

// runQuery cancels any query still running, so an older result can't
// replace a newer one, and starts query on the input from byte offset from
// on. NDJSON lines are queried one by one, so results for new
// lines can be added to the ones already shown.
func (b *Bubble) runQuery(cmds *[]tea.Cmd, query string, from int) {
	if b.cancel != nil {
		b.cancel()
	}
	b.gen++
	var ctx context.Context
	ctx, b.cancel = context.WithCancel(context.Background())
	*cmds = append(*cmds, b.executeQueryCommand(ctx, query, from))
}

func (b *Bubble) handleEnter(cmds *[]tea.Cmd) {
	if b.state == state.Save {
		*cmds = append(*cmds, b.saveOutput())
	}
	if b.state == state.Query {
		b.executeQuery(cmds)
	}
	if query, ok := b.historysearch.Selected(); ok && b.state == state.History {
		// The query picked is put in the query box, to edit or run.
		b.queryinput.SetQuery(query)
		b.state = state.Query
		b.scheduleRunOnType(cmds)
	}
}

// completeQuery looks up the keys that complete the query being written.
func (b *Bubble) completeQuery(cmds *[]tea.Cmd) {
	if b.keyValues == nil {
		data, base := b.inputdata.GetInputJSON(), b.inputdata.Base()
		b.keyValues = &inputValues{data: data[:b.inputdata.QueryEnd()-base]}
	}
	cmd := completeKeys(b.queryinput.GetInputValue(), b.keyValues)
	if cmd == nil {
		b.queryinput.SetCompletions(nil)
	}
	*cmds = append(*cmds, cmd)
}

// handleCompletion shows completions for the query, if it is still the one
// being written.
func (b *Bubble) handleCompletion(msg completionMsg) {
	if msg.query == b.queryinput.GetInputValue() {
		b.queryinput.SetCompletions(msg.completions)
	}
}

// handleCtrlR searches the queries run before, from the query box.
func (b *Bubble) handleCtrlR(cmds *[]tea.Cmd) {
	if b.state == state.Query {
		b.state = state.History
		*cmds = append(*cmds, b.historysearch.Open(b.queryinput.History()))
	}
}

func (b *Bubble) handleCtrlS() {
	b.state = state.Save
}

func (b *Bubble) handleCtrlY(cmds *[]tea.Cmd) {
	if b.state != state.Save {
		*cmds = append(*cmds, b.copyQueryToClipboard())
	}
}

func (b *Bubble) handleCtrlT() {
	b.showInputPanel = !b.showInputPanel
	// If we're hiding the input panel while in Input state, switch to Query state
	if !b.showInputPanel && b.state == state.Input {
		b.state = state.Query
	}
	b.help.SetInputPanelVisibility(b.showInputPanel)
	b.resizeBubbles()
	// Re-wrap both panels for the new panel width
	b.inputdata.Reflow()
	b.output.Reflow()
}

// SetWrap sets whether long lines wrap, which ctrl+o toggles.
func (b *Bubble) SetWrap(on bool) {
	if on == b.noWrap {
		b.handleCtrlO()
	}
}

// handleCtrlO switches both panels between wrapping long lines and cutting
// them at the panel's edge, to be scrolled sideways.
func (b *Bubble) handleCtrlO() {
	b.noWrap = !b.noWrap
	b.inputdata.SetWrap(!b.noWrap)
	b.output.SetWrap(!b.noWrap)
	b.help.SetWrap(!b.noWrap)
}

// focusCursors hides the cursors of the query box and the save prompt
// while the terminal isn't focused, so they don't blink as if they were the
// place to type, and shows them again on focus. Only the active section
// gets messages, so the others get this one here.
func (b *Bubble) focusCursors(msg tea.Msg, cmds *[]tea.Cmd) {
	var cmd tea.Cmd
	if b.state != state.Query {
		b.queryinput, cmd = b.queryinput.Update(msg)
		*cmds = append(*cmds, cmd)
	}
	if b.state != state.Save {
		b.fileselector, cmd = b.fileselector.Update(msg)
		*cmds = append(*cmds, cmd)
	}
}

func (b *Bubble) updateState(prevState state.State, cmds *[]tea.Cmd) {
	if b.state != prevState {
		b.updateActiveComponent(cmds)
		b.help.SetState(b.state)

		// Help menu may overflow when we switch sections
		// so we need resize when active section changed.
		// We also need to resize when file selector (dis)appears.
		b.resizeBubbles()
	}
}

//nolint:revive // switch statement complexity is acceptable here
func (b *Bubble) updateActiveComponent(cmds *[]tea.Cmd) {
	switch b.state {
	case state.Query:
		b.setComponentBorderColors(b.theme.Primary, b.theme.Inactive, b.theme.Inactive)
		*cmds = append(*cmds, textinput.Blink)
	case state.Input:
		b.setComponentBorderColors(b.theme.Inactive, b.theme.Primary, b.theme.Inactive)
	case state.Output:
		b.setComponentBorderColors(b.theme.Inactive, b.theme.Inactive, b.theme.Primary)
	case state.Save, state.History:
		b.setComponentBorderColors(b.theme.Inactive, b.theme.Inactive, b.theme.Inactive)
	default:
		// No component border changes for unknown states
	}
}

func (b *Bubble) setComponentBorderColors(query, input, output color.Color) {
	b.queryinput.SetBorderColor(query)
	b.inputdata.SetBorderColor(input)
	b.output.SetBorderColor(output)
}

func (b *Bubble) updateComponents(msg tea.Msg, cmds *[]tea.Cmd) {
	var cmd tea.Cmd
	dispatch := map[state.State]func(msg tea.Msg, cmds *[]tea.Cmd){
		state.Query: func(msg tea.Msg, cmds *[]tea.Cmd) {
			before := b.queryinput.GetInputValue()
			b.queryinput, cmd = b.queryinput.Update(msg)
			*cmds = append(*cmds, cmd)
			if b.queryinput.GetInputValue() != before {
				b.queryChanged(cmds)
			}

		},
		state.Input: func(msg tea.Msg, cmds *[]tea.Cmd) {
			b.inputdata, cmd = b.inputdata.Update(msg)
			*cmds = append(*cmds, cmd)
		},
		state.Output: func(msg tea.Msg, cmds *[]tea.Cmd) {
			b.output, cmd = b.output.Update(msg)
			*cmds = append(*cmds, cmd)
		},
		state.Save: func(msg tea.Msg, cmds *[]tea.Cmd) {
			b.fileselector, cmd = b.fileselector.Update(msg)
			*cmds = append(*cmds, cmd)
		},
		state.History: func(msg tea.Msg, cmds *[]tea.Cmd) {
			b.historysearch, cmd = b.historysearch.Update(msg)
			*cmds = append(*cmds, cmd)
		},
		state.Loading: func(msg tea.Msg, cmds *[]tea.Cmd) {
			b.inputdata, cmd = b.inputdata.Update(msg)
			*cmds = append(*cmds, cmd)
		},
	}

	target, ok := b.wheelTarget(msg)
	// A scrollbar drag goes to the panel being dragged.
	if drag, isDrag := b.scrollbarMsg(msg); isDrag {
		msg, target = drag, b.dragging
	}
	if updateFunc, found := dispatch[target]; ok && found {
		updateFunc(msg, cmds)
	}

	b.statusbar, cmd = b.statusbar.Update(msg)
	*cmds = append(*cmds, cmd)

	b.help, cmd = b.help.Update(msg)
	*cmds = append(*cmds, cmd)

}

// panelAt returns the panel drawn at the mouse position, measured from the
// rendered components so it stays in step with the layout in render.
func (b Bubble) panelAt(m tea.Mouse) (state.State, bool) {
	queryHeight := lipgloss.Height(b.queryinput.View())
	if m.Y < queryHeight {
		return state.Query, true
	}
	if m.Y >= queryHeight+lipgloss.Height(b.output.View()) {
		return state.Query, false
	}
	if m.X < b.inputPanelWidth() {
		return state.Input, true
	}
	return state.Output, true
}

func (b Bubble) inputPanelWidth() int {
	if !b.showInputPanel {
		return 0
	}
	return lipgloss.Width(b.inputdata.View())
}

// clickable lists the states in which a click may move focus.
var clickable = map[state.State]bool{state.Query: true, state.Input: true, state.Output: true}

// handleClick focuses the panel under a left click, like tab does, and
// starts a scrollbar drag on a click on the panel's right border, or a
// sideways one on its bottom border.
func (b *Bubble) handleClick(msg tea.MouseClickMsg) {
	b.dragOn = false
	if msg.Button != tea.MouseLeft || !clickable[b.state] {
		return
	}
	if panel, ok := b.panelAt(msg.Mouse()); ok {
		b.state = panel
		b.dragging, b.sideways = panel, msg.Y == b.bottomBorderY()
		b.dragOn = panel != state.Query && b.onScrollbar(msg.Mouse())
	}
}

// onScrollbar reports whether m is on a border of the dragged panel that
// holds a scrollbar.
func (b Bubble) onScrollbar(m tea.Mouse) bool {
	return b.sideways || m.X == b.rightBorderX(b.dragging)
}

// bottomBorderY returns the row of the panels' bottom borders.
func (b Bubble) bottomBorderY() int {
	return lipgloss.Height(b.queryinput.View()) + lipgloss.Height(b.output.View()) - 1
}

// leftBorderX returns the column of the left border of panel.
func (b Bubble) leftBorderX(panel state.State) int {
	if panel == state.Input {
		return 0
	}
	return b.width - lipgloss.Width(b.output.View())
}

// rightBorderX returns the column of the right border of panel.
func (b Bubble) rightBorderX(panel state.State) int {
	if panel == state.Input {
		return b.inputPanelWidth() - 1
	}
	return b.width - 1
}

// scrollbarMsg turns a left click or drag, while a scrollbar is dragged,
// into the row of the dragged panel's scrollbar track it is on.
func (b Bubble) scrollbarMsg(msg tea.Msg) (utils.ScrollbarMsg, bool) {
	var m tea.Mouse
	click, press := msg.(tea.MouseClickMsg)
	motion, moved := msg.(tea.MouseMotionMsg)
	switch {
	case !b.dragOn:
		return utils.ScrollbarMsg{}, false
	case press:
		m = click.Mouse()
	case moved:
		m = motion.Mouse()
	default:
		return utils.ScrollbarMsg{}, false
	}
	return b.trackPos(m, press), m.Button == tea.MouseLeft
}

// trackPos returns where m is on the track of the dragged scrollbar.
func (b Bubble) trackPos(m tea.Mouse, press bool) utils.ScrollbarMsg {
	if b.sideways {
		left := b.leftBorderX(b.dragging)
		cols := b.rightBorderX(b.dragging) - left - 1
		return utils.ScrollbarMsg{Row: m.X - left - 1, Rows: cols, Press: press, Sideways: true}
	}
	top := lipgloss.Height(b.queryinput.View()) + 1
	rows := lipgloss.Height(b.output.View()) - 2
	return utils.ScrollbarMsg{Row: m.Y - top, Rows: rows, Press: press}
}
