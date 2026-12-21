package jqplayground

import (
	"io"
	"os"
	"time"

	"github.com/noahgorstein/jqp/tui/bubbles/fileselector"
	"github.com/noahgorstein/jqp/tui/bubbles/help"
	"github.com/noahgorstein/jqp/tui/bubbles/historysearch"
	"github.com/noahgorstein/jqp/tui/bubbles/inputdata"
	"github.com/noahgorstein/jqp/tui/bubbles/output"
	"github.com/noahgorstein/jqp/tui/bubbles/queryinput"
	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/bubbles/statusbar"
	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
)

func (b Bubble) GetState() state.State {
	return b.state
}

type Bubble struct {
	width            int
	height           int
	workingDirectory string
	state            state.State
	queryinput       queryinput.Bubble
	inputdata        inputdata.Bubble
	output           output.Bubble
	help             help.Bubble
	statusbar        statusbar.Bubble
	fileselector     fileselector.Bubble
	historysearch    historysearch.Bubble
	keys             keys.Map
	// keyValues are the input values keys are completed from, for the input
	// as it is.
	keyValues    *inputValues
	results      []byte
	resultChunks []resultChunk
	// failed counts the kept input lines the query failed on.
	failed         int
	cancel         func()
	theme          theme.Theme
	indent         int
	mouse          bool
	ExitMessage    string
	isJSONLines    bool
	showInputPanel bool
	// noWrap is set while long lines are cut at the panels' edge instead of
	// wrapped.
	noWrap  bool
	input   io.Reader
	chunks  chan []byte
	pending []byte
	// inLongLine is set while the rest of an NDJSON line too long to keep
	// is arriving, to be skipped.
	inLongLine bool
	inputDone  bool
	live       bool
	// paused is set once jqp had to wait for input after the first, as for
	// a live stream; gotInput once any input arrived.
	paused   bool
	gotInput bool
	// query is the query whose results are shown, and queriedTo the input
	// offset they cover up to; new NDJSON lines past it get the same query.
	query     string
	queriedTo int
	// runOnType is set while the query runs as it is typed; lastRun is the
	// last query run, with enter or as it was typed.
	runOnType bool
	lastRun   string
	// gen numbers query runs; only the latest run's results are used.
	gen int
	// scan decides the input's format.
	scan formatScan
	// dragging is the panel whose scrollbar is being dragged, if dragOn.
	dragging state.State
	dragOn   bool
	// sideways is set when the drag is on the bottom border's thumb.
	sideways bool
}

// SetKeys sets the keys bound to each action.
func (b *Bubble) SetKeys(m keys.Map) {
	b.keys = m
	b.queryinput.SetKeys(m)
	b.inputdata.SetKeys(m)
	b.output.SetKeys(m)
	b.help.SetKeys(m)
}

// LoadHistory reads the queries kept in path and keeps new ones there.
func (b *Bubble) LoadHistory(path string) {
	b.queryinput.LoadHistory(path)
}

// Results returns the output of the query whose results are shown.
func (b Bubble) Results() []byte {
	return b.results
}

// New returns a playground that reads input in the background. maxLines caps
// how many NDJSON lines are kept, dropping the oldest; 0 keeps them all.
func New(input io.Reader, filename string, query string, jqtheme theme.Theme, indent, maxLines int, mouse bool) (Bubble, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return Bubble{}, err
	}

	sb := statusbar.New(jqtheme)
	sb.StatusMessageLifetime = time.Second * 10
	fs := fileselector.New(jqtheme)

	fs.SetInput(workingDirectory)

	inputData, err := inputdata.New(filename, jqtheme, indent, maxLines)
	if err != nil {
		return Bubble{}, err
	}
	queryInput := queryinput.New(jqtheme)
	if query != "" {
		queryInput.SetQuery(query)
	}

	b := Bubble{
		workingDirectory: workingDirectory,
		state:            state.Loading,
		queryinput:       queryInput,
		inputdata:        inputData,
		output:           output.New(jqtheme),
		help:             help.New(jqtheme),
		statusbar:        sb,
		fileselector:     fs,
		historysearch:    historysearch.New(jqtheme),
		keys:             keys.Default(),
		theme:            jqtheme,
		indent:           indent,
		mouse:            mouse,
		showInputPanel:   true,
		input:            input,
		chunks:           make(chan []byte),
	}
	return b, nil
}
