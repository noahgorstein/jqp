package utils

import (
	"math"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/noahgorstein/jqp/tui/keys"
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
	// top and bottom are the keys that go to the top and bottom.
	top, bottom key.Binding
}

// NewPager returns a pager showing text until it has lines.
func NewPager(text string) Pager {
	p := Pager{viewport: viewport.New()}
	p.viewport.SetContent(text)
	p.SetKeys(keys.Default())
	return p
}

// SetKeys sets the keys that scroll the pager.
func (p *Pager) SetKeys(m keys.Map) {
	p.viewport.KeyMap = viewport.KeyMap{
		Up: m.ScrollUp, Down: m.ScrollDown, Left: m.ScrollLeft, Right: m.ScrollRight,
		PageUp: m.PageUp, PageDown: m.PageDown, HalfPageUp: m.HalfPageUp, HalfPageDown: m.HalfPageDown,
	}
	p.top, p.bottom = m.Top, m.Bottom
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

// Rewrap shows lines wrapped anew from the same text, keeping the view on
// the line of the text it was on, or at the bottom if follow is set.
func (p *Pager) Rewrap(lines Lines, follow bool) {
	top := p.lines.source(p.YOffset())
	p.SetLines(lines, 0, follow)
	if !follow {
		p.scrollTo(lines.wrapped(top))
	}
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
	// Lines scroll sideways as far as the longest of these lines needs, so
	// scrolling down to shorter ones isn't left past their ends.
	p.viewport.SetXOffset(p.viewport.XOffset())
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
	p.viewport.SetHeight(max(0, height))
	p.scrollTo(p.YOffset())
}

// ScrollToLeft scrolls back to the start of the lines, after they were
// scrolled sideways.
func (p *Pager) ScrollToLeft() {
	p.viewport.SetXOffset(0)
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

// jump goes to the top or bottom for their keys, and reports whether msg
// was one of those keys and whether it went to the bottom.
func (p *Pager) jump(msg tea.Msg) (jumped, toBottom bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, false
	}
	switch {
	case key.Matches(k, p.top):
		p.GotoTop()
		return true, false
	case key.Matches(k, p.bottom):
		p.GotoBottom()
		return true, true
	default:
		return false, false
	}
}

// View renders the lines on screen, coloring those not colored already.
// Lines are cut to the view here rather than by the viewport, which leaves
// a wide character cut at the left edge whole, one column too wide, and
// reads a very long line to its end.
func (p Pager) View(h Highlighter) string {
	v := p.viewport
	x, w := v.XOffset(), v.Width()
	v.SetXOffset(0)
	v.StyleLineFunc = func(i int) lipgloss.Style {
		return lipgloss.NewStyle().Transform(func(s string) string {
			s = prefix(p.color(p.start+i, s, h), x+w)
			return ansi.Truncate(ansi.Cut(s, x, x+w), w, "")
		})
	}
	return v.View()
}

// prefix returns the start of s that holds its first n columns, reading s
// no further.
func prefix(s string, n int) string {
	var state byte
	for i, width := 0, 0; i < len(s); {
		_, w, size, next := ansi.DecodeSequence(s[i:], state, nil)
		if width += w; width > n {
			return s[:i] + ansi.ResetStyle
		}
		i, state = i+size, next
	}
	return s
}

// color returns line i, s, colored if it isn't already.
func (p Pager) color(i int, s string, h Highlighter) string {
	if i < p.lines.Len() && !p.lines.colored[i] {
		return h.Line(s)
	}
	return s
}

// thumb returns where a scrollbar thumb goes on a track of n rows: its first
// row and its size, in proportion to how much of the lines is on screen,
// and at least one row. Its size is 0 when all the lines fit on screen.
func (p *Pager) thumb(n int) (start, size int) {
	return thumb(n, p.lines.Len(), p.viewport.Height(), p.ScrollPercent())
}

// sideThumb is thumb for scrolling sideways, on a track of n columns.
func (p *Pager) sideThumb(n int) (start, size int) {
	w := p.viewport.Width()
	return thumb(n, p.maxXOffset()+w, w, p.viewport.HorizontalScrollPercent())
}

// maxXOffset returns how far the lines scroll sideways.
func (p *Pager) maxXOffset() int {
	v := p.viewport // a copy, so scrolling it to the end changes nothing
	v.SetXOffset(math.MaxInt)
	return v.XOffset()
}

// thumb returns where a thumb goes on a track of n cells, for total cells
// of which shown are on screen, scrolled percent of the way.
func thumb(n, total, shown int, percent float64) (start, size int) {
	if total <= max(shown, 0) || n <= 0 {
		return 0, 0
	}
	size = max(1, n*shown/total)
	start = int(math.Round(float64(n-size) * percent))
	return start, size
}

// ScrollbarMsg drags a pager's thumb to Row of its track, Rows high. Press
// starts a drag: one pressed on the thumb holds it where it was pressed,
// one pressed elsewhere on the track by its middle.
type ScrollbarMsg struct {
	Row, Rows int
	Press     bool
	// Sideways drags the thumb on the bottom border: Row and Rows count
	// its columns.
	Sideways bool
}

func (p *Pager) dragThumb(m ScrollbarMsg) {
	thumb, scroll, end := p.thumb, p.scrollTo, p.maxYOffset()
	if m.Sideways {
		thumb, scroll, end = p.sideThumb, p.viewport.SetXOffset, p.maxXOffset()
	}
	start, size := thumb(m.Rows)
	if size == 0 || size == m.Rows {
		return
	}
	if m.Press {
		p.grab = grabRow(m.Row-start, size)
	}
	start = max(0, min(m.Row-p.grab, m.Rows-size))
	scroll(int(math.Round(float64(start*end) / float64(m.Rows-size))))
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
// panel drawn with a border, showing where the view is in the lines, and
// one over its bottom border when they are scrolled sideways.
func (p *Pager) DrawScrollbar(box string, style lipgloss.Style) string {
	rows := strings.Split(box, "\n")
	start, size := p.thumb(len(rows) - 2)
	for row := start + 1; row <= start+size; row++ {
		w := ansi.StringWidth(rows[row])
		rows[row] = ansi.Truncate(rows[row], w-1, "") + style.Render("█")
	}
	last := len(rows) - 1
	w := ansi.StringWidth(rows[last])
	if start, size := p.sideThumb(w - 2); size > 0 {
		rows[last] = ansi.Cut(rows[last], 0, start+1) +
			style.Render(strings.Repeat("▄", size)) +
			ansi.Cut(rows[last], start+1+size, w)
	}
	return strings.Join(rows, "\n")
}
