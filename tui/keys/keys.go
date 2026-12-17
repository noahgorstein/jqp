// Package keys has the actions keys are bound to, their default keys, and
// the bindings a user sets in place of them.
package keys

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
)

// Map binds keys to every action. Global actions work everywhere, query
// actions in the query box, which gets keys first, and panel actions in the
// input and output panels.
type Map struct {
	// Global.
	Quit            key.Binding
	NextSection     key.Binding
	PrevSection     key.Binding
	Back            key.Binding
	Submit          key.Binding
	SaveOutput      key.Binding
	CopyQuery       key.Binding
	ToggleInput     key.Binding
	ToggleWrap      key.Binding
	SearchHistory   key.Binding
	ToggleRunOnType key.Binding

	// Query box.
	PrevQuery        key.Binding
	NextQuery        key.Binding
	AcceptCompletion key.Binding
	NextCompletion   key.Binding
	PrevCompletion   key.Binding

	// Panels.
	ScrollUp     key.Binding
	ScrollDown   key.Binding
	ScrollLeft   key.Binding
	ScrollRight  key.Binding
	PageUp       key.Binding
	PageDown     key.Binding
	HalfPageUp   key.Binding
	HalfPageDown key.Binding
	Top          key.Binding
	Bottom       key.Binding
}

func bind(keys ...string) key.Binding {
	return key.NewBinding(key.WithKeys(keys...))
}

// Default returns the keys jqp has unless they are set otherwise.
func Default() Map {
	return Map{
		Quit:            bind("ctrl+c"),
		NextSection:     bind("tab"),
		PrevSection:     bind("shift+tab"),
		Back:            bind("esc"),
		Submit:          bind("enter"),
		SaveOutput:      bind("ctrl+s"),
		CopyQuery:       bind("ctrl+y"),
		ToggleInput:     bind("ctrl+t"),
		ToggleWrap:      bind("ctrl+o"),
		SearchHistory:   bind("ctrl+r"),
		ToggleRunOnType: bind("ctrl+l"),

		PrevQuery:        bind("up"),
		NextQuery:        bind("down"),
		AcceptCompletion: bind("right", "ctrl+f"),
		NextCompletion:   bind("ctrl+n"),
		PrevCompletion:   bind("ctrl+p"),

		ScrollUp:     bind("up", "k"),
		ScrollDown:   bind("down", "j"),
		ScrollLeft:   bind("left", "h"),
		ScrollRight:  bind("right", "l"),
		PageUp:       bind("pgup", "b"),
		PageDown:     bind("pgdown", "space", "f"),
		HalfPageUp:   bind("ctrl+u", "u"),
		HalfPageDown: bind("ctrl+d", "d"),
		Top:          bind("g", "home"),
		Bottom:       bind("G", "end"),
	}
}

type scope int

const (
	global scope = iota
	// query actions take their keys in the query box before global ones.
	query
	// accept takes its keys before global ones only while a completion
	// shows, and before editing ones only at the end of the query.
	accept
	panel
	// editing is the query box's own keys for editing the query.
	editing
	// history is the history search's own keys.
	history
)

// clashes are the scopes whose actions can't share a key.
var clashes = map[[2]scope]bool{
	{global, global}: true, {query, query}: true, {panel, panel}: true,
	{global, query}: true, {global, panel}: true, {global, editing}: true, {global, history}: true,
	{query, accept}: true, {query, editing}: true,
}

type action struct {
	name    string
	scope   scope
	binding *key.Binding
}

// actions lists the actions by the names the config uses.
func (m *Map) actions() []action {
	return []action{
		{"quit", global, &m.Quit},
		{"nextSection", global, &m.NextSection},
		{"prevSection", global, &m.PrevSection},
		{"back", global, &m.Back},
		{"submit", global, &m.Submit},
		{"saveOutput", global, &m.SaveOutput},
		{"copyQuery", global, &m.CopyQuery},
		{"toggleInput", global, &m.ToggleInput},
		{"toggleWrap", global, &m.ToggleWrap},
		{"searchHistory", global, &m.SearchHistory},
		{"toggleRunOnType", global, &m.ToggleRunOnType},
		{"prevQuery", query, &m.PrevQuery},
		{"nextQuery", query, &m.NextQuery},
		{"acceptCompletion", accept, &m.AcceptCompletion},
		{"nextCompletion", query, &m.NextCompletion},
		{"prevCompletion", query, &m.PrevCompletion},
		{"scrollUp", panel, &m.ScrollUp},
		{"scrollDown", panel, &m.ScrollDown},
		{"scrollLeft", panel, &m.ScrollLeft},
		{"scrollRight", panel, &m.ScrollRight},
		{"pageUp", panel, &m.PageUp},
		{"pageDown", panel, &m.PageDown},
		{"halfPageUp", panel, &m.HalfPageUp},
		{"halfPageDown", panel, &m.HalfPageDown},
		{"top", panel, &m.Top},
		{"bottom", panel, &m.Bottom},
	}
}

// Set binds the keys in bindings, by action name, in place of the default
// ones; no keys unbinds an action. Names are matched ignoring case, as the
// config's keys are. It is an error to name an action that doesn't exist,
// to bind a key to two actions that would both take it, or to bind a global
// action to a key that types a character, which typing a query would take.
func (m *Map) Set(bindings map[string][]string) error {
	actions := m.actions()
	for _, name := range slices.Sorted(maps.Keys(bindings)) {
		keys := bindings[name]
		i := slices.IndexFunc(actions, func(a action) bool { return strings.EqualFold(a.name, name) })
		if i < 0 {
			return fmt.Errorf("keys: no action %q; the actions are %s", name, names(actions))
		}
		*actions[i].binding = bind(keys...)
		if len(keys) == 0 {
			actions[i].binding.SetEnabled(false)
		}
	}
	if !m.Quit.Enabled() {
		return errors.New("keys: quit needs a key, or jqp can't be quit")
	}
	return check(append(append(actions, editingKeys()...), action{"searching history", history, &historyKeys}))
}

// historyKeys are the keys the history search moves through queries with.
var historyKeys = bind("up", "down", "ctrl+p", "ctrl+n")

// editingKeys are the query box's keys for editing the query, which it takes
// before global actions get them.
func editingKeys() []action {
	k := textinput.DefaultKeyMap()
	var actions []action
	for _, b := range []key.Binding{
		k.CharacterForward, k.CharacterBackward, k.WordForward, k.WordBackward,
		k.DeleteWordBackward, k.DeleteWordForward, k.DeleteAfterCursor, k.DeleteBeforeCursor,
		k.DeleteCharacterBackward, k.DeleteCharacterForward, k.LineStart, k.LineEnd, k.Paste,
	} {
		actions = append(actions, action{"editing the query", editing, &b})
	}
	return actions
}

func names(actions []action) string {
	var s []string
	for _, a := range actions {
		s = append(s, a.name)
	}
	return strings.Join(s, ", ")
}

// check finds keys misspelled, keys that would type a character bound to
// global actions, and keys bound twice to actions that would both take
// them, as clashes lists.
func check(actions []action) error {
	bound := map[string][]action{}
	for _, a := range actions {
		for _, k := range a.binding.Keys() {
			if err := checkKey(a, k, bound[k]); err != nil {
				return err
			}
			bound[k] = append(bound[k], a)
		}
	}
	return nil
}

// checkKey checks binding k to a, with k bound to others already.
func checkKey(a action, k string, others []action) error {
	if !keyName.MatchString(k) {
		return fmt.Errorf("keys: %s: no key %q; write keys like ctrl+a, alt+shift+left, pgdown or G", a.name, k)
	}
	if a.scope == global && types(k) {
		return fmt.Errorf("keys: %s: %q would be typed into the query; use a key with ctrl or alt", a.name, k)
	}
	if i := slices.IndexFunc(others, func(b action) bool { return clash(a.scope, b.scope) }); i >= 0 {
		return fmt.Errorf("keys: %q is bound to both %s and %s", k, others[i].name, a.name)
	}
	return nil
}

func clash(a, b scope) bool {
	return clashes[[2]scope{a, b}] || clashes[[2]scope{b, a}]
}

// keyName matches keys as bubbletea names them: modifiers in its order,
// then a character or a named key.
var keyName = regexp.MustCompile(`^(ctrl\+)?(alt\+)?(shift\+)?(meta\+)?(hyper\+)?(super\+)?` +
	`(.|enter|tab|backspace|esc|space|up|down|left|right|begin|find|insert|delete|select|pgup|pgdown|home|end|f[1-9][0-9]?)$`)

// types reports whether k types a character.
func types(k string) bool {
	return k == "space" || utf8.RuneCountInString(k) == 1
}

// Label is how the help shows the first key of b, or "" if b is unbound.
func Label(b key.Binding) string {
	if !b.Enabled() || len(b.Keys()) == 0 {
		return ""
	}
	k := b.Keys()[0]
	if arrow, ok := arrows[k]; ok {
		return arrow
	}
	return k
}

var arrows = map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→"}
