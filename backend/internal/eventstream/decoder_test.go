package eventstream

import (
	"testing"
)

func TestDecoderDispatchesOnBlankLine(t *testing.T) {
	var decoder Decoder
	var events []string
	emit := func(event, data string) { events = append(events, event+"|"+data) }
	decoder.Feed([]byte("event: message_stop\ndata: {}\n\n"), emit)
	decoder.Close(emit)
	if len(events) != 1 || events[0] != "message_stop|{}" {
		t.Fatalf("events = %v", events)
	}
}

// 上游在最后一个事件后不发空行就关闭连接时，Close 必须补派发，否则终止帧会被丢掉。
func TestDecoderCloseDispatchesUnterminatedTail(t *testing.T) {
	for _, tail := range []string{
		`data: {"type":"message_stop"}`,
		"data: {\"type\":\"message_stop\"}\n",
		"data: {\"type\":\"message_stop\"}\r",
		"data: {\"type\":\"message_stop\"}\r\n",
	} {
		var decoder Decoder
		var events []string
		emit := func(event, data string) { events = append(events, event+"|"+data) }
		decoder.Feed([]byte("data: first\n\n"+tail), emit)
		decoder.Close(emit)
		if len(events) != 2 || events[1] != `|{"type":"message_stop"}` {
			t.Fatalf("%q events = %v", tail, events)
		}
	}
}

func TestDecoderJoinsDataLinesAndDropsBlockWithoutData(t *testing.T) {
	var decoder Decoder
	var events []string
	emit := func(event, data string) { events = append(events, event+"|"+data) }
	decoder.Feed([]byte("\uFEFF: ping\n\nevent: delta\ndata: a\ndata: b"), emit)
	decoder.Close(emit)
	if len(events) != 1 || events[0] != "delta|a\nb" {
		t.Fatalf("events = %v", events)
	}
}
