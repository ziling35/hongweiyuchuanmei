package protocol

import "testing"

// OpenAI 兼容视频入口的 JSON 素材形状：多素材在顶层 references[]（只统计 type=image，
// 参考视频与参考音频不占号），单图在顶层 input_reference.image_url / file_id。
// 这里直接构造请求体，不依赖任何插件包版本。
func TestReferenceObjectListLayout(t *testing.T) {
	rule := VideoReferenceContract{Layout: "references", Token: "参考图{n}"}
	if !rule.valid() {
		t.Fatal("references layout must be a valid video reference contract")
	}
	request := GenerationRequest{
		Prompt: "参考图2走向参考图1",
		Images: []MediaReference{
			{ID: "cast:a", URL: "https://cdn.example.com/a.jpg", Kind: "image"},
			{ID: "cast:b", URL: "https://cdn.example.com/b.jpg", Kind: "image", Order: 1},
		},
		Videos: []MediaReference{{ID: "video:d", URL: "https://cdn.example.com/d.mp4", Kind: "video"}},
	}
	body := map[string]any{
		"prompt": "参考图2走向参考图1",
		"references": []any{
			map[string]any{"type": "image", "role": "first_frame", "url": "https://cdn.example.com/a.jpg"},
			map[string]any{"type": "video", "role": "reference_video", "url": "https://cdn.example.com/d.mp4"},
			map[string]any{"type": "image", "role": "reference_image", "url": "https://cdn.example.com/b.jpg"},
		},
	}
	bound, err := rule.Bind(request, &RequestSpec{Body: body})
	if err != nil {
		t.Fatal(err)
	}
	if bound.Tokens["cast:a"] != "参考图1" || bound.Tokens["cast:b"] != "参考图2" {
		t.Fatalf("tokens = %#v", bound.Tokens)
	}
	if token, ok := bound.Tokens["video:d"]; ok {
		t.Fatalf("reference video must not take a number: %q", token)
	}

	// 单图走 input_reference.image_url，记为参考图1。
	single := GenerationRequest{
		Prompt: "参考图1推近",
		Images: []MediaReference{{ID: "only", URL: "https://cdn.example.com/solo.jpg", Kind: "image"}},
	}
	singleBody := map[string]any{
		"prompt":          "参考图1推近",
		"input_reference": map[string]any{"image_url": "https://cdn.example.com/solo.jpg"},
	}
	singleBound, err := rule.Bind(single, &RequestSpec{Body: singleBody})
	if err != nil {
		t.Fatal(err)
	}
	if singleBound.Tokens["only"] != "参考图1" {
		t.Fatalf("single image tokens = %#v", singleBound.Tokens)
	}

	// 未知 layout 仍必须无效，避免把读不到槽位的合同写进插件后静默丢参考图。
	if (VideoReferenceContract{Layout: "openai-references-unknown", Token: "参考图{n}"}).valid() {
		t.Fatal("unknown layout must not validate")
	}
	// references 形状不对时要报错，不能当成「没有参考图」继续发送。
	if _, err := rule.Bind(request, &RequestSpec{Body: map[string]any{"prompt": "参考图2走向参考图1", "references": "oops"}}); err == nil {
		t.Fatal("malformed references must fail")
	}
}

// 星燃等网关把素材类型写在 kind 上（没有 type 字段），参考图仍要能占号，音频不占号。
func TestReferenceObjectListLayoutAcceptsKindField(t *testing.T) {
	rule := VideoReferenceContract{Layout: "references", Token: "参考图{n}"}
	request := GenerationRequest{
		Prompt: "参考图1看向参考图2",
		Images: []MediaReference{
			{ID: "cast:a", URL: "https://cdn.example.com/a.jpg"},
			{ID: "cast:b", URL: "https://cdn.example.com/b.jpg"},
		},
		Audios: []MediaReference{{ID: "audio:c", URL: "https://cdn.example.com/c.mp3", Kind: "audio"}},
	}
	body := map[string]any{
		"prompt": "参考图1看向参考图2",
		"references": []any{
			map[string]any{"kind": "image", "role": "reference", "parameter": "referenceImages", "url": "https://cdn.example.com/a.jpg"},
			map[string]any{"kind": "audio", "role": "reference", "parameter": "referenceAudios", "url": "https://cdn.example.com/c.mp3"},
			map[string]any{"kind": "image", "role": "reference", "parameter": "referenceImages", "url": "https://cdn.example.com/b.jpg"},
		},
	}
	bound, err := rule.Bind(request, &RequestSpec{Body: body})
	if err != nil {
		t.Fatal(err)
	}
	if bound.Tokens["cast:a"] != "参考图1" || bound.Tokens["cast:b"] != "参考图2" {
		t.Fatalf("kind-based tokens = %#v", bound.Tokens)
	}
	if token, ok := bound.Tokens["audio:c"]; ok {
		t.Fatalf("reference audio must not take a number: %q", token)
	}
}
