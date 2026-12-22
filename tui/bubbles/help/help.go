package help

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
)

type Bubble struct {
	state          state.State
	help           help.Model
	keys           keys.Map
	Styles         Styles
	showInputPanel bool
	completion     bool
	wrap           bool
	runOnType      bool
}

func New(jqtheme theme.Theme) Bubble {
	styles := DefaultStyles()
	model := help.New()
	model.Styles.ShortKey = styles.helpKeyStyle.Foreground(jqtheme.Primary)
	model.Styles.ShortDesc = styles.helpTextStyle.Foreground(jqtheme.Secondary)
	model.Styles.ShortSeparator = styles.helpSeparatorStyle.Foreground(jqtheme.Inactive)

	return Bubble{
		state:          state.Query,
		Styles:         styles,
		help:           model,
		keys:           keys.Default(),
		showInputPanel: true, // Default to showing input panel
		wrap:           true,
	}
}

//nolint:revive // switch statement complexity is acceptable here
func (b Bubble) collectHelpBindings() []key.Binding {
	k := b.keys
	toggleText := "show input panel"
	if b.showInputPanel {
		toggleText = "hide input panel"
	}
	wrapText := "wrap lines"
	if b.wrap {
		wrapText = "unwrap lines"
	}
	section := item(k.NextSection, "section")
	copyQuery := item(k.CopyQuery, "copy query")
	toggle := item(k.ToggleInput, toggleText)
	save := item(k.SaveOutput, "save output")

	var bindings []key.Binding
	switch b.state {
	case state.Query:
		if b.completion {
			bindings = append(bindings, item(k.AcceptCompletion, "complete"))
		}
		runText := "run as you type"
		if b.runOnType {
			runText = "run on enter"
		}
		bindings = append(bindings, item(k.Submit, "submit query"), item(k.ToggleRunOnType, runText),
			item(k.SearchHistory, "search history"), section, copyQuery, toggle, save)
	case state.Running:
		bindings = append(bindings, item(k.Quit, "abort running query"))
	case state.Input, state.Output:
		bindings = append(bindings, section, pair(k.ScrollUp, k.ScrollDown, "scroll"),
			pair(k.HalfPageUp, k.HalfPageDown, "page up/down"), pair(k.Top, k.Bottom, "top/bottom"),
			item(k.ToggleWrap, wrapText), copyQuery, toggle, save)
	case state.Save:
		bindings = append(bindings, item(k.Back, "back"))
	case state.History:
		bindings = append(bindings, item(k.Submit, "pick query"), item(k.Back, "back to query"))
	default:
		// No additional bindings for unknown states
	}
	return bindings
}

// SetRunOnType labels the run on type key with what pressing it does next.
func (b *Bubble) SetRunOnType(on bool) {
	b.runOnType = on
}

// SetKeys sets the keys the help shows.
func (b *Bubble) SetKeys(m keys.Map) {
	b.keys = m
}

func (b *Bubble) SetWidth(width int) {
	b.Styles.helpbarStyle = b.Styles.helpbarStyle.Width(width - 1)
}

func (Bubble) Init() tea.Cmd {
	return nil
}

func (b Bubble) View() string {
	return b.Styles.helpbarStyle.Render(b.help.ShortHelpView(b.collectHelpBindings()))
}

func (b *Bubble) SetState(mode state.State) {
	b.state = mode
}

// SetCompletionShown says whether a key completion shows in the query box,
// for the help to say how to accept it.
func (b *Bubble) SetCompletionShown(shown bool) {
	b.completion = shown
}

func (b *Bubble) SetInputPanelVisibility(visible bool) {
	b.showInputPanel = visible
}

// SetWrap labels the wrap key with what pressing it does next.
func (b *Bubble) SetWrap(on bool) {
	b.wrap = on
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var cmd tea.Cmd

	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		b.SetWidth(msg.Width)
	}

	return b, tea.Batch(cmd)
}
