package auth

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLibTVMCPEventFraming(t *testing.T) {
	for _, end := range []string{"\n", "\r\n", "\r"} {
		body := strings.Join([]string{"event: message", "data: {", `data: "id":1}`, "", ""}, end)
		raw, err := parseMCPSSE([]byte(body))
		var reply struct{ ID int }
		if err != nil || json.Unmarshal(raw, &reply) != nil || reply.ID != 1 {
			t.Errorf("%q: got %s, %v", end, raw, err)
		}
		// 末尾缺空行的最后一帧同样是完整回复，不能被丢掉。
		body = strings.Join([]string{"event: message", `data: {"id":1}`, "", `data: {"id":2}`}, end)
		if raw, err := parseMCPSSE([]byte(body)); err != nil || string(raw) != `{"id":2}` {
			t.Errorf("%q unterminated tail: got %s, %v", end, raw, err)
		}
	}
	raw, err := parseMCPSSE([]byte("{\"id\":1}\n{\"id\":2}"))
	if err != nil || string(raw) != `{"id":2}` {
		t.Fatalf("line-delimited JSON fallback: got %s, %v", raw, err)
	}
}
