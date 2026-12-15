package utils

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// TestPagerScrollsLikeViewport checks that a pager, which gives its
// viewport only the lines near the view, shows what a viewport given all the
// lines shows, through a long mix of scrolling.
func TestPagerScrollsLikeViewport(t *testing.T) {
	var l Lines
	l.Append(numbered(1000), 40, NewHighlighter(nil))
	p := NewPager("")
	p.SetSize(40, 10)
	p.SetLines(l, 0, false)
	v := viewport.New()
	v.SetWidth(40)
	v.SetHeight(10)
	v.SetContentLines(l.Text)
	for i := range 2000 {
		msg := scrollMsgs[(i*i+i/7)%len(scrollMsgs)]
		p.Update(msg, false)
		scrollViewport(&v, msg)
		if p.YOffset() != v.YOffset() || p.ScrollPercent() != v.ScrollPercent() {
			t.Fatalf("step %d, %v: pager at %d (%.3f), viewport at %d (%.3f)",
				i, msg, p.YOffset(), p.ScrollPercent(), v.YOffset(), v.ScrollPercent())
		}
	}
}

func TestPagerKeepsViewWhenLinesDrop(t *testing.T) {
	var l Lines
	l.Append(numbered(100), 40, NewHighlighter(nil))
	p := NewPager("")
	p.SetSize(40, 10)
	p.SetLines(l, 0, false)
	p.scrollTo(50)
	l.Drop(20)
	p.SetLines(l, 20, false)
	if p.YOffset() != 30 || !strings.HasPrefix(p.View(Highlighter{}), "line 50 ") {
		t.Fatalf("offset %d, view:\n%s\nwant line 50 still at the top", p.YOffset(), p.View(Highlighter{}))
	}
}

var scrollMsgs = []tea.Msg{
	tea.KeyPressMsg{Code: tea.KeyDown}, tea.KeyPressMsg{Code: tea.KeyUp},
	tea.KeyPressMsg{Code: tea.KeyPgDown}, tea.KeyPressMsg{Code: tea.KeyPgUp},
	tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl},
	tea.MouseWheelMsg{Button: tea.MouseWheelDown}, tea.MouseWheelMsg{Button: tea.MouseWheelUp},
	tea.KeyPressMsg{Code: 'g', Text: "g"}, tea.KeyPressMsg{Code: 'G', Text: "G"},
}

// scrollViewport scrolls v as a pager scrolls with msg.
func scrollViewport(v *viewport.Model, msg tea.Msg) {
	switch fmt.Sprint(msg) {
	case "g":
		v.GotoTop()
	case "G":
		v.GotoBottom()
	default:
		*v, _ = v.Update(msg)
	}
}

func numbered(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	return b.String()
}

func TestScrollbarThumb(t *testing.T) {
	var l Lines
	l.Append(numbered(100), 40, NewHighlighter(nil))
	p := NewPager("")
	p.SetSize(40, 10)
	p.SetLines(l, 0, false)
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Render(strings.Repeat("x\n", 19) + "x")
	for offset, wantStart := range map[int]int{0: 0, 45: 9, 90: 18} {
		p.scrollTo(offset)
		checkThumb(t, &p, box, wantStart)
	}
	p.SetLines(Lines{Text: l.Text[:5], colored: l.colored[:5]}, 0, false)
	if _, size := p.thumb(20); size != 0 {
		t.Errorf("thumb size %d with every line on screen; want none", size)
	}
}

// checkThumb checks that a two-row thumb is drawn at row wantStart of the
// track inside box, on its right border.
func checkThumb(t *testing.T, p *Pager, box string, wantStart int) {
	t.Helper()
	start, size := p.thumb(20)
	drawn := strings.Split(p.DrawScrollbar(box, lipgloss.NewStyle()), "\n")
	row := drawn[start+1]
	if start != wantStart || size != 2 || !strings.HasSuffix(row, "█") || ansi.StringWidth(row) != ansi.StringWidth(drawn[0]) {
		t.Errorf("offset %d: thumb at %d, size %d, rows %q; want two rows at %d, on the right border", p.YOffset(), start, size, drawn, wantStart)
	}
}

func TestScrollbarDrag(t *testing.T) {
	var l Lines
	l.Append(numbered(100), 40, NewHighlighter(nil))
	p := NewPager("")
	p.SetSize(40, 10)
	p.SetLines(l, 0, true)
	// The thumb is 2 rows; a press off it holds it by its middle, a press
	// on it where pressed, and a drag keeps that hold.
	for _, tt := range []struct {
		row   int
		press bool
		want  int
	}{
		{0, true, 0}, {-5, true, 0}, {10, true, 45}, {19, true, 90}, {40, true, 90},
		{18, true, 90}, {10, false, 50}, {11, true, 50}, {13, false, 60},
	} {
		if _, follow := p.Update(ScrollbarMsg{Row: tt.row, Rows: 20, Press: tt.press}, true); p.YOffset() != tt.want || follow != (tt.want == 90) {
			t.Errorf("drag to row %d (press %v): offset %d, follow %v; want offset %d, follow only at the bottom", tt.row, tt.press, p.YOffset(), follow, tt.want)
		}
	}
	empty := NewPager("Waiting for input...")
	empty.SetSize(40, -1)
	if _, size := empty.thumb(5); size != 0 {
		t.Errorf("thumb size %d with no lines and no room; want none", size)
	}
}
