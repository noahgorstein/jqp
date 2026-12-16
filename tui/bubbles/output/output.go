package output

import (
	"fmt"
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
	"github.com/noahgorstein/jqp/tui/utils"
)

type Bubble struct {
	Ready  bool
	Styles Styles
	pager  utils.Pager
	chunks []chunk
	lines  utils.Lines
	// highlighter colors the lines on screen.
	highlighter utils.Highlighter
	theme       theme.Theme
	follow      bool
	// failed counts input lines the query failed on, shown in the label.
	failed int
	// wrapWidth is the width lines were last wrapped to, 0 if not wrapped.
	wrapWidth int
	// noWrap is set to cut long lines at the panel's edge, to be scrolled
	// sideways, instead of wrapping them.
	noWrap bool
	height int
	width  int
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
	b := Bubble{
		Styles: styles,
		pager:  utils.NewPager(""),

		highlighter: utils.NewHighlighter(jqtheme.ChromaStyle),
		theme:       jqtheme,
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

	b.pager.SetSize(width-b.Styles.containerStyle.GetHorizontalFrameSize(), height-b.Styles.containerStyle.GetVerticalFrameSize()-3)
}

// lineWidth is the width to wrap lines to, or 0 to not wrap them.
func (b Bubble) lineWidth() int {
	if b.noWrap {
		return 0
	}
	return b.pager.Width() - 1
}

// SetWrap wraps long lines, or cuts them at the panel's edge.
func (b *Bubble) SetWrap(on bool) {
	b.noWrap = !on
	b.pager.ScrollToLeft()
	b.Reflow()
}

// Reflow wraps the content again if the width to wrap it to changed.
func (b *Bubble) Reflow() {
	if b.lineWidth() == b.wrapWidth {
		return
	}
	b.wrapWidth = b.lineWidth()
	b.lines = utils.Lines{}
	for i, c := range b.chunks {
		before := b.lines.Len()
		if c.content != "" {
			b.lines.Append(c.content, b.wrapWidth, b.highlighter)
		}
		b.chunks[i].lines = b.lines.Len() - before
	}
	b.pager.Rewrap(b.lines, b.follow)
}

// Clear removes all content.
func (b *Bubble) Clear() {
	b.chunks, b.lines = nil, utils.Lines{}
}

// AppendContent adds each content after what the panel shows, as a chunk
// of its own, wrapping only the new content.
func (b *Bubble) AppendContent(contents ...string) {
	for _, content := range contents {
		before := b.lines.Len()
		if content != "" {
			b.wrapWidth = b.lineWidth()
			b.lines.Append(content, b.wrapWidth, b.highlighter)
		}
		b.chunks = append(b.chunks, chunk{content, b.lines.Len() - before})
	}
	b.show(0)
}

// DropFirst drops the chunk added first.
// The view stays on the same lines unless they are dropped.
func (b *Bubble) DropFirst() {
	if len(b.chunks) == 0 {
		return
	}
	dropped := b.chunks[0].lines
	b.chunks = b.chunks[1:]
	b.lines.Drop(dropped)
	b.show(dropped)
}

// show gives the pager the current lines, keeping the view on the same
// lines after dropped lines above them are removed.
func (b *Bubble) show(dropped int) {
	b.pager.SetLines(b.lines, dropped, b.follow)
}

// Follow jumps to the bottom and keeps following new content until the
// user scrolls up.
func (b *Bubble) Follow() {
	b.pager.GotoBottom()
	b.follow = true
}

func (b *Bubble) ScrollToTop() {
	b.pager.GotoTop()
	b.follow = false
}

// SetFailed sets the count of input lines the query failed on, shown in
// the label.
func (b *Bubble) SetFailed(n int) {
	b.failed = n
}

func (b Bubble) View() string {
	scrollPercent := fmt.Sprintf("%3.f%%", b.pager.ScrollPercent()*100)

	label := "output"
	if b.failed > 0 {
		label = fmt.Sprintf("output (%d failed)", b.failed)
	}
	info := b.Styles.infoStyle.Render(fmt.Sprintf("%s | %s", lipgloss.NewStyle().Italic(true).Render(label), scrollPercent))
	footer := lipgloss.PlaceHorizontal(b.pager.Width(), lipgloss.Right, info)
	content := lipgloss.JoinVertical(lipgloss.Left, b.pager.View(b.highlighter), footer)

	thumb := lipgloss.NewStyle().Foreground(b.theme.Thumb(b.Styles.containerStyle.GetBorderRightForeground()))
	return b.pager.DrawScrollbar(b.Styles.containerStyle.Render(content), thumb)
}

func (Bubble) Init() tea.Cmd {
	return nil
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var cmd tea.Cmd
	cmd, b.follow = b.pager.Update(msg, b.follow)
	return b, cmd
}

// SetKeys sets the keys that scroll the panel.
func (b *Bubble) SetKeys(m keys.Map) {
	b.pager.SetKeys(m)
}
