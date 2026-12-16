// Package historysearch searches the queries run before, as fzf does:
// typing filters them by fuzzy match, best first, then newest first.
package historysearch

import (
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"github.com/noahgorstein/jqp/tui/theme"
)

type Bubble struct {
	input textinput.Model
	// queries are searched, newest first.
	queries  []string
	matches  fuzzy.Matches
	selected int
	width    int
	height   int
	box      lipgloss.Style
	list     lipgloss.Style
	match    lipgloss.Style
	pointer  lipgloss.Style
	faint    lipgloss.Style
}

func New(jqtheme theme.Theme) Bubble {
	ti := textinput.New()
	ts := ti.Styles()
	ts.Cursor.Color = nil // reverse video in the terminal's own colors, as in the query box
	ti.SetStyles(ts)
	ti.Prompt = lipgloss.NewStyle().Bold(true).Foreground(jqtheme.Secondary).Render("history > ")
	border := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(jqtheme.Primary)
	return Bubble{
		input:   ti,
		box:     border,
		list:    border.Padding(0, 1),
		match:   lipgloss.NewStyle().Bold(true).Foreground(jqtheme.Secondary),
		pointer: lipgloss.NewStyle().Bold(true).Foreground(jqtheme.Primary),
		faint:   lipgloss.NewStyle().Faint(true),
	}
}

// Open starts a new search of queries, newest first.
func (b *Bubble) Open(queries []string) tea.Cmd {
	b.queries = queries
	b.input.Reset()
	b.filter()
	return b.input.Focus()
}

// SetSize sets the size of the search box and the list of matches under it.
func (b *Bubble) SetSize(width, height int) {
	b.width, b.height = width, height
	b.input.SetWidth(max(1, width-b.box.GetHorizontalFrameSize()-lipgloss.Width(b.input.Prompt)-1))
}

// Selected returns the query selected, or false if none matches.
func (b Bubble) Selected() (string, bool) {
	if len(b.matches) == 0 {
		return "", false
	}
	return b.matches[b.selected].Str, true
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && b.move(key.String()) {
		return b, nil
	}
	before := b.input.Value()
	var cmd tea.Cmd
	b.input, cmd = b.input.Update(msg)
	if b.input.Value() != before {
		b.filter()
	}
	return b, cmd
}

// move moves the selection for up and down, and reports whether key was one.
func (b *Bubble) move(key string) bool {
	switch key {
	case "up", "ctrl+p":
		b.selected = max(0, b.selected-1)
	case "down", "ctrl+n":
		b.selected = max(0, min(len(b.matches)-1, b.selected+1))
	default:
		return false
	}
	return true
}

// filter finds the queries matching the search, best first and, among
// equal matches, newest first. An empty search matches every query.
func (b *Bubble) filter() {
	b.selected = 0
	if b.input.Value() == "" {
		b.matches = make(fuzzy.Matches, len(b.queries))
		for i, query := range b.queries {
			b.matches[i] = fuzzy.Match{Str: query, Index: i}
		}
		return
	}
	b.matches = fuzzy.Find(b.input.Value(), b.queries)
}

func (b Bubble) View() string {
	box := b.box.Width(b.width).Render(b.input.View())
	listHeight := b.height - lipgloss.Height(box)
	rows := listHeight - b.list.GetVerticalFrameSize()
	width := b.width - b.list.GetHorizontalFrameSize()
	var lines []string
	if len(b.matches) == 0 {
		lines = append(lines, b.faint.Render("no matching queries"))
	}
	// Scroll so the selected query stays in view.
	for i := max(0, b.selected-rows+1); i < len(b.matches) && len(lines) < rows; i++ {
		lines = append(lines, b.row(b.matches[i], i == b.selected, width))
	}
	list := b.list.Width(b.width).Height(listHeight).Render(strings.Join(lines, "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, box, list)
}

// row draws a match, its matched characters highlighted, cut to width.
func (b Bubble) row(m fuzzy.Match, selected bool, width int) string {
	pointer := "  "
	if selected {
		pointer = b.pointer.Render("> ")
	}
	query := lipgloss.StyleRunes(m.Str, runeIndexes(m.Str, m.MatchedIndexes), b.match, lipgloss.NewStyle())
	return ansi.Truncate(pointer+query, width, "…")
}

// runeIndexes turns the byte offsets fuzzy reports into the rune offsets
// lipgloss.StyleRunes takes.
func runeIndexes(s string, byteIndexes []int) []int {
	runes := make([]int, len(byteIndexes))
	for i, at := range byteIndexes {
		runes[i] = utf8.RuneCountInString(s[:at])
	}
	return runes
}
