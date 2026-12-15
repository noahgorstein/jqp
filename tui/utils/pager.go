package utils

import (
	"math"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Pager shows Lines in a viewport, coloring only the lines on screen. The
// viewport measures every line it is given each time its content changes,
// so it is given only the lines within a few screens of the view, and the
// pager keeps the position in all the lines.
type Pager struct {
	viewport viewport.Model
	lines    Lines
	// start is the index of the viewport's first line in lines.
	start int
	// grab is the row of the thumb a scrollbar drag holds it by.
	grab int
}

// NewPager returns a pager showing text until it has lines.
func NewPager(text string) Pager {
	p := Pager{viewport: viewport.New()}
	p.viewport.SetContent(text)
	return p
}

// SetText shows text instead of lines.
func (p *Pager) SetText(text string) {
	p.lines, p.start = Lines{}, 0
	p.viewport.SetContent(text)
}

// SetLines shows lines, keeping the view on the same lines after dropped
// lines above them were removed, or at the bottom if follow is set.
func (p *Pager) SetLines(lines Lines, dropped int, follow bool) {
	offset := p.YOffset() - dropped
	if lines.Len() == 0 {
		p.SetText("")
		return
	}
	p.lines = lines
	if follow {
		offset = p.maxYOffset()
	}
	p.scrollTo(offset)
}

// scrollTo gives the viewport the lines within two screens of offset, and
// scrolls to offset, which is clamped to the lines there are. Text shown
// instead of lines is left as it is.
func (p *Pager) scrollTo(offset int) {
	if p.lines.Len() == 0 {
		return
	}
	offset = max(0, min(offset, p.maxYOffset()))
	margin := 2 * max(p.viewport.Height(), 1)
	p.start = max(0, offset-margin)
	end := min(p.lines.Len(), offset+p.viewport.Height()+margin)
	p.viewport.SetContentLines(p.lines.Text[p.start:end])
	p.viewport.SetYOffset(offset - p.start)
}

// YOffset is the index of the first line on screen.
func (p *Pager) YOffset() int {
	return p.start + p.viewport.YOffset()
}

func (p *Pager) maxYOffset() int {
	return max(0, p.lines.Len()-p.viewport.Height())
}

// AtBottom reports whether the last line is on screen.
func (p *Pager) AtBottom() bool {
	return p.YOffset() >= p.maxYOffset()
}

// ScrollPercent is how far down the lines the view is, from 0 to 1.
func (p *Pager) ScrollPercent() float64 {
	if p.maxYOffset() == 0 {
		return 1
	}
	return float64(p.YOffset()) / float64(p.maxYOffset())
}

func (p *Pager) GotoTop() {
	p.scrollTo(0)
}

func (p *Pager) GotoBottom() {
	p.scrollTo(p.maxYOffset())
}

func (p *Pager) SetSize(width, height int) {
	p.viewport.SetWidth(width)
	p.viewport.SetHeight(height)
	p.scrollTo(p.YOffset())
}

func (p *Pager) Width() int {
	return p.viewport.Width()
}

// Update scrolls the pager with msg, adding g/home and G/end to jump to the
// top or bottom. It reports whether the pager should follow new lines: only
// after G/end, until it is scrolled up again.
func (p *Pager) Update(msg tea.Msg, follow bool) (tea.Cmd, bool) {
	if m, ok := msg.(ScrollbarMsg); ok {
		p.dragThumb(m)
		return nil, follow && p.AtBottom()
	}
	if jumped, toBottom := p.jump(msg); jumped {
		return nil, toBottom
	}
	var cmd tea.Cmd
	p.viewport, cmd = p.viewport.Update(msg)
	p.scrollTo(p.YOffset())
	return cmd, follow && p.AtBottom()
}

// jump goes to the top or bottom for g/G and home/end, and reports
// whether msg was one of those keys and whether it went to the bottom.
func (p *Pager) jump(msg tea.Msg) (jumped, toBottom bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, false
	}
	switch k.String() {
	case "g", "home":
		p.GotoTop()
		return true, false
	case "G", "end":
		p.GotoBottom()
		return true, true
	default:
		return false, false
	}
}

// View renders the lines on screen, coloring those not colored already.
func (p Pager) View(h Highlighter) string {
	v := p.viewport
	v.StyleLineFunc = func(i int) lipgloss.Style {
		return lipgloss.NewStyle().Transform(func(s string) string {
			if i += p.start; i >= p.lines.Len() || p.lines.colored[i] {
				return s
			}
			return h.Line(s)
		})
	}
	return v.View()
}

// thumb returns where a scrollbar thumb goes on a track of n rows: its first
// row and its size, in proportion to how much of the lines is on screen,
// and at least one row. Its size is 0 when all the lines fit on screen.
func (p *Pager) thumb(n int) (start, size int) {
	total, shown := p.lines.Len(), p.viewport.Height()
	if total <= max(shown, 0) || n <= 0 {
		return 0, 0
	}
	size = max(1, n*shown/total)
	start = int(math.Round(float64(n-size) * p.ScrollPercent()))
	return start, size
}

// ScrollbarMsg drags a pager's thumb to Row of its track, Rows high. Press
// starts a drag: one pressed on the thumb holds it where it was pressed,
// one pressed elsewhere on the track by its middle.
type ScrollbarMsg struct {
	Row, Rows int
	Press     bool
}

func (p *Pager) dragThumb(m ScrollbarMsg) {
	start, size := p.thumb(m.Rows)
	if size == 0 || size == m.Rows {
		return
	}
	if m.Press {
		p.grab = grabRow(m.Row-start, size)
	}
	start = max(0, min(m.Row-p.grab, m.Rows-size))
	p.scrollTo(int(math.Round(float64(start*p.maxYOffset()) / float64(m.Rows-size))))
}

// grabRow returns the row of a thumb, size rows high, that a press row
// rows below its top holds it by: that row, or its middle for a press off
// the thumb.
func grabRow(row, size int) int {
	if row < 0 || row >= size {
		return size / 2
	}
	return row
}

// DrawScrollbar draws a thumb in style over the right border of box, a
// panel drawn with a border, showing where the view is in the lines.
func (p *Pager) DrawScrollbar(box string, style lipgloss.Style) string {
	rows := strings.Split(box, "\n")
	start, size := p.thumb(len(rows) - 2)
	for row := start + 1; row <= start+size; row++ {
		w := ansi.StringWidth(rows[row])
		rows[row] = ansi.Truncate(rows[row], w-1, "") + style.Render("█")
	}
	return strings.Join(rows, "\n")
}
