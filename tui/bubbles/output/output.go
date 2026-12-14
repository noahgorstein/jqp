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
	content  []byte
	lines    []string
	follow   bool
	height   int
	width    int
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

func (b *Bubble) GetContent() string {
	return string(b.content)
}

func (b *Bubble) SetContent(content string) {
	b.content, b.lines = nil, nil
	b.AppendContent(content)
}

// AppendContent adds content after what the panel shows, wrapping only the
// new content.
func (b *Bubble) AppendContent(content string) {
	b.content = append(b.content, content...)
	if content != "" || b.lines == nil {
		b.lines = utils.AppendWrapped(b.lines, content, b.viewport.Width()-1)
	}
	b.viewport.SetContentLines(b.lines)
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

func (b Bubble) View() string {
	scrollPercent := fmt.Sprintf("%3.f%%", b.viewport.ScrollPercent()*100)

	info := b.Styles.infoStyle.Render(fmt.Sprintf("%s | %s", lipgloss.NewStyle().Italic(true).Render("output"), scrollPercent))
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
