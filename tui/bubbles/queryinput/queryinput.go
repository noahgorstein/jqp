package queryinput

import (
	"container/list"
	"image/color"
	"os"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
)

type Bubble struct {
	Styles    Styles
	textinput textinput.Model

	history       *list.List
	historyMaxLen int
	// historySelected is the query shown from history, or nil while
	// browsing hasn't started.
	historySelected *list.Element
	// historyFile keeps queries between runs, if set.
	historyFile string
	// completions complete the query, and show while the cursor is at its end.
	completions []string
	keys        keys.Map
}

func New(jqtheme theme.Theme) Bubble {
	s := DefaultStyles()
	s.containerStyle.BorderForeground(jqtheme.Primary)
	ti := textinput.New()
	ti.Focus()
	ts := ti.Styles()
	ts.Cursor.Color = nil // reverse video in the terminal's own colors, as in v1
	ti.SetStyles(ts)
	ti.Prompt = lipgloss.NewStyle().Bold(true).Foreground(jqtheme.Secondary).Render("jq > ")
	// A completion shows after the query, faint; its keys are the query
	// box's own, set by SetKeys.
	ti.ShowSuggestions = true
	ti.KeyMap.AcceptSuggestion = key.NewBinding(key.WithDisabled())

	b := Bubble{
		Styles:    s,
		textinput: ti,

		history:       list.New(),
		historyMaxLen: 512,
	}
	b.SetKeys(keys.Default())
	return b
}

// SetKeys sets the query box's keys.
func (b *Bubble) SetKeys(m keys.Map) {
	b.keys = m
	b.textinput.KeyMap.NextSuggestion = m.NextCompletion
	b.textinput.KeyMap.PrevSuggestion = m.PrevCompletion
}

// Takes reports whether the query box takes msg, before keys for all of
// jqp: to edit the query, browse history, or accept the completion shown.
func (b Bubble) Takes(msg tea.KeyPressMsg) bool {
	k := b.textinput.KeyMap
	return key.Matches(msg, b.keys.PrevQuery, b.keys.NextQuery) ||
		key.Matches(msg, b.keys.AcceptCompletion) && b.CompletionShown() ||
		key.Matches(msg, k.CharacterForward, k.CharacterBackward, k.WordForward, k.WordBackward,
			k.DeleteWordBackward, k.DeleteWordForward, k.DeleteAfterCursor, k.DeleteBeforeCursor,
			k.DeleteCharacterBackward, k.DeleteCharacterForward, k.LineStart, k.LineEnd, k.Paste,
			k.NextSuggestion, k.PrevSuggestion)
}

func (b *Bubble) SetBorderColor(c color.Color) {
	b.Styles.containerStyle = b.Styles.containerStyle.BorderForeground(c)
}

func (b Bubble) GetInputValue() string {
	return b.textinput.Value()
}

// RotateHistory moves the query, as it is run, to the front of the history,
// where each query is kept once, and adds it to the history file, unless
// it is empty or was just run.
func (b *Bubble) RotateHistory() {
	query := b.textinput.Value()
	b.historySelected = nil
	if query == "" || (b.history.Len() > 0 && b.history.Front().Value == query) {
		return
	}
	b.forget(query)
	b.history.PushFront(query)
	if b.history.Len() > b.historyMaxLen {
		b.history.Remove(b.history.Back())
	}
	b.saveQuery(query)
}

// forget removes query from the history, where it is at most once.
func (b *Bubble) forget(query string) {
	for e := b.history.Front(); e != nil; e = e.Next() {
		if e.Value == query {
			b.history.Remove(e)
			return
		}
	}
}

// History returns the queries run, newest first.
func (b Bubble) History() []string {
	queries := make([]string, 0, b.history.Len())
	for e := b.history.Front(); e != nil; e = e.Next() {
		queries = append(queries, e.Value.(string))
	}
	return queries
}

// LoadHistory reads the queries kept in path, newest last, and keeps the
// queries run from now on there too. The file is only added to, so a query
// run again is in it again: the newest of each is kept, and once the file
// holds more queries than the history it is rewritten without the rest.
// History is a convenience, so failing to read or save it doesn't stop jqp.
func (b *Bubble) LoadHistory(path string) {
	b.historyFile = path
	data, err := os.ReadFile(path)
	if path == "" || err != nil {
		return
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	queries := newestUnique(lines, b.historyMaxLen)
	if len(lines) > b.historyMaxLen {
		//nolint:gosec // path is the user's own history file, from JQP_HISTFILE
		_ = os.WriteFile(path, []byte(strings.Join(queries, "\n")+"\n"), 0o600)
	}
	for _, query := range queries {
		b.history.PushFront(query)
	}
}

// newestUnique returns the newest maxLen different queries in lines, oldest
// first, skipping empty lines.
func newestUnique(lines []string, maxLen int) []string {
	seen := map[string]bool{"": true}
	var queries []string
	for i := len(lines) - 1; i >= 0 && len(queries) < maxLen; i-- {
		// A file edited on Windows may end lines with \r\n.
		query := strings.TrimSuffix(lines[i], "\r")
		if !seen[query] {
			seen[query] = true
			queries = append(queries, query)
		}
	}
	slices.Reverse(queries)
	return queries
}

func (b *Bubble) saveQuery(query string) {
	if b.historyFile == "" || strings.Contains(query, "\n") {
		return
	}
	f, err := os.OpenFile(b.historyFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(query + "\n")
}

func (Bubble) Init() tea.Cmd {
	return textinput.Blink
}

func (b *Bubble) SetWidth(width int) {
	innerWidth := width - b.Styles.containerStyle.GetHorizontalFrameSize()
	b.Styles.containerStyle = b.Styles.containerStyle.Width(innerWidth + b.Styles.containerStyle.GetHorizontalBorderSize())

	// Text input adds the prompt and one cursor cell to its viewport width.
	inputWidth := max(1, innerWidth-lipgloss.Width(b.textinput.Prompt)-1)
	if b.textinput.Width() == inputWidth {
		return
	}
	b.textinput.SetWidth(inputWidth)

	// Rebuild the scroll window at the new width without moving the cursor.
	position := b.textinput.Position()
	b.textinput.CursorEnd()
	b.textinput.SetCursor(position)
}

func (b Bubble) View() string {
	return b.Styles.containerStyle.Render(b.textinput.View())
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if key.Matches(msg, b.keys.AcceptCompletion) && b.acceptCompletion() {
			return b, nil
		}
		return b.updateKeyMsg(msg)
	default:
		var cmd tea.Cmd
		b.textinput, cmd = b.textinput.Update(msg)
		return b, cmd
	}
}

// SetCompletions sets queries that complete the query being written.
func (b *Bubble) SetCompletions(completions []string) {
	b.completions = completions
	b.showCompletions()
}

// showCompletions shows the completions only while the cursor is at the end
// of the query, where they would go.
func (b *Bubble) showCompletions() {
	if b.atEnd() {
		b.textinput.SetSuggestions(b.completions)
	} else {
		b.textinput.SetSuggestions(nil)
	}
}

func (b Bubble) atEnd() bool {
	return b.textinput.Position() == len([]rune(b.textinput.Value()))
}

// CompletionShown reports whether a completion shows after the query.
func (b Bubble) CompletionShown() bool {
	return b.atEnd() && len(b.textinput.CurrentSuggestion()) > len(b.textinput.Value())
}

// acceptCompletion takes the completion shown, if the cursor is at the end.
func (b *Bubble) acceptCompletion() bool {
	if !b.CompletionShown() {
		return false
	}
	b.SetQuery(b.textinput.CurrentSuggestion())
	return true
}

// SetQuery sets the query, dropping completions for the one before.
func (b *Bubble) SetQuery(query string) {
	b.completions = nil
	b.textinput.SetSuggestions(nil)
	b.textinput.SetValue(query)
	b.textinput.CursorEnd()
}

func (b Bubble) updateKeyMsg(msg tea.KeyPressMsg) (Bubble, tea.Cmd) {
	switch {
	case key.Matches(msg, b.keys.PrevQuery):
		return b.handleKeyUp()
	case key.Matches(msg, b.keys.NextQuery):
		return b.handleKeyDown()
	case key.Matches(msg, b.keys.Submit):
		// Running the query adds it to the history.
		return b, nil
	default:
		// Other keys edit the query or move the cursor.
	}
	var cmd tea.Cmd
	b.textinput, cmd = b.textinput.Update(msg)
	b.showCompletions()
	return b, cmd
}

// handleKeyUp shows the query run before the one shown, starting from the
// newest one that isn't already in the box.
func (b Bubble) handleKeyUp() (Bubble, tea.Cmd) {
	n := b.history.Front()
	if b.historySelected != nil {
		n = b.historySelected.Next()
	} else if n != nil && n.Value == b.textinput.Value() {
		n = n.Next()
	}
	if n != nil {
		b.textinput.SetValue(n.Value.(string))
		b.textinput.CursorEnd()
		b.historySelected = n
	}
	return b, nil
}

func (b Bubble) handleKeyDown() (Bubble, tea.Cmd) {
	if b.historySelected == nil {
		return b, nil
	}
	p := b.historySelected.Prev()
	if p != nil {
		b.textinput.SetValue(p.Value.(string))
		b.textinput.CursorEnd()
		b.historySelected = p
	}
	return b, nil
}
