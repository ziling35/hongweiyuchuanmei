package protocol

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// 自建插件 byy-h3：清单加载、content 组包、校验与响应映射。
// 读取的是 custom-plugins 里的打包产物，改了 manifest 必须先跑
// `node custom-plugins/build.mjs byy-h3`，否则这里会拿旧包。
func byyH3Adapter(t *testing.T) Adapter {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "custom-plugins", "byy-h3.yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	adapters, err := LoadInstalledProviders(pkg.ManifestRaw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(adapters) != 1 || adapters[0].Metadata().ID != "byy-h3" {
		t.Fatalf("adapters = %#v", adapters)
	}
	return adapters[0]
}

func byyH3Content(t *testing.T, body map[string]any) []map[string]any {
	t.Helper()
	raw, ok := body["content"].([]any)
	if !ok {
		t.Fatalf("content = %#v", body["content"])
	}
	items := make([]map[string]any, 0, len(raw))
	for _, entry := range raw {
		object, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("content entry = %#v", entry)
		}
		items = append(items, object)
	}
	return items
}

func TestByyH3TextToVideo(t *testing.T) {
	adapter := byyH3Adapter(t)
	create, err := adapter.BuildCreate(context.Background(), RequestContext{
		Request: GenerationRequest{Capability: CapabilityVideo, Model: "h3-video", Prompt: "雨夜的便利店门口"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/api/h3/v2/video_generation" || !create.OriginPath {
		t.Fatalf("create spec = %#v", create)
	}
	if create.ContentType != "application/json" {
		t.Fatalf("content type = %q", create.ContentType)
	}

	body := manifestTestBody(t, create)
	if body["model"] != "h3-video" {
		t.Fatalf("model = %#v", body["model"])
	}
	content := byyH3Content(t, body)
	if len(content) != 1 || content[0]["type"] != "text" || content[0]["text"] != "雨夜的便利店门口" {
		t.Fatalf("content = %#v", content)
	}
	if body["resolution"] != "768P" || body["ratio"] != "16:9" || body["duration"] != float64(6) {
		t.Fatalf("defaults = %#v", body)
	}
	if _, ok := body["extra"]; ok {
		t.Fatalf("extra must be omitted without prompt expansion: %#v", body["extra"])
	}
}

func TestByyH3MultiReferenceAndPromptExpansion(t *testing.T) {
	adapter := byyH3Adapter(t)
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "h3-video-flex",
		Prompt:      "镜头推近 @图片1",
		Duration:    10,
		AspectRatio: "9:16",
		Resolution:  "1080p",
		Images: []MediaReference{
			{Role: "first_frame", URL: "https://cdn.example.com/first.jpg", Kind: "image"},
			{URL: "https://cdn.example.com/ref.jpg", Kind: "image", Order: 1},
		},
		Videos: []MediaReference{{URL: "https://cdn.example.com/ref.mp4", Kind: "video"}},
		Audios: []MediaReference{{URL: "https://cdn.example.com/voice.mp3", Kind: "audio"}},
		ProviderOptions: map[string]map[string]any{
			"byy-h3": {"prompt_expansion_mode": "quality"},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["resolution"] != "1080P" || body["duration"] != float64(10) || body["ratio"] != "9:16" {
		t.Fatalf("resolved fields = %#v", body)
	}
	content := byyH3Content(t, body)
	if len(content) != 5 {
		t.Fatalf("content = %#v", content)
	}
	if content[0]["type"] != "text" {
		t.Fatalf("first entry = %#v", content[0])
	}
	first, _ := content[1]["image_url"].(map[string]any)
	if content[1]["type"] != "image_url" || content[1]["role"] != "first_frame" || first["url"] != "https://cdn.example.com/first.jpg" {
		t.Fatalf("first frame = %#v", content[1])
	}
	if content[2]["role"] != "reference_image" {
		t.Fatalf("default role = %#v", content[2])
	}
	if content[3]["type"] != "video_url" {
		t.Fatalf("video entry = %#v", content[3])
	}
	if _, ok := content[3]["role"]; ok {
		t.Fatalf("empty video role must be omitted: %#v", content[3])
	}
	if content[4]["type"] != "audio_url" {
		t.Fatalf("audio entry = %#v", content[4])
	}
	extra, _ := body["extra"].(map[string]any)
	if extra["prompt_expansion_mode"] != "quality" {
		t.Fatalf("extra = %#v", body["extra"])
	}
}

func TestByyH3ProviderOptionsOverrideDefaults(t *testing.T) {
	adapter := byyH3Adapter(t)
	create, err := adapter.BuildCreate(context.Background(), RequestContext{
		Request: GenerationRequest{
			Capability: CapabilityVideo,
			Model:      "h3-video",
			Prompt:     "无参覆盖",
			ProviderOptions: map[string]map[string]any{
				"byy-h3": {"resolution": "480p", "duration": 4, "ratio": "1:1"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["resolution"] != "480P" || body["duration"] != float64(4) || body["ratio"] != "1:1" {
		t.Fatalf("overrides = %#v", body)
	}
}

func TestByyH3RejectsInvalidRequests(t *testing.T) {
	adapter := byyH3Adapter(t)
	manyImages := make([]MediaReference, 0, 10)
	for index := 0; index < 10; index++ {
		manyImages = append(manyImages, MediaReference{URL: "https://cdn.example.com/x.jpg", Kind: "image", Order: index})
	}
	cases := map[string]GenerationRequest{
		"空提示词":    {Model: "h3-video", Prompt: "   "},
		"10 张参考图": {Model: "h3-video-flex", Prompt: "p", Images: manyImages},
		"两个首帧": {Model: "h3-video-frames", Prompt: "p", Images: []MediaReference{
			{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"},
			{Role: "first_frame", URL: "https://cdn.example.com/b.jpg", Kind: "image", Order: 1},
		}},
		"时长 31 秒":  {Model: "h3-video-prism", Prompt: "p", Duration: 31},
		"720P 4:3": {Model: "h3-video", Prompt: "p", Resolution: "720p", AspectRatio: "4:3"},
	}
	for name, request := range cases {
		request.Capability = CapabilityVideo
		if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil {
			t.Fatalf("%s must be rejected", name)
		}
	}
}

func TestByyH3PollCancelAndResponse(t *testing.T) {
	adapter := byyH3Adapter(t)
	ctx := context.Background()

	poll, err := adapter.BuildPoll(ctx, PollContext{TaskID: "task-1", Model: "h3-video"})
	if err != nil {
		t.Fatal(err)
	}
	if poll.Method != "GET" || poll.Path != "/api/h3/v2/query/video_generation/task-1" || !poll.OriginPath {
		t.Fatalf("poll spec = %#v", poll)
	}

	cancel, err := adapter.BuildCancel(ctx, PollContext{TaskID: "task-1", Model: "h3-video"})
	if err != nil {
		t.Fatal(err)
	}
	if cancel.Method != "POST" || cancel.Path != "/api/h3/v2/video_generation/task-1/cancel" || !cancel.OriginPath {
		t.Fatalf("cancel spec = %#v", cancel)
	}

	created, err := adapter.ParseCreate(ctx, []byte(`{"task_id":"task-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if created.TaskID != "task-1" {
		t.Fatalf("created = %#v", created)
	}

	running, err := adapter.ParsePoll(ctx, PollContext{TaskID: "task-1"}, []byte(`{"task":{"id":"task-1","status":"running"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if running.Status == StatusSucceeded || running.Status == StatusFailed {
		t.Fatalf("running status = %q", running.Status)
	}

	succeeded, err := adapter.ParsePoll(ctx, PollContext{TaskID: "task-1"}, []byte(`{
		"task": {
			"id": "task-1",
			"status": "succeeded",
			"content": {"url": "https://cdn.example.com/out.mp4", "expires_at": "2026-01-01T00:00:00Z"},
			"usage": {"total_seconds": 6}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if succeeded.Status != StatusSucceeded || succeeded.Result == nil || len(succeeded.Result.Videos) != 1 {
		t.Fatalf("succeeded = %#v", succeeded)
	}
	video := succeeded.Result.Videos[0]
	if video.URL != "https://cdn.example.com/out.mp4" || video.Kind != "video" || !video.Ephemeral {
		t.Fatalf("video = %#v", video)
	}
	if succeeded.Result.Usage["total_seconds"] != float64(6) {
		t.Fatalf("usage = %#v", succeeded.Result.Usage)
	}

	failed, err := adapter.ParsePoll(ctx, PollContext{TaskID: "task-1"}, []byte(`{
		"task": {"id": "task-1", "status": "failed", "error": {"code": "GENERATION_FAILED", "message": "上游拒绝"}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != StatusFailed || failed.Message != "上游拒绝" {
		t.Fatalf("failed = %#v", failed)
	}
}
