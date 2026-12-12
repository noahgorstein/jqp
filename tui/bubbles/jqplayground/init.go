package jqplayground

import (
	tea "charm.land/bubbletea/v2"

	"github.com/noahgorstein/jqp/tui/utils"
)

// invalidInputMsg signals that the user's data is not valid JSON or NDJSON
type invalidInputMsg struct{}

type setupMsg struct {
	isJSONLines bool
}

// initialQueryMsg represents a message containing an initial query string to execute when
// the app is loaded.
type initialQueryMsg struct {
	query string
}

func setupCmd(isJSONLines bool) tea.Cmd {
	return func() tea.Msg {
		return setupMsg{isJSONLines: isJSONLines}
	}
}

// initialQueryCmd creates a command that returns an initialQueryMsg with the provided query string.
func initialQueryCmd(query string) tea.Cmd {
	return func() tea.Msg {
		return initialQueryMsg{query: query}
	}
}

func (b Bubble) Init() tea.Cmd {
	var cmds []tea.Cmd

	// validate input data
	//
	// When streaming from stdin the input may start empty (e.g. an empty file
	// being tailed), so allow that and wait for the first line to arrive
	// instead of failing immediately.
	inputJSON := b.inputdata.GetInputJSON()
	var isJSONLines bool
	if len(inputJSON) == 0 && b.stdinReader != nil {
		isJSONLines = false
	} else {
		var err error
		_, isJSONLines, err = utils.IsValidInput(inputJSON)
		if err != nil {
			return func() tea.Msg {
				return invalidInputMsg{}
			}
		}
	}

	// initialize rest of app
	setup := []tea.Cmd{b.queryinput.Init(), b.inputdata.Init(isJSONLines), setupCmd(isJSONLines)}
	// When streaming from an empty seed there is nothing to query yet; the
	// first line arriving from stdin will trigger the initial query.
	if b.queryinput.GetInputValue() != "" && !(b.stdinReader != nil && len(inputJSON) == 0) {
		setup = append(setup, initialQueryCmd(b.queryinput.GetInputValue()))
	}
	cmds = append(cmds, tea.Sequence(setup...))

	// When streaming from stdin, keep reading lines in the background so the
	// frontend renders in realtime instead of waiting for EOF.
	if b.stdinReader != nil {
		cmds = append(cmds, readStdinLineCmd(b.stdinReader))
	}
	return tea.Batch(cmds...)
}
