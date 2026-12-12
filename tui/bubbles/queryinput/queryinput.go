package queryinput

import (
	"container/list"
	"image/color"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/theme"
)

type Bubble struct {
	Styles    Styles
	textinput textinput.Model

	history         *list.List
	historyMaxLen   int
	historySelected *list.Element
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

	return Bubble{
		Styles:    s,
		textinput: ti,

		history:       list.New(),
		historyMaxLen: 512,
	}
}

func (b *Bubble) SetBorderColor(c color.Color) {
	b.Styles.containerStyle = b.Styles.containerStyle.BorderForeground(c)
}

func (b Bubble) GetInputValue() string {
	return b.textinput.Value()
}

func (b *Bubble) RotateHistory() {
	b.history.PushFront(b.textinput.Value())
	b.historySelected = b.history.Front()
	if b.history.Len() > b.historyMaxLen {
		b.history.Remove(b.history.Back())
	}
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
		return b.updateKeyMsg(msg)
	default:
		var cmd tea.Cmd
		b.textinput, cmd = b.textinput.Update(msg)
		return b, cmd
	}
}

func (b *Bubble) SetQuery(query string) {
	b.textinput.SetValue(query)
}

func (b Bubble) updateKeyMsg(msg tea.KeyPressMsg) (Bubble, tea.Cmd) {
	switch msg.String() {
	case "up":
		return b.handleKeyUp()
	case "down":
		return b.handleKeyDown()
	case "enter":
		b.RotateHistory()
		return b, nil
	default:
		var cmd tea.Cmd
		b.textinput, cmd = b.textinput.Update(msg)
		return b, cmd
	}
}

func (b Bubble) handleKeyUp() (Bubble, tea.Cmd) {
	if b.history.Len() == 0 {
		return b, nil
	}
	n := b.historySelected.Next()
	if n != nil {
		b.textinput.SetValue(n.Value.(string))
		b.textinput.CursorEnd()
		b.historySelected = n
	}
	return b, nil
}

func (b Bubble) handleKeyDown() (Bubble, tea.Cmd) {
	if b.history.Len() == 0 {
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
