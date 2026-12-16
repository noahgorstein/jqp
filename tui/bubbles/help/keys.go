package help

import "charm.land/bubbles/v2/key"

type keyMap struct {
	section     key.Binding
	back        key.Binding
	submit      key.Binding
	abort       key.Binding
	navigate    key.Binding
	page        key.Binding
	jump        key.Binding
	save        key.Binding
	copyQuery   key.Binding
	toggleInput key.Binding
	complete    key.Binding
	wrap        key.Binding
	history     key.Binding
	pick        key.Binding
	toQuery     key.Binding
}

var keys = keyMap{
	section: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "section")),
	back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back")),
	submit: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "submit query")),
	abort: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "abort running query")),
	navigate: key.NewBinding(
		key.WithKeys("↑↓"),
		key.WithHelp("↑↓", "scroll")),
	page: key.NewBinding(
		key.WithKeys("ctrl+u/ctrl+d"),
		key.WithHelp("ctrl+u/ctrl+d", "page up/down")),
	jump: key.NewBinding(
		key.WithKeys("g/G"),
		key.WithHelp("g/G", "top/bottom")),
	save: key.NewBinding(
		key.WithKeys("ctrl+s"),
		key.WithHelp("ctrl+s", "save output")),
	history: key.NewBinding(
		key.WithKeys("ctrl+r"),
		key.WithHelp("ctrl+r", "search history")),
	pick: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "pick query")),
	toQuery: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back to query")),
	copyQuery: key.NewBinding(
		key.WithKeys("ctrl+y"),
		key.WithHelp("ctrl+y", "copy query")),
	complete: key.NewBinding(
		key.WithKeys("right", "ctrl+f"),
		key.WithHelp("→", "complete")),
	toggleInput: key.NewBinding(
		key.WithKeys("ctrl+t"),
		key.WithHelp("ctrl+t", "toggle input panel")),
	wrap: key.NewBinding(
		key.WithKeys("ctrl+o"),
		key.WithHelp("ctrl+o", "unwrap lines")),
}
