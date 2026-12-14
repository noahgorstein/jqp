package utils

import (
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// Scroll updates a panel's viewport with msg, adding g/home and G/end to jump
// to the top or bottom. It reports whether the panel should follow new
// content: only after G/end, until the panel is scrolled up again.
func Scroll(v *viewport.Model, msg tea.Msg, follow bool) (tea.Cmd, bool) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "g", "home":
			v.GotoTop()
			return nil, false
		case "G", "end":
			v.GotoBottom()
			return nil, true
		}
	}
	var cmd tea.Cmd
	*v, cmd = v.Update(msg)
	return cmd, follow && v.AtBottom()
}
