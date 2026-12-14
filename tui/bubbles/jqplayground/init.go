package jqplayground

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/noahgorstein/jqp/tui/bubbles/inputdata"
	"github.com/noahgorstein/jqp/tui/bubbles/state"
	"github.com/noahgorstein/jqp/tui/utils"
)

// inputBatchDelay is how long to keep collecting input once some arrives, so
// a busy stream redraws a few times a second instead of on every read.
const inputBatchDelay = 200 * time.Millisecond

// inputMsg carries the input read since the last inputMsg.
type inputMsg struct {
	data []byte
	eof  bool
	// idle is set when jqp waited at least liveAfter for this input, which a
	// file never makes it do, but a live stream such as `tail -f` does.
	idle bool
}

const liveAfter = 50 * time.Millisecond

func (b Bubble) Init() tea.Cmd {
	go readInput(b.input, b.chunks)
	return tea.Batch(b.queryinput.Init(), waitForInput(b.chunks))
}

// readInput sends what it reads from r to chunks, and closes chunks when r ends.
// ponytail: a read error ends the input like EOF does; what was read so far
// is still validated, so truncated input is reported as invalid.
func readInput(r io.Reader, chunks chan<- []byte) {
	defer close(chunks)
	for {
		buf := make([]byte, 64*1024)
		n, err := r.Read(buf)
		if n > 0 {
			chunks <- buf[:n]
		}
		if err != nil {
			return
		}
	}
}

// waitForInput waits for input, then collects more for inputBatchDelay.
func waitForInput(chunks <-chan []byte) tea.Cmd {
	return func() tea.Msg {
		start := time.Now()
		data, ok := <-chunks
		if !ok {
			return inputMsg{eof: true}
		}
		msg := collectInput(data, chunks)
		msg.idle = time.Since(start) >= liveAfter
		return msg
	}
}

// collectInput adds what arrives on chunks to data until inputBatchDelay
// passes or the input ends.
func collectInput(data []byte, chunks <-chan []byte) inputMsg {
	timeout := time.After(inputBatchDelay)
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				return inputMsg{data: data, eof: true}
			}
			data = append(data, chunk...)
		case <-timeout:
			return inputMsg{data: data}
		}
	}
}

// handleInput shows input as it arrives. NDJSON is shown line by line (for
// example `tail -f app.log | jqp`), leaving out lines that aren't JSON;
// anything else is shown once the input ends.
func (b *Bubble) handleInput(msg inputMsg, cmds *[]tea.Cmd) {
	b.inputDone = msg.eof
	b.inputdata.Loading()
	b.pending = append(b.pending, msg.data...)
	ready := b.pending
	if !msg.eof {
		ready = ready[:bytes.LastIndexByte(ready, '\n')+1]
	}
	if !b.isJSONLines && !b.detectFormat(ready, msg.eof, cmds) {
		return
	}
	b.followIfLive(msg)
	b.pending = b.pending[len(ready):]
	if len(ready) == 0 {
		b.keepReading(cmds)
		return
	}
	*cmds = append(*cmds, b.inputdata.Append(ready, b.isJSONLines))
}

// detectFormat sets isJSONLines from the input so far and reports whether it
// can be shown yet. Other input than NDJSON is shown at its end if it is one
// JSON document, and ends the program if not.
func (b *Bubble) detectFormat(ready []byte, eof bool, cmds *[]tea.Cmd) bool {
	b.scan.add(ready[b.scan.scanned:])
	b.isJSONLines = b.scan.isJSONLines(ready, eof)
	if b.isJSONLines || (eof && utils.IsValidJSON(ready) == nil) {
		return true
	}
	if eof {
		b.handleInvalidInput(cmds)
	} else {
		b.keepReading(cmds)
	}
	return false
}

// formatScan counts the lines of input while its format is undecided,
// looking at each line once.
type formatScan struct {
	// scanned is how many bytes of pending were counted.
	scanned int
	// found is set at the first JSON line that isn't indented: lines inside
	// pretty-printed JSON are. before counts the lines before it, and kept
	// and skipped the JSON and other lines from it on.
	found                 bool
	before, kept, skipped int
}

func (s *formatScan) add(data []byte) {
	for line := range bytes.Lines(data) {
		s.scanned += len(line)
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			s.count(line, trimmed)
		}
	}
}

func (s *formatScan) count(line, trimmed []byte) {
	valid := json.Valid(trimmed)
	s.found = s.found || valid && trimmed[0] == line[0]
	if !s.found {
		s.before++
		return
	}
	if valid {
		s.kept++
	} else {
		s.skipped++
	}
}

// isJSONLines reports whether the input is NDJSON: from its first JSON line
// on, at least half its lines are JSON, so a banner or a stray log line
// doesn't stop a stream from showing. At the end of the input, one JSON
// document spread over lines is not NDJSON.
func (s formatScan) isJSONLines(data []byte, eof bool) bool {
	if eof && s.before+s.kept+s.skipped > 1 && utils.IsValidJSON(data) == nil {
		return false
	}
	return s.found && s.kept >= s.skipped
}

// followIfLive makes both panels follow new input the first time NDJSON
// arrives after a pause, as in `tail -f app.log | jqp`. Scrolling up stops it.
func (b *Bubble) followIfLive(msg inputMsg) {
	if b.live || !msg.idle || msg.eof || !b.isJSONLines {
		return
	}
	b.live = true
	b.inputdata.Follow()
	b.output.Follow()
}

func (b *Bubble) keepReading(cmds *[]tea.Cmd) {
	if !b.inputDone {
		*cmds = append(*cmds, waitForInput(b.chunks))
	}
}

// handleContent shows newly highlighted input, then reads more. The first
// content ends loading and runs the query given on the command line; later
// content runs the last query on the new lines.
func (b *Bubble) handleContent(msg inputdata.ContentMsg, cmds *[]tea.Cmd) {
	b.inputdata.AddContent(msg)
	b.dropOldResults()
	b.keepReading(cmds)
	if b.state != state.Loading {
		b.catchUp(cmds)
		return
	}
	b.state = state.Query
	if b.queryinput.GetInputValue() != "" {
		b.executeQuery(cmds)
	}
}
