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
	styles               Styles
	viewport             viewport.Model
	height               int
	width                int
	inputJSON            []byte
	highlightedJSON      *bytes.Buffer
	filename             string
	theme                theme.Theme
	indent               int
	setInitialContentSub chan setPrettifiedContentMsg
}

func New(inputJSON []byte, filename string, jqtheme theme.Theme, indent int) (Bubble, error) {
	styles := DefaultStyles()
	styles.containerStyle = styles.containerStyle.BorderForeground(jqtheme.Inactive)
	styles.infoStyle = styles.infoStyle.BorderForeground(jqtheme.Inactive)

	v := viewport.New()
	v.SetContent("Loading...")

	b := Bubble{
		styles:               styles,
		viewport:             v,
		inputJSON:            inputJSON,
		filename:             filename,
		theme:                jqtheme,
		indent:               indent,
		setInitialContentSub: make(chan setPrettifiedContentMsg),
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

// AppendInputJSON appends new data to the existing input and is used to
// update the displayed data when streaming input (e.g. `tail -f | jqp`) arrives
// after the app has already been opened.
func (b *Bubble) AppendInputJSON(data []byte) {
	b.inputJSON = append(b.inputJSON, data...)
}

func (b Bubble) GetHighlightedInputJSON() []byte {
	return b.highlightedJSON.Bytes()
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

func (b *Bubble) SetContent(content string) {
	formattedContent := lipgloss.NewStyle().Width(b.viewport.Width() - 3).Render(content)
	b.viewport.SetContent(formattedContent)
}

// ReadyMsg signals that the inputdata Bubble has loaded the user's data
// into the viewport
type ReadyMsg struct{}

// setPrettifiedContentMsg contains the input data prettified
type setPrettifiedContentMsg struct {
	Content *bytes.Buffer
}

// prettifyContentCmd sends the initial prettified content to the provided channel.
//
// Prettifying the input data can be an expensive operation particularly for large inputs, so it is performed here and
// sent through the channel to ensure the prettified data is available without blocking other operations.
func (b Bubble) prettifyContentCmd(sub chan setPrettifiedContentMsg, isJSONLines bool) tea.Cmd {
	return func() tea.Msg {
		prettifiedData, _ := utils.Prettify(b.inputJSON, b.theme.ChromaStyle, isJSONLines, b.indent)
		sub <- setPrettifiedContentMsg{Content: prettifiedData}
		return nil
	}
}

// refreshContentCmd re-prettifies the current input and pushes it to the viewport.
// It is used to refresh the input panel when new data arrives while streaming.
func (b Bubble) RefreshContentCmd(isJSONLines bool) tea.Cmd {
	return tea.Batch(
		b.prettifyContentCmd(b.setInitialContentSub, isJSONLines),
		waitForPrettifiedContent(b.setInitialContentSub))
}

// A command that waits for a setPrettifiedContentMsg on a channel.
func waitForPrettifiedContent(sub chan setPrettifiedContentMsg) tea.Cmd {
	return func() tea.Msg {
		return setPrettifiedContentMsg(<-sub)
	}
}

func (b Bubble) Init(isJSONLines bool) tea.Cmd {
	return tea.Batch(
		b.prettifyContentCmd(b.setInitialContentSub, isJSONLines),
		waitForPrettifiedContent(b.setInitialContentSub))
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	if msg, ok := msg.(setPrettifiedContentMsg); ok {
		b.highlightedJSON = msg.Content
		b.SetContent(msg.Content.String())
		return b, func() tea.Msg {
			return ReadyMsg{}
		}
	}

	b.viewport, cmd = b.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return b, tea.Batch(cmds...)
}
