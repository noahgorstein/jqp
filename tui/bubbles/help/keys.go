package help

import (
	"charm.land/bubbles/v2/key"

	"github.com/noahgorstein/jqp/tui/keys"
)

// item is b as the help shows it: its first key, and desc.
func item(b key.Binding, desc string) key.Binding {
	h := key.NewBinding(key.WithKeys(b.Keys()...), key.WithHelp(keys.Label(b), desc))
	h.SetEnabled(b.Enabled())
	return h
}

// pair is a and b as one item, such as ↑/↓ for scrolling up and down.
func pair(a, b key.Binding, desc string) key.Binding {
	label := keys.Label(a) + "/" + keys.Label(b)
	switch {
	case !a.Enabled():
		label = keys.Label(b)
	case !b.Enabled():
		label = keys.Label(a)
	default:
		// Both are bound.
	}
	h := key.NewBinding(key.WithKeys(append(a.Keys(), b.Keys()...)...), key.WithHelp(label, desc))
	h.SetEnabled(a.Enabled() || b.Enabled())
	return h
}
