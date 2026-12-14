package inputdata

import (
	"bytes"
	"fmt"
	"image/color"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/theme"
	"github.com/noahgorstein/jqp/tui/utils"
)

type Bubble struct {
	styles    Styles
	viewport  viewport.Model
	height    int
	width     int
	inputJSON []byte
	lines     []string
	follow    bool
	filename  string
	theme     theme.Theme
	indent    int
}

func New(filename string, jqtheme theme.Theme, indent int) (Bubble, error) {
	styles := DefaultStyles()
	styles.containerStyle = styles.containerStyle.BorderForeground(jqtheme.Inactive)
	styles.infoStyle = styles.infoStyle.BorderForeground(jqtheme.Inactive)

	v := viewport.New()
	v.SetContent("Waiting for input...")

	b := Bubble{
		styles:   styles,
		viewport: v,
		filename: filename,
		theme:    jqtheme,
		indent:   indent,
	}
	return b, nil
}

func (b *Bubble) SetBorderColor(c color.Color) {
	b.styles.containerStyle = b.styles.containerStyle.BorderForeground(c)
	b.styles.infoStyle = b.styles.infoStyle.BorderForeground(c)
}

func (b Bubble) GetInputJSON() []byte {
	return b.inputJSON
}

func (b *Bubble) SetSize(width, height int) {
	b.width = width
	b.height = height

	b.styles.containerStyle = b.styles.containerStyle.
		Width(width - b.styles.containerStyle.GetHorizontalFrameSize()/2 + b.styles.containerStyle.GetHorizontalBorderSize()).
		Height(height - b.styles.containerStyle.GetVerticalFrameSize() + b.styles.containerStyle.GetVerticalBorderSize())

	b.viewport.SetWidth(width - b.styles.containerStyle.GetHorizontalFrameSize())
	b.viewport.SetHeight(height - b.styles.containerStyle.GetVerticalFrameSize() - 3)
}

func (b Bubble) View() string {
	scrollPercent := fmt.Sprintf("%3.f%%", b.viewport.ScrollPercent()*100)

	info := b.styles.infoStyle.Render(fmt.Sprintf("%s | %s", lipgloss.NewStyle().Italic(true).Render(b.filename), scrollPercent))
	footer := lipgloss.PlaceHorizontal(b.viewport.Width(), lipgloss.Right, info)
	content := lipgloss.JoinVertical(lipgloss.Left, b.viewport.View(), footer)

	return b.styles.containerStyle.Render(content)
}

// ContentMsg carries highlighted input to add to the panel with AddContent.
type ContentMsg struct {
	Content *bytes.Buffer
}

// Append adds data to the input and returns a command that highlights just
// that data, off the UI goroutine, as a ContentMsg.
func (b *Bubble) Append(data []byte, isJSONLines bool) tea.Cmd {
	start := len(b.inputJSON)
	b.inputJSON = append(b.inputJSON, data...)
	data = b.inputJSON[start:]
	style, indent := b.theme.ChromaStyle, b.indent
	return func() tea.Msg {
		content, _ := utils.Prettify(data, style, isJSONLines, indent)
		return ContentMsg{Content: content}
	}
}

// Follow jumps to the bottom and keeps following new input until the user
// scrolls up.
func (b *Bubble) Follow() {
	b.viewport.GotoBottom()
	b.follow = true
}

// Loading shows "Loading..." until the first content is added.
func (b *Bubble) Loading() {
	if b.lines == nil {
		b.viewport.SetContent("Loading...")
	}
}

// AddContent shows highlighted input after what the panel already shows,
// wrapping only the new content.
// ponytail: the viewport still measures every line's width on each update;
// that grows with the input, so a very long stream redraws more slowly.
func (b *Bubble) AddContent(content *bytes.Buffer) {
	if content == nil || content.Len() == 0 {
		return
	}
	b.lines = utils.AppendWrapped(b.lines, content.String(), b.viewport.Width()-3)
	b.viewport.SetContentLines(b.lines)
	if b.follow {
		b.viewport.GotoBottom()
	}
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var cmd tea.Cmd
	cmd, b.follow = utils.Scroll(&b.viewport, msg, b.follow)
	return b, cmd
}
