package app

import (
	"strings"
	"testing"
)

func TestProviderSSEFraming(t *testing.T) {
	for _, end := range []string{"\n", "\r\n", "\r"} {
		parser := newStreamingAgentParser("chat-completion", nil)
		input := strings.Join([]string{"\uFEFF: heartbeat", "data: {", `data: "choices":[{"delta":{"content":"分镜"}}]}`, "", "data: [DONE]", "", ""}, end)
		for _, b := range []byte(input) {
			parser.consume("text/event-stream", []byte{b})
		}
		result, err := parser.result()
		if err != nil || result["text"] != "分镜" {
			t.Errorf("%q complete stream: %v, %v", end, result, err)
		}
		// 末尾缺空行的终止帧由 Close 补派发：链路是完整的，不能再判成中途断流。
		parser = newStreamingAgentParser("chat-completion", nil)
		parser.consume("text/event-stream", []byte(`data: {"choices":[{"delta":{"content":"ok"}}]}`+end+end+"data: [DONE]"+end))
		parser.flush()
		if result, err := parser.result(); err != nil || result["text"] != "ok" {
			t.Errorf("%q unterminated terminal frame rejected: %v, %v", end, result, err)
		}
		// 完全没有终止帧的流仍然必须失败，Close 不能把截断当成成功。
		parser = newStreamingAgentParser("chat-completion", nil)
		parser.consume("text/event-stream", []byte(`data: {"choices":[{"delta":{"content":"ok"}}]}`+end+end))
		parser.flush()
		if _, err := parser.result(); err == nil {
			t.Errorf("%q missing terminal frame accepted", end)
		}
		payloads := providerResponsePayloads([]byte("data: {" + end + `data: "usage":{"input_tokens":7}}` + end + end + `data: {"id":"partial"}`))
		if len(payloads) != 2 || payloads[0]["usage"] == nil || payloads[1]["id"] != "partial" {
			t.Errorf("%q logged frames = %+v", end, payloads)
		}
	}
}

// 截图里的失败正是这条路径：上游在 message_stop 之后不再发空行就关闭连接。
func TestClaudeStreamAcceptsUnterminatedTerminalFrame(t *testing.T) {
	body := strings.Join([]string{
		"event: message_start",
		`data: {"type":"message_start","message":{"id":"msg_1"}}`,
		"",
		"event: content_block_delta",
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"建立作品圣经"}}`,
		"",
		"event: message_stop",
		`data: {"type":"message_stop"}`,
	}, "\n")
	parser := newStreamingAgentParser("claude-api", nil)
	parser.consume("text/event-stream", []byte(body))
	parser.flush()
	result, err := parser.result()
	if err != nil || result["text"] != "建立作品圣经" {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
}

func TestClaudeStreamRejectsMissingTerminalFrame(t *testing.T) {
	body := strings.Join([]string{
		"event: content_block_delta",
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"半途"}}`,
		"",
	}, "\n")
	parser := newStreamingAgentParser("claude-api", nil)
	parser.consume("text/event-stream", []byte(body))
	parser.flush()
	if _, err := parser.result(); err == nil || !strings.Contains(err.Error(), "未收到结束标记") {
		t.Fatalf("err = %v", err)
	}
}
