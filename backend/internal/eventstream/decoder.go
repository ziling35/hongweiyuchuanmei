// Package eventstream decodes the event and data fields of upstream SSE responses.
package eventstream

import (
	"bytes"
	"strings"
)

// Decoder belongs to one response. A blank line dispatches an event; Close
// dispatches the trailing event that upstreams leave unterminated when they
// close the connection without a final blank line, so a terminal frame is not
// silently dropped.
type Decoder struct {
	line    bytes.Buffer
	afterCR bool
	started bool
	event   string
	data    []string
}

func (d *Decoder) Feed(chunk []byte, emit func(event, data string)) {
	for len(chunk) > 0 {
		if d.afterCR {
			d.afterCR = false
			if chunk[0] == '\n' {
				chunk = chunk[1:]
				continue
			}
		}
		end := bytes.IndexAny(chunk, "\r\n")
		if end < 0 {
			d.line.Write(chunk)
			return
		}
		d.line.Write(chunk[:end])
		d.afterCR = chunk[end] == '\r'
		chunk = chunk[end+1:]
		line := d.line.String()
		d.line.Reset()
		d.readLine(line, emit)
	}
}

// Close dispatches the event still waiting for its blank line and resets the
// decoder. Call it once at EOF and discard the decoder afterwards.
func (d *Decoder) Close(emit func(event, data string)) {
	if d.line.Len() > 0 {
		line := d.line.String()
		d.line.Reset()
		d.readLine(line, emit)
	}
	d.dispatch(emit)
	*d = Decoder{}
}

func (d *Decoder) readLine(line string, emit func(event, data string)) {
	if !d.started {
		line = strings.TrimPrefix(line, "\uFEFF")
		d.started = true
	}
	if line == "" {
		d.dispatch(emit)
		return
	}
	field, value, _ := strings.Cut(line, ":")
	switch field {
	case "data":
		d.data = append(d.data, strings.TrimPrefix(value, " "))
	case "event":
		d.event = strings.TrimPrefix(value, " ")
	}
}

// dispatch emits the accumulated data and clears the pending event. Blocks
// that carry no data line (comments, bare event names) are dropped.
func (d *Decoder) dispatch(emit func(event, data string)) {
	if len(d.data) > 0 {
		emit(d.event, strings.Join(d.data, "\n"))
	}
	d.event, d.data = "", nil
}
