package jqplayground

import (
	"bytes"
	"encoding/json"
	"errors"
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

// maxInputBatch ends a batch early, so fast input is read at the pace jqp
// handles it instead of being held in memory a batch at a time.
const maxInputBatch = 4 << 20

// inputMsg carries the input read since the last inputMsg.
type inputMsg struct {
	data []byte
	eof  bool
	// idle is set when jqp had to wait for this input, which a piped file,
	// read faster than jqp handles it, doesn't make it do, but a live
	// stream such as `tail -f` does.
	idle bool
}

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
		data, ok, waited := receive(chunks)
		if !ok {
			return inputMsg{eof: true}
		}
		msg := collectInput(data, chunks)
		msg.idle = waited
		return msg
	}
}

// receive returns the next chunk, and whether it had to wait for it.
func receive(chunks <-chan []byte) (data []byte, ok, waited bool) {
	select {
	case data, ok = <-chunks:
		return data, ok, false
	default:
	}
	data, ok = <-chunks
	return data, ok, true
}

// collectInput adds what arrives on chunks to data until inputBatchDelay
// passes, data reaches maxInputBatch or the input ends.
func collectInput(data []byte, chunks <-chan []byte) inputMsg {
	timeout := time.After(inputBatchDelay)
	for len(data) < maxInputBatch {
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
	return inputMsg{data: data}
}

// handleInput shows input as it arrives. NDJSON is shown line by line (for
// example `tail -f app.log | jqp`), leaving out lines that aren't JSON;
// anything else is shown once the input ends.
func (b *Bubble) handleInput(msg inputMsg, cmds *[]tea.Cmd) {
	b.noteInput(msg)
	b.inputdata.Loading()
	b.pending = append(b.pending, b.skipLongLine(msg.data)...)
	ready := b.pending
	if !msg.eof {
		ready = ready[:bytes.LastIndexByte(ready, '\n')+1]
	}
	if !b.isJSONLines && !b.detectFormat(ready, msg.eof, cmds) {
		return
	}
	b.followIfLive(msg)
	b.pending = b.pending[len(ready):]
	b.dropLongLine()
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
		b.handleInvalidInput(cmds, "Data is not valid JSON or NDJSON")
		return false
	}
	b.skipText(ready)
	b.keepReading(cmds)
	return false
}

// skipText lets go of input with no JSON that can't start a JSON document,
// counting its lines as skipped, so waiting for JSON doesn't fill memory.
func (b *Bubble) skipText(ready []byte) {
	b.scan.recheckDocument(ready)
	if !b.scan.noJSON() {
		return
	}
	b.inputdata.Skip(b.scan.before)
	b.pending = bytes.Clone(b.pending[len(ready):])
	b.scan = formatScan{started: true, dropped: b.scan.dropped + b.scan.before}
}

// maxLineBytes is the longest NDJSON line kept. A longer one is skipped as
// it arrives, so input that never ends a line doesn't fill memory.
const maxLineBytes = 64 << 20

// skipLongLine returns data without the rest of a line being skipped.
func (b *Bubble) skipLongLine(data []byte) []byte {
	if !b.inLongLine {
		return data
	}
	i := bytes.IndexByte(data, '\n')
	if i < 0 {
		return nil
	}
	b.inLongLine = false
	return data[i+1:]
}

// dropLongLine lets go of an unfinished NDJSON line longer than
// maxLineBytes, counting it as skipped, and skips the rest of it.
func (b *Bubble) dropLongLine() {
	if len(b.pending) <= maxLineBytes {
		return
	}
	b.pending, b.inLongLine = nil, true
	b.inputdata.Skip(1)
}

// noJSONAfter is how many lines of input are held while no JSON arrives.
const noJSONAfter = 1000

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
	// started is set at the first non-blank line, and document if that
	// line could start a JSON document spread over lines.
	started, document bool
	// dropped counts the lines skipText let go of.
	dropped int
	// rechecked is set once recheckDocument has run.
	rechecked bool
}

func (s *formatScan) add(data []byte) {
	for line := range bytes.Lines(data) {
		s.scanned += len(line)
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			s.document = s.document || !s.started && startsDocument(trimmed)
			s.started = true
			s.count(line, trimmed)
		}
	}
}

func (s *formatScan) count(line, trimmed []byte) {
	_, valid := utils.JSONInLine(trimmed)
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
// doesn't stop a stream from showing, or noJSONAfter lines have some JSON
// and can't be a JSON document. At the end of the input, one JSON
// document spread over lines is not NDJSON.
func (s formatScan) isJSONLines(data []byte, eof bool) bool {
	if eof && s.lines() > 1 && utils.IsValidJSON(data) == nil {
		return false
	}
	return s.found && s.mostlyJSON()
}

// mostlyJSON reports whether at least half the lines from the first JSON
// line on are JSON, or enough lines arrived to stop waiting for that.
func (s formatScan) mostlyJSON() bool { return s.kept >= s.skipped || s.waited() }

func (s formatScan) lines() int { return s.before + s.kept + s.skipped }

// waited reports whether noJSONAfter lines arrived that can't be the start
// of a JSON document.
func (s formatScan) waited() bool { return s.dropped+s.lines() >= noJSONAfter && !s.document }

// noJSON reports whether noJSONAfter lines of input have no JSON, and can't
// be the start of a JSON document.
func (s formatScan) noJSON() bool {
	return s.waited() && !s.found
}

// startsDocument reports whether line could be the first line of a JSON
// document: it is the start of valid JSON, cut off, and not a whole value.
func startsDocument(line []byte) bool {
	return !json.Valid(line) && validPrefix(line)
}

// validPrefix reports whether data is the start of JSON: it has no syntax
// error, though it may be cut off.
func validPrefix(data []byte) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	for {
		_, err := d.Token()
		if err != nil {
			return errors.Is(err, io.EOF)
		}
	}
}

// recheckDocument clears document once noJSONAfter lines arrived that
// aren't the start of JSON after all, such as `{` followed by text, so the
// text is let go of like other text. Only those lines are read, once.
func (s *formatScan) recheckDocument(data []byte) {
	if !s.document || s.rechecked || s.lines() < noJSONAfter {
		return
	}
	s.rechecked = true
	s.document = validPrefix(firstLines(data, noJSONAfter))
}

// firstLines returns the first n lines of data.
func firstLines(data []byte, n int) []byte {
	end := 0
	for line := range bytes.Lines(data) {
		if end, n = end+len(line), n-1; n == 0 {
			break
		}
	}
	return data[:end]
}

// noteInput records whether the input ended, and whether jqp had to wait
// for it after the first input, which it always waits for.
func (b *Bubble) noteInput(msg inputMsg) {
	b.inputDone = msg.eof
	b.paused = b.paused || msg.idle && b.gotInput
	b.gotInput = true
}

// followIfLive makes both panels follow new input once NDJSON arrives and
// jqp has had to wait for input, as in `tail -f app.log | jqp`. The wait may
// come before the input is known to be NDJSON, as when it starts with
// text. Scrolling up stops it.
func (b *Bubble) followIfLive(msg inputMsg) {
	if b.live || !b.paused || msg.eof || !b.isJSONLines {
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
	b.keyValues = nil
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
