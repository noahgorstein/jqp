package output

import (
	"fmt"
	"image/color"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/theme"
	"github.com/noahgorstein/jqp/tui/utils"
)

type Bubble struct {
	Ready    bool
	Styles   Styles
	viewport viewport.Model
	chunks   []chunk
	lines    []string
	follow   bool
	// failed counts input lines the query failed on, shown in the label.
	failed int
	// wrapWidth is the width lines were last wrapped to.
	wrapWidth int
	height    int
	width     int
}

// chunk is content added at once, and how many lines it takes in the panel.
type chunk struct {
	content string
	lines   int
}

func New(jqtheme theme.Theme) Bubble {
	styles := DefaultStyles()
	styles.containerStyle = styles.containerStyle.BorderForeground(jqtheme.Inactive)
	styles.infoStyle = styles.infoStyle.BorderForeground(jqtheme.Inactive)
	v := viewport.New()
	b := Bubble{
		Styles:   styles,
		viewport: v,
	}
	return b
}

func (b *Bubble) SetBorderColor(c color.Color) {
	b.Styles.containerStyle = b.Styles.containerStyle.BorderForeground(c)
	b.Styles.infoStyle = b.Styles.infoStyle.BorderForeground(c)
}

func (b *Bubble) SetSize(width, height int) {
	b.width = width
	b.height = height

	b.Styles.containerStyle = b.Styles.containerStyle.
		Width(width - b.Styles.containerStyle.GetHorizontalFrameSize()/2 + b.Styles.containerStyle.GetHorizontalBorderSize()).
		Height(height - b.Styles.containerStyle.GetVerticalFrameSize() + b.Styles.containerStyle.GetVerticalBorderSize())

	b.viewport.SetWidth(width - b.Styles.containerStyle.GetHorizontalFrameSize())
	b.viewport.SetHeight(height - b.Styles.containerStyle.GetVerticalFrameSize() - 3)
}

// Reflow wraps the content again if the panel's width changed.
func (b *Bubble) Reflow() {
	if b.viewport.Width()-1 == b.wrapWidth {
		return
	}
	b.wrapWidth = b.viewport.Width() - 1
	b.lines = nil
	for i, c := range b.chunks {
		before := len(b.lines)
		b.lines = utils.AppendWrapped(b.lines, c.content, b.wrapWidth)
		b.chunks[i].lines = len(b.lines) - before
	}
	b.show(0)
}

// Clear removes all content and the count of failed lines.
func (b *Bubble) Clear() {
	b.chunks, b.lines, b.failed = nil, nil, 0
}

func (b *Bubble) SetContent(content string) {
	b.Clear()
	b.AppendContent(content)
}

// AppendContent adds content after what the panel shows, wrapping only the
// new content.
func (b *Bubble) AppendContent(content string) {
	before := len(b.lines)
	if content != "" || b.lines == nil {
		b.wrapWidth = b.viewport.Width() - 1
		b.lines = utils.AppendWrapped(b.lines, content, b.wrapWidth)
	}
	b.chunks = append(b.chunks, chunk{content, len(b.lines) - before})
	b.show(0)
}

// DropFirst drops the content added first, by SetContent or AppendContent.
// The view stays on the same lines unless they are dropped.
func (b *Bubble) DropFirst() {
	if len(b.chunks) == 0 {
		return
	}
	dropped := b.chunks[0].lines
	b.chunks, b.lines = b.chunks[1:], b.lines[dropped:]
	b.show(dropped)
}

// show gives the viewport the current lines, keeping the view on the same
// lines after dropped lines above them are removed.
func (b *Bubble) show(dropped int) {
	offset := b.viewport.YOffset() - dropped
	b.viewport.SetContentLines(b.lines)
	b.viewport.SetYOffset(offset)
	if b.follow {
		b.viewport.GotoBottom()
	}
}

// Follow jumps to the bottom and keeps following new content until the
// user scrolls up.
func (b *Bubble) Follow() {
	b.viewport.GotoBottom()
	b.follow = true
}

func (b *Bubble) ScrollToTop() {
	b.viewport.GotoTop()
	b.follow = false
}

// AddFailed adds n input lines the query failed on to the count in the
// label, until the next SetContent.
func (b *Bubble) AddFailed(n int) {
	b.failed += n
}

func (b Bubble) View() string {
	scrollPercent := fmt.Sprintf("%3.f%%", b.viewport.ScrollPercent()*100)

	label := "output"
	if b.failed > 0 {
		label = fmt.Sprintf("output (%d failed)", b.failed)
	}
	info := b.Styles.infoStyle.Render(fmt.Sprintf("%s | %s", lipgloss.NewStyle().Italic(true).Render(label), scrollPercent))
	footer := lipgloss.PlaceHorizontal(b.viewport.Width(), lipgloss.Right, info)
	content := lipgloss.JoinVertical(lipgloss.Left, b.viewport.View(), footer)

	return b.Styles.containerStyle.Render(content)
}

func (Bubble) Init() tea.Cmd {
	return nil
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var cmd tea.Cmd
	cmd, b.follow = utils.Scroll(&b.viewport, msg, b.follow)
	return b, cmd
}
