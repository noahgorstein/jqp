package statusbar

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/noahgorstein/jqp/tui/theme"
)

type Bubble struct {
	styles                styles
	StatusMessageLifetime time.Duration
	statusMessage         string
	// messageID numbers status messages, so only the latest one's timeout
	// hides it.
	messageID int
	// queryFailure is set while the message shown says why a query failed.
	queryFailure bool
}

func (Bubble) Init() tea.Cmd {
	return nil
}

func (b Bubble) View() string {
	return b.styles.containerStyle.Render(b.statusMessage)
}

func (b *Bubble) SetSize(width int) {
	b.styles.containerStyle = b.styles.containerStyle.Width(width)
}

func (b Bubble) Update(msg tea.Msg) (Bubble, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case statusMessageTimeoutMsg:
		if msg.id == b.messageID {
			b.statusMessage = ""
		}
	case tea.WindowSizeMsg:
		b.SetSize(msg.Width)
	default:
	}
	return b, tea.Batch(cmd)
}

func New(jqtheme theme.Theme) Bubble {
	styles := defaultStyles()
	styles.successMessageStyle = styles.successMessageStyle.Foreground(jqtheme.Success)
	styles.errorMessageStyle = styles.errorMessageStyle.Foreground(jqtheme.Error)
	b := Bubble{
		styles: styles,
	}
	return b
}

type statusMessageTimeoutMsg struct {
	id int
}

func (b *Bubble) NewStatusMessage(s string, success bool) tea.Cmd {
	if success {
		b.statusMessage = b.styles.successMessageStyle.Render(s)
	} else {
		b.statusMessage = b.styles.errorMessageStyle.Render(s)
	}

	// Each message's timeout ends after the message's lifetime; a newer
	// message's ID makes an older timeout do nothing.
	b.queryFailure = false
	b.messageID++
	id := b.messageID
	return tea.Tick(b.StatusMessageLifetime, func(time.Time) tea.Msg {
		return statusMessageTimeoutMsg{id}
	})
}

// NewQueryFailure shows why a query failed, until ClearQueryFailure.
func (b *Bubble) NewQueryFailure(s string) tea.Cmd {
	cmd := b.NewStatusMessage(s, false)
	b.queryFailure = true
	return cmd
}

// ClearQueryFailure takes away the message shown if it says why a query
// failed, leaving any other message.
func (b *Bubble) ClearQueryFailure() {
	if b.queryFailure {
		b.statusMessage, b.queryFailure = "", false
	}
}
