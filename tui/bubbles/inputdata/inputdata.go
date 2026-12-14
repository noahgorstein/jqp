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
	maxLines  int
	// base is how many bytes of input were dropped from the start, so offsets
	// into the input stay valid after old lines are dropped.
	base     int
	dropped  bool
	records  int
	segments []segment
	filename string
	theme    theme.Theme
	indent   int
}

// segment is one part of the input: its bytes, its NDJSON lines, and the lines
// it takes in the panel.
type segment struct {
	bytes, records, lines int
}

// New returns an empty input panel. maxLines caps how many NDJSON lines are
// kept, dropping the oldest; 0 keeps them all.
func New(filename string, jqtheme theme.Theme, indent, maxLines int) (Bubble, error) {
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
		maxLines: maxLines,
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

	b.viewport.SetWidth(width - b.styles.containerStyle.GetHorizontalFrameSize())
	b.viewport.SetHeight(height - b.styles.containerStyle.GetVerticalFrameSize() - 3)
}

func (b Bubble) View() string {
	scrollPercent := fmt.Sprintf("%3.f%%", b.viewport.ScrollPercent()*100)

	name := b.filename
	if b.dropped {
		name = fmt.Sprintf("%s (last %d lines)", name, b.records)
	}
	info := b.styles.infoStyle.Render(fmt.Sprintf("%s | %s", lipgloss.NewStyle().Italic(true).Render(name), scrollPercent))
	footer := lipgloss.PlaceHorizontal(b.viewport.Width(), lipgloss.Right, info)
	content := lipgloss.JoinVertical(lipgloss.Left, b.viewport.View(), footer)

	return b.styles.containerStyle.Render(content)
}

// ContentMsg carries highlighted input to add to the panel with AddContent.
type ContentMsg struct {
	Parts []Part
}

// Part is highlighted input, and the size of the input it shows. Old input
// is dropped a whole part at a time.
type Part struct {
	Content        *bytes.Buffer
	Bytes, Records int
}

// Append adds data to the input and returns a command that highlights just
// that data, off the UI goroutine, as a ContentMsg. NDJSON beyond maxLines
// is dropped from the start of data first, and the rest is split into parts
// of a tenth of maxLines, so dropping old parts keeps at least 90% of it.
func (b *Bubble) Append(data []byte, isJSONLines bool) tea.Cmd {
	partLines := 0
	if isJSONLines {
		data = b.capLines(data)
		partLines = (b.maxLines + 9) / 10
	}
	start := len(b.inputJSON)
	b.inputJSON = append(b.inputJSON, data...)
	data = b.inputJSON[start:]
	style, indent := b.theme.ChromaStyle, b.indent
	return func() tea.Msg {
		var msg ContentMsg
		for _, p := range splitLines(data, partLines) {
			content, _ := utils.Prettify(p, style, isJSONLines, indent)
			msg.Parts = append(msg.Parts, Part{content, len(p), countLines(p)})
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
func (b *Bubble) AddContent(msg ContentMsg) {
	for _, p := range msg.Parts {
		before := len(b.lines)
		if p.Content != nil && p.Content.Len() > 0 {
			b.lines = utils.AppendWrapped(b.lines, p.Content.String(), b.viewport.Width()-3)
		}
		b.segments = append(b.segments, segment{p.Bytes, p.Records, len(b.lines) - before})
		b.records += p.Records
	}
	offset := b.viewport.YOffset() - b.trim()
	b.viewport.SetContentLines(b.lines)
	b.viewport.SetYOffset(offset)
	if b.follow {
		b.viewport.GotoBottom()
	}
}

// trim drops the oldest parts of input while more than maxLines NDJSON
// lines are kept, and returns how many panel lines it dropped.
func (b *Bubble) trim() int {
	dropped := 0
	for b.maxLines > 0 && b.records > b.maxLines && len(b.segments) > 1 {
		s := b.segments[0]
		b.segments = b.segments[1:]
		b.inputJSON, b.lines = b.inputJSON[s.bytes:], b.lines[s.lines:]
		b.base, b.records, dropped = b.base+s.bytes, b.records-s.records, dropped+s.lines
		b.dropped = true
	}
	return dropped
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var cmd tea.Cmd
	cmd, b.follow = utils.Scroll(&b.viewport, msg, b.follow)
	return b, cmd
}
