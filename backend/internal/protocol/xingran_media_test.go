package protocol

import (
	"encoding/json"
	"reflect"
	"testing"
)

// 星燃 AI 的一键生成入口是异步任务：创建要带 Idempotency-Key，查询统一走 /v1/tasks/{id}，
// 结果只在 task.output[].content_url 里给出限时签名直链。
func TestXingranPackageBuildsImageAndVideoRequests(t *testing.T) {
	packageName := "xingran-media.yingce-plugin"
	image := customPackageAdapter(t, packageName, "xingran-image")
	video := customPackageAdapter(t, packageName, "xingran-video")

	for _, adapter := range []Adapter{image, video} {
		metadata := adapter.Metadata()
		if !metadata.RequiresPublicMediaURLs || !metadata.IdempotentCreate {
			t.Fatalf("%s must require public media urls and idempotent create", metadata.ID)
		}
		if metadata.Auth.Type != "bearer" || metadata.Auth.Field != "apiKey" {
			t.Fatalf("%s auth = %#v", metadata.ID, metadata.Auth)
		}
	}

	imageRequest := GenerationRequest{
		Model:       "mdl_177166b783854cb3b08ada7db6e23f3f",
		Prompt:      "一幅山水画，远山与流水",
		AspectRatio: "9:16",
		Resolution:  "1K",
		Images:      []MediaReference{{Kind: "image", Role: "reference", Order: 1, URL: "https://media.example.org/mountain.png"}},
		Extra:       map[string]any{"idempotencyKey": "xingran-image-1"},
	}
	spec, err := image.BuildCreate(t.Context(), RequestContext{Request: imageRequest})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Method != "POST" || spec.Path != "/v1/images/generate" || spec.Headers["Idempotency-Key"] != "xingran-image-1" {
		t.Fatalf("image create spec: %+v", spec)
	}
	wantImageBody := map[string]any{
		"model":      imageRequest.Model,
		"prompt":     imageRequest.Prompt,
		"size":       "9:16",
		"resolution": "1K",
		"references": []any{map[string]any{
			"kind": "image", "role": "reference", "parameter": "referenceImages", "url": "https://media.example.org/mountain.png",
		}},
	}
	if got := manifestTestBody(t, spec); !reflect.DeepEqual(got, wantImageBody) {
		t.Fatalf("image body = %#v, want %#v", got, wantImageBody)
	}

	videoRequest := GenerationRequest{
		Model:         "mdl_41729f6520064a7aab9b938223bc2041",
		Prompt:        "山水间缓慢移动的镜头",
		Duration:      5,
		AspectRatio:   "16:9",
		Resolution:    "720p",
		GenerateAudio: true,
		Images:        []MediaReference{{Kind: "image", Role: "first_frame", Order: 1, URL: "https://media.example.org/first.png"}},
		Videos:        []MediaReference{{Kind: "video", Role: "reference", Order: 2, URL: "https://media.example.org/motion.mp4"}},
		Audios:        []MediaReference{{Kind: "audio", Role: "reference", Order: 3, URL: "https://media.example.org/track.mp3"}},
		Extra:         map[string]any{"idempotencyKey": "xingran-video-1"},
	}
	spec, err = video.BuildCreate(t.Context(), RequestContext{Request: videoRequest})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Method != "POST" || spec.Path != "/v1/videos/generate" || spec.Headers["Idempotency-Key"] != "xingran-video-1" {
		t.Fatalf("video create spec: %+v", spec)
	}
	wantVideoBody := map[string]any{
		"model":  videoRequest.Model,
		"prompt": videoRequest.Prompt,
		"model_options": map[string]any{
			"duration": float64(5), "aspectRatio": "16:9", "resolution": "720p", "generateAudio": true,
		},
		"references": []any{
			map[string]any{"kind": "image", "role": "reference", "parameter": "referenceImages", "url": "https://media.example.org/first.png"},
			map[string]any{"kind": "video", "role": "reference", "parameter": "referenceVideos", "url": "https://media.example.org/motion.mp4"},
			map[string]any{"kind": "audio", "role": "reference", "parameter": "referenceAudios", "url": "https://media.example.org/track.mp3"},
		},
	}
	if got := manifestTestBody(t, spec); !reflect.DeepEqual(got, wantVideoBody) {
		t.Fatalf("video body = %#v, want %#v", got, wantVideoBody)
	}

	// 未开启音频、没有素材时不能凭空补字段：星燃会拒绝模型不支持的开关和空引用。
	minimal, err := video.BuildCreate(t.Context(), RequestContext{Request: GenerationRequest{
		Model:  "mdl_41729f6520064a7aab9b938223bc2041",
		Prompt: "纯文生视频",
		Extra:  map[string]any{"idempotencyKey": "xingran-video-2"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	wantMinimal := map[string]any{
		"model":         "mdl_41729f6520064a7aab9b938223bc2041",
		"prompt":        "纯文生视频",
		"model_options": map[string]any{},
	}
	if got := manifestTestBody(t, minimal); !reflect.DeepEqual(got, wantMinimal) {
		t.Fatalf("minimal video body = %#v, want %#v", got, wantMinimal)
	}
}

func TestXingranPackageReadsTaskEnvelope(t *testing.T) {
	packageName := "xingran-media.yingce-plugin"
	image := customPackageAdapter(t, packageName, "xingran-image")
	video := customPackageAdapter(t, packageName, "xingran-video")

	createBody := []byte(`{"task":{"id":"t-1","model":"mdl_1","status":"queued","progress":0,"output":[],"terminal":false,"retry_after_seconds":5},"idempotent_replay":false}`)
	created, err := image.ParseCreate(t.Context(), createBody)
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "t-1" || created.Status != StatusPending || created.Result != nil {
		t.Fatalf("created = %#v", created)
	}

	poll, err := image.BuildPoll(t.Context(), PollContext{TaskID: "t-1"})
	if err != nil {
		t.Fatal(err)
	}
	if poll.Method != "GET" || poll.Path != "/v1/tasks/t-1" {
		t.Fatalf("poll spec: %+v", poll)
	}

	completedImage := []byte(`{"task":{"id":"t-1","status":"completed","progress":100,"terminal":true,
		"output":[{"id":"o-1","kind":"image","available":true,"content_url":"https://cdn.example.org/result.png?sig=one","expires_at":"2026-01-01T01:02:00.000Z"},
		          {"id":"o-2","kind":"image","available":false,"content_url":null}]}}`)
	state, err := image.ParsePoll(t.Context(), PollContext{TaskID: "t-1"}, completedImage)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Images) != 1 {
		t.Fatalf("image poll = %#v", state)
	}
	if got := state.Result.Images[0]; got.URL != "https://cdn.example.org/result.png?sig=one" || !got.Ephemeral {
		t.Fatalf("image result = %#v", got)
	}

	completedVideo := []byte(`{"task":{"id":"t-2","status":"completed","progress":100,"terminal":true,
		"output":[{"id":"o-3","kind":"video","available":true,"content_url":"https://cdn.example.org/result.mp4?sig=two"}]}}`)
	state, err = video.ParsePoll(t.Context(), PollContext{TaskID: "t-2"}, completedVideo)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 || state.Result.Videos[0].URL != "https://cdn.example.org/result.mp4?sig=two" {
		t.Fatalf("video poll = %#v", state)
	}

	failed := []byte(`{"task":{"id":"t-3","status":"failed","progress":0,"terminal":true,"output":[],
		"error":{"code":"import_rejected","message":"参考素材读取失败，请检查文件地址；本次未扣费。"},
		"cancellation":{"available":false,"code":"terminal","reason":"任务已结束"}}}`)
	state, err = video.ParsePoll(t.Context(), PollContext{TaskID: "t-3"}, failed)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != StatusFailed || state.Message != "参考素材读取失败，请检查文件地址；本次未扣费。" {
		t.Fatalf("failed poll = %#v", state)
	}

	cancel, err := video.BuildCancel(t.Context(), PollContext{TaskID: "t-3"})
	if err != nil {
		t.Fatal(err)
	}
	if cancel.Method != "POST" || cancel.Path != "/v1/tasks/t-3/cancel" {
		t.Fatalf("cancel spec: %+v", cancel)
	}
}

func TestXingranImageResolvesRatioAndResolutionParameters(t *testing.T) {
	adapter := customPackageAdapter(t, "xingran-media.yingce-plugin", "xingran-image")
	spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: GenerationRequest{
		Capability:      CapabilityImage,
		Model:           "mdl_seedream",
		Prompt:          "远山",
		ImageParameters: map[string]any{"size": "1:1", "imageResolution": "2K"},
		Extra:           map[string]any{"idempotencyKey": "xingran-image-2"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	if body["size"] != "1:1" || body["resolution"] != "2K" {
		raw, _ := json.Marshal(body)
		t.Fatalf("resolved body = %s", raw)
	}
}

// 星燃的 references[] 是"每项只有一个来源 + 固定 role/parameter 常量"的合同，
// 所以默认只发 role=reference；模型真的声明首尾帧用途时用 providerOptions 打开 frameRoles，
// 或按 kind 覆盖 parameter（imageParameter/videoParameter/audioParameter）。
func TestXingranReferenceRoleAndParameterOverrides(t *testing.T) {
	adapter := customPackageAdapter(t, "xingran-media.yingce-plugin", "xingran-video")
	request := GenerationRequest{
		Model:     "mdl_41729f6520064a7aab9b938223bc2041",
		Prompt:    "首帧推镜",
		Watermark: true,
		Images:    []MediaReference{{Kind: "image", Role: "first_frame", Order: 1, URL: "https://media.example.org/first.png"}},
		ProviderOptions: map[string]map[string]any{
			"xingran-video": {"frameRoles": true, "imageParameter": "startFrame"},
		},
		Extra: map[string]any{"idempotencyKey": "xingran-video-3"},
	}
	spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, spec)
	references, _ := body["references"].([]any)
	if len(references) != 1 {
		t.Fatalf("references = %#v", body["references"])
	}
	item, _ := references[0].(map[string]any)
	if item["role"] != "first_frame" || item["parameter"] != "startFrame" || item["url"] != "https://media.example.org/first.png" {
		t.Fatalf("frame reference = %#v", item)
	}
	if len(item) != 4 {
		t.Fatalf("reference must only carry kind/role/parameter/url, got %#v", item)
	}
	// 星燃 model_options 是 additionalProperties:false，未声明的 watermark 不能默认塞进去。
	options, _ := body["model_options"].(map[string]any)
	if _, exists := options["watermark"]; exists {
		t.Fatalf("model_options must not carry watermark: %#v", options)
	}
}

// 短剧提示词用「参考图1（男主）」这类编号，宿主必须能把编号对应到实际发送的
// references[]。星燃把素材类型写在 kind 上，这里验证插件的 videoReferences 合同可用。
func TestXingranVideoDeclaresReferenceNumbering(t *testing.T) {
	adapter := customPackageAdapter(t, "xingran-media.yingce-plugin", "xingran-video")
	rule := adapter.Metadata().VideoReferences
	if rule == nil || rule.Token != "参考图{n}" || rule.Layout != "references" {
		t.Fatalf("videoReferences = %#v", rule)
	}
	request := GenerationRequest{
		Model:  "mdl_41729f6520064a7aab9b938223bc2041",
		Prompt: "参考图1牵着参考图2走过货架",
		Images: []MediaReference{
			{ID: "cast:a", Kind: "image", Role: "reference", URL: "https://media.example.org/a.png"},
			{ID: "cast:b", Kind: "image", Role: "reference", Order: 1, URL: "https://media.example.org/b.png"},
		},
		Extra: map[string]any{"idempotencyKey": "xingran-video-4"},
	}
	spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	bound, err := rule.Bind(request, &spec)
	if err != nil {
		t.Fatal(err)
	}
	if bound.Tokens["cast:a"] != "参考图1" || bound.Tokens["cast:b"] != "参考图2" {
		t.Fatalf("tokens = %#v", bound.Tokens)
	}
	bound.Set("改写后的正文")
	if body := spec.Body.(map[string]any); body["prompt"] != "改写后的正文" {
		t.Fatalf("prompt not rewritten: %#v", body["prompt"])
	}
}
