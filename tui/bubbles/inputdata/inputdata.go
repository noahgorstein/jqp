package inputdata

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
	"github.com/noahgorstein/jqp/tui/utils"
)

type Bubble struct {
	styles    Styles
	pager     utils.Pager
	height    int
	width     int
	inputJSON []byte
	lines     utils.Lines
	// highlighter colors the lines on screen.
	highlighter utils.Highlighter
	follow      bool
	maxLines    int
	// base is how many bytes of input were dropped from the start, so offsets
	// into the input stay valid after old lines are dropped.
	base    int
	dropped bool
	// skipped counts NDJSON lines left out because they aren't JSON.
	skipped  int
	records  int
	segments []segment
	// wrapWidth is the width lines were last wrapped to, 0 if not wrapped.
	wrapWidth int
	// noWrap is set to cut long lines at the panel's edge, to be scrolled
	// sideways, instead of wrapping them.
	noWrap   bool
	filename string
	theme    theme.Theme
	indent   int
}

// segment is one part of the input: its bytes and NDJSON lines, and its
// indented content and the lines that takes in the panel. The panel's
// lines are substrings of the content, so keeping it costs little memory.
type segment struct {
	bytes, records, lines int
	content               string
}

// New returns an empty input panel. maxLines caps how many NDJSON lines are
// kept, dropping the oldest; 0 keeps them all.
func New(filename string, jqtheme theme.Theme, indent, maxLines int) (Bubble, error) {
	styles := DefaultStyles()
	styles.containerStyle = styles.containerStyle.BorderForeground(jqtheme.Inactive)
	styles.infoStyle = styles.infoStyle.BorderForeground(jqtheme.Inactive)

	b := Bubble{
		styles:   styles,
		pager:    utils.NewPager("Waiting for input..."),
		filename: filename,
		theme:    jqtheme,
		indent:   indent,
		maxLines: maxLines,

		highlighter: utils.NewHighlighter(jqtheme.ChromaStyle),
	}
	return b, nil
}

func (b *Bubble) SetBorderColor(c color.Color) {
	b.styles.containerStyle = b.styles.containerStyle.BorderForeground(c)
	b.styles.infoStyle = b.styles.infoStyle.BorderForeground(c)
}

// GetInputJSON returns the input that is kept, which starts at Base.
func (b Bubble) GetInputJSON() []byte {
	return b.inputJSON
}

// Base is the offset of GetInputJSON in all the input read so far.
func (b Bubble) Base() int {
	return b.base
}

// End is the offset just past the input read so far.
func (b Bubble) End() int {
	return b.base + len(b.inputJSON)
}

func (b *Bubble) SetSize(width, height int) {
	b.width = width
	b.height = height

	b.styles.containerStyle = b.styles.containerStyle.
		Width(width - b.styles.containerStyle.GetHorizontalFrameSize()/2 + b.styles.containerStyle.GetHorizontalBorderSize()).
		Height(height - b.styles.containerStyle.GetVerticalFrameSize() + b.styles.containerStyle.GetVerticalBorderSize())

	b.pager.SetSize(width-b.styles.containerStyle.GetHorizontalFrameSize(), height-b.styles.containerStyle.GetVerticalFrameSize()-3)
}

func (b Bubble) View() string {
	scrollPercent := fmt.Sprintf("%3.f%%", b.pager.ScrollPercent()*100)

	info := b.styles.infoStyle.Render(fmt.Sprintf("%s | %s", lipgloss.NewStyle().Italic(true).Render(b.label()), scrollPercent))
	footer := lipgloss.PlaceHorizontal(b.pager.Width(), lipgloss.Right, info)
	content := lipgloss.JoinVertical(lipgloss.Left, b.pager.View(b.highlighter), footer)

	thumb := lipgloss.NewStyle().Foreground(b.theme.Thumb(b.styles.containerStyle.GetBorderRightForeground()))
	return b.pager.DrawScrollbar(b.styles.containerStyle.Render(content), thumb)
}

// label names the input, and says how many lines were dropped or skipped.
func (b Bubble) label() string {
	var notes []string
	if b.dropped {
		notes = append(notes, fmt.Sprintf("last %d lines", b.records))
	}
	if b.skipped > 0 {
		notes = append(notes, fmt.Sprintf("%d skipped", b.skipped))
	}
	if notes == nil {
		return b.filename
	}
	return fmt.Sprintf("%s (%s)", b.filename, strings.Join(notes, ", "))
}

// ContentMsg carries indented input to add to the panel with AddContent.
type ContentMsg struct {
	Parts []Part
}

// Part is indented input, and the size of the input it shows. Old input
// is dropped a whole part at a time.
type Part struct {
	Content        string
	Bytes, Records int
}

// Append adds data to the input and returns a command that indents just
// that data, off the UI goroutine, as a ContentMsg. NDJSON lines that aren't
// JSON are left out and counted, lines beyond maxLines are dropped from the
// start of data, and the rest is split into parts
// of a tenth of maxLines, so dropping old parts keeps at least 90% of it.
func (b *Bubble) Append(data []byte, isJSONLines bool) tea.Cmd {
	partLines := 0
	if isJSONLines {
		var skipped int
		data, skipped = utils.JSONLines(data)
		b.skipped += skipped
		data = b.capLines(data)
		partLines = (b.maxLines + 9) / 10
	}
	start := len(b.inputJSON)
	b.inputJSON = append(b.inputJSON, data...)
	data = b.inputJSON[start:]
	indent := b.indent
	return func() tea.Msg {
		var msg ContentMsg
		for _, p := range splitLines(data, partLines) {
			msg.Parts = append(msg.Parts, Part{utils.Indent(p, isJSONLines, indent), len(p), countLines(p)})
		}
		return msg
	}
}

// splitLines splits data into pieces of n lines; 0 doesn't split it.
func splitLines(data []byte, n int) [][]byte {
	var parts [][]byte
	start, end, count := 0, 0, 0
	for line := range bytes.Lines(data) {
		end, count = end+len(line), count+1
		if count == n {
			parts, start, count = append(parts, data[start:end]), end, 0
		}
	}
	if start < len(data) || len(parts) == 0 {
		parts = append(parts, data[start:])
	}
	return parts
}

// capLines returns the last maxLines lines of data.
func (b *Bubble) capLines(data []byte) []byte {
	if b.maxLines == 0 {
		return data
	}
	kept := lastLines(data, b.maxLines)
	b.dropped = b.dropped || len(kept) < len(data)
	return kept
}

// countLines counts the lines in data, including a last one without a
// newline.
func countLines(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// lastLines returns the last n lines of data.
func lastLines(data []byte, n int) []byte {
	i := len(bytes.TrimSuffix(data, []byte("\n")))
	for ; n > 0; n-- {
		if i = bytes.LastIndexByte(data[:i], '\n'); i < 0 {
			return data
		}
	}
	return data[i+1:]
}

// Follow jumps to the bottom and keeps following new input until the user
// scrolls up.
func (b *Bubble) Follow() {
	b.pager.GotoBottom()
	b.follow = true
}

// Loading shows "Loading..." until content is added or lines are skipped.
func (b *Bubble) Loading() {
	if b.lines.Len() == 0 && b.skipped == 0 {
		b.pager.SetText("Loading...")
	}
}

// Skip counts n lines left out while waiting for JSON.
func (b *Bubble) Skip(n int) {
	b.skipped += n
	if b.lines.Len() == 0 {
		b.pager.SetText("Waiting for JSON...")
	}
}

// AddContent shows indented input after what the panel already shows,
// wrapping only the new content.
func (b *Bubble) AddContent(msg ContentMsg) {
	for _, p := range msg.Parts {
		s := segment{bytes: p.Bytes, records: p.Records, content: p.Content}
		b.segments = append(b.segments, b.wrap(s))
		b.records += p.Records
	}
	b.show(b.trim())
}

// wrap adds the segment's content to the panel's lines, wrapped to the
// panel's width, and returns the segment with how many lines it took.
func (b *Bubble) wrap(s segment) segment {
	before := b.lines.Len()
	b.wrapWidth = b.lineWidth()
	if s.content != "" {
		b.lines.Append(s.content, b.wrapWidth, b.highlighter)
	}
	s.lines = b.lines.Len() - before
	return s
}

// lineWidth is the width to wrap lines to, or 0 to not wrap them.
func (b Bubble) lineWidth() int {
	if b.noWrap {
		return 0
	}
	return b.pager.Width() - 3
}

// SetWrap wraps long lines, or cuts them at the panel's edge.
func (b *Bubble) SetWrap(on bool) {
	b.noWrap = !on
	b.pager.ScrollToLeft()
	b.Reflow()
}

// Reflow wraps the input again if the width to wrap it to changed.
func (b *Bubble) Reflow() {
	if len(b.segments) == 0 || b.lineWidth() == b.wrapWidth {
		return
	}
	b.lines = utils.Lines{}
	for i, s := range b.segments {
		b.segments[i] = b.wrap(s)
	}
	b.pager.Rewrap(b.lines, b.follow)
}

// show gives the pager the current lines, keeping the view on the same
// lines after dropped lines above them are removed.
func (b *Bubble) show(dropped int) {
	b.pager.SetLines(b.lines, dropped, b.follow)
}

// QueryEnd is the offset queries run up to. With a cap, it is the end of
// the input already shown, so results can be split where its parts end;
// input still being highlighted is queried once it is shown.
func (b Bubble) QueryEnd() int {
	if b.maxLines == 0 {
		return b.End()
	}
	end := b.base
	for _, s := range b.segments {
		end += s.bytes
	}
	return end
}

// PartEnds returns the offset each part of the kept input ends at, while old
// parts are being dropped, so results can be dropped along with their
// part. Without a cap it returns nil.
func (b Bubble) PartEnds() []int {
	if b.maxLines == 0 {
		return nil
	}
	ends, end := make([]int, 0, len(b.segments)), b.base
	for _, s := range b.segments {
		end += s.bytes
		ends = append(ends, end)
	}
	return ends
}

// trim drops the oldest parts of input while more than maxLines NDJSON
// lines are kept, and returns how many panel lines it dropped.
func (b *Bubble) trim() int {
	dropped := 0
	for b.maxLines > 0 && b.records > b.maxLines && len(b.segments) > 1 {
		s := b.segments[0]
		b.segments = b.segments[1:]
		b.inputJSON = b.inputJSON[s.bytes:]
		b.lines.Drop(s.lines)
		b.base, b.records, dropped = b.base+s.bytes, b.records-s.records, dropped+s.lines
		b.dropped = true
	}
	return dropped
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
