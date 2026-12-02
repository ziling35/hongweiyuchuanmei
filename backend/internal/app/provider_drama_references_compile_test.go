package app

import (
	"strings"
	"testing"

	"yingce/backend/internal/protocol"
)

// 这几个用例只覆盖纯函数 compile，不碰数据库，因此在 CGO_ENABLED=0 的机器上也能跑。
func TestDramaReferencePlanCompileRewritesPromptBySlotOrder(t *testing.T) {
	request := protocol.GenerationRequest{
		Prompt: "参考图1牵着参考图2",
		Images: []protocol.MediaReference{
			{ID: "cast:a", Kind: "image", Role: "reference", URL: "https://cdn.example.com/a.png"},
			{ID: "cast:b", Kind: "image", Role: "reference", Order: 1, URL: "https://cdn.example.com/b.png"},
		},
	}
	spec := protocol.RequestSpec{Body: map[string]any{
		"prompt": request.Prompt,
		"references": []any{
			map[string]any{"kind": "image", "role": "reference", "parameter": "referenceImages", "url": "https://cdn.example.com/a.png"},
			map[string]any{"kind": "image", "role": "reference", "parameter": "referenceImages", "url": "https://cdn.example.com/b.png"},
		},
	}}
	plan := dramaReferencePlan{
		rule: &protocol.VideoReferenceContract{Layout: "references", Token: "参考图{n}"},
		required: []dramaReferenceBinding{
			{Label: "参考图1", MediaID: "cast:a"},
			{Label: "参考图2", MediaID: "cast:b"},
		},
	}
	if err := plan.compile(request, &spec, nil); err != nil {
		t.Fatal(err)
	}
	if got := spec.Body.(map[string]any)["prompt"]; got != request.Prompt {
		t.Fatalf("prompt = %v", got)
	}
}

// 尾帧续接时上一段尾帧排在最前面，编号必须跟着实际发送顺序顺延。
func TestDramaReferencePlanCompileShiftsNumberingForPrependedTailFrame(t *testing.T) {
	request := protocol.GenerationRequest{
		Prompt: "参考图1（男主）走进超市",
		Images: []protocol.MediaReference{
			{ID: "cast:a", Kind: "image", Role: "reference_image", URL: "https://cdn.example.com/tail.png"},
			{ID: "cast:b", Kind: "image", Role: "reference", Order: 1, URL: "https://cdn.example.com/a.png"},
		},
	}
	spec := protocol.RequestSpec{Body: map[string]any{
		"prompt": request.Prompt,
		"references": []any{
			map[string]any{"kind": "image", "role": "reference", "url": "https://cdn.example.com/tail.png"},
			map[string]any{"kind": "image", "role": "reference", "url": "https://cdn.example.com/a.png"},
		},
	}}
	plan := dramaReferencePlan{
		rule:     &protocol.VideoReferenceContract{Layout: "references", Token: "参考图{n}"},
		required: []dramaReferenceBinding{{Label: "参考图1", MediaID: "cast:b"}},
	}
	if err := plan.compile(request, &spec, nil); err != nil {
		t.Fatal(err)
	}
	if got := spec.Body.(map[string]any)["prompt"]; got != "参考图2（男主）走进超市" {
		t.Fatalf("prompt = %v", got)
	}
}

// 槽位读成 0 个时必须把这个数量带进错误信息，否则只能靠猜是“后端版本旧”还是“这张图没发出去”。
func TestDramaReferencePlanCompileReportsSlotCountWhenUnreadable(t *testing.T) {
	request := protocol.GenerationRequest{
		Prompt: "参考图1走进超市",
		Images: []protocol.MediaReference{{ID: "cast:a", Kind: "image", URL: "https://cdn.example.com/a.png"}},
	}
	spec := protocol.RequestSpec{Body: map[string]any{
		"prompt":     request.Prompt,
		"references": []any{map[string]any{"url": "https://cdn.example.com/a.png"}},
	}}
	plan := dramaReferencePlan{
		rule:     &protocol.VideoReferenceContract{Layout: "references", Token: "参考图{n}"},
		required: []dramaReferenceBinding{{Label: "参考图1", MediaID: "cast:a"}},
	}
	err := plan.compile(request, &spec, nil)
	if err == nil || !strings.Contains(err.Error(), "协议识别到 0 张参考图槽位") {
		t.Fatalf("err = %v", err)
	}
}
