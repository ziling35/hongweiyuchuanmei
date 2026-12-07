package protocol

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 自建插件 tack2ai-h3：清单加载、mode 推导、请求组包与响应映射。
// 读取的是 custom-plugins 里的打包产物，所以改了 manifest 必须重新执行
// `node custom-plugins/build.mjs tack2ai-h3`，否则这里会拿旧包。
func tack2aiH3Adapter(t *testing.T) Adapter {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "custom-plugins", "tack2ai-h3.yingce-plugin"))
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
	if len(adapters) != 1 || adapters[0].Metadata().ID != "tack2ai-h3" {
		t.Fatalf("adapters = %#v", adapters)
	}
	return adapters[0]
}

func TestTack2AIH3TextToVideo(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	metadata := adapter.Metadata()
	if !metadata.RequiresPublicMediaURLs || !metadata.IdempotentCreate {
		t.Fatalf("metadata = %#v", metadata)
	}
	request := GenerationRequest{Capability: CapabilityVideo, Model: "minimax h3", Prompt: "  海边日落  "}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/videos" || create.ContentType != "application/json" {
		t.Fatalf("create spec = %#v", create)
	}
	if create.Headers["X-TD-Contract"] != "td.video.v1" {
		t.Fatalf("contract header = %#v", create.Headers)
	}
	body := manifestTestBody(t, create)
	if body["model"] != "minimax h3" || body["prompt"] != "海边日落" {
		t.Fatalf("body = %#v", body)
	}
	if body["mode"] != "text_to_video" || body["duration"] != float64(5) || body["ratio"] != "adaptive" || body["resolution"] != "768P" {
		t.Fatalf("text body = %#v", body)
	}
	if _, ok := body["input"]; ok {
		t.Fatalf("text_to_video must not send input: %#v", body)
	}
	params, _ := body["parameters"].(map[string]any)
	if params["aigc_watermark"] != false {
		t.Fatalf("parameters = %#v", params)
	}
	if _, ok := params["context_ir_enabled"]; ok {
		t.Fatalf("unset context_ir_enabled must be omitted: %#v", params)
	}
}

func TestTack2AIH3IdempotencyKeyHeader(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	request := GenerationRequest{Capability: CapabilityVideo, Model: "minimax h3", Prompt: "运镜"}
	request.Extra = map[string]any{"idempotencyKey": "0b6f5b4a-3a52-4c11-9f50-6d2f0f0f0001"}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if got := create.Headers["Idempotency-Key"]; got != "0b6f5b4a-3a52-4c11-9f50-6d2f0f0f0001" {
		t.Fatalf("idempotency header = %q", got)
	}
}

func TestTack2AIH3FirstLastFrame(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "minimax h3",
		Prompt:      "两个人从相拥到转身离开",
		Duration:    8,
		AspectRatio: "16:9",
		Resolution:  "1080p",
		Watermark:   true,
		Images: []MediaReference{
			{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"},
			{Role: "last_frame", URL: "https://cdn.example.com/b.jpg", Kind: "image", Order: 1},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "first_last_frame" || body["duration"] != float64(8) || body["resolution"] != "1080P" {
		t.Fatalf("pair body = %#v", body)
	}
	media, _ := body["input"].(map[string]any)["media"].([]any)
	if len(media) != 2 {
		t.Fatalf("pair media = %#v", media)
	}
	first, _ := media[0].(map[string]any)
	last, _ := media[1].(map[string]any)
	if first["type"] != "first_frame" || first["url"] != "https://cdn.example.com/a.jpg" {
		t.Fatalf("first frame = %#v", first)
	}
	if last["type"] != "last_frame" || last["url"] != "https://cdn.example.com/b.jpg" {
		t.Fatalf("last frame = %#v", last)
	}
	if params, _ := body["parameters"].(map[string]any); params["aigc_watermark"] != true {
		t.Fatalf("parameters = %#v", params)
	}
}

func TestTack2AIH3MultiReference(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "minimax h3",
		Prompt:     "参考素材合成",
		Duration:   5,
		Images:     []MediaReference{{Role: "subject_reference", URL: "https://cdn.example.com/c.jpg", Kind: "image"}},
		Videos:     []MediaReference{{URL: "https://cdn.example.com/d.mp4", Kind: "video"}},
		Audios:     []MediaReference{{URL: "https://cdn.example.com/e.mp3", Kind: "audio"}},
		ProviderOptions: map[string]map[string]any{
			"tack2ai-h3": {
				"context_ir_enabled": true,
				"parameters":         map[string]any{"aigc_watermark": true},
				"body":               map[string]any{"draft": false},
			},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "multi_ref" || body["draft"] != false {
		t.Fatalf("mixed body = %#v", body)
	}
	media, _ := body["input"].(map[string]any)["media"].([]any)
	if len(media) != 3 {
		t.Fatalf("mixed media = %#v", media)
	}
	for index, want := range []string{"reference_image", "reference_video", "reference_audio"} {
		item, _ := media[index].(map[string]any)
		if item["type"] != want {
			t.Fatalf("media %d type = %#v", index, item)
		}
	}
	params, _ := body["parameters"].(map[string]any)
	if params["context_ir_enabled"] != true || params["aigc_watermark"] != true {
		t.Fatalf("parameters = %#v", params)
	}
}

func TestTack2AIH3SingleImageIsImageToVideo(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "minimax h3",
		Prompt:     "单图推近",
		Images:     []MediaReference{{URL: "https://cdn.example.com/c.jpg", Kind: "image"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "image_to_video" {
		t.Fatalf("body = %#v", body)
	}
	media, _ := body["input"].(map[string]any)["media"].([]any)
	if len(media) != 1 {
		t.Fatalf("media = %#v", media)
	}
	if item, _ := media[0].(map[string]any); item["type"] != "reference_image" {
		t.Fatalf("media item = %#v", item)
	}
}

func TestTack2AIH3RejectsInvalidRequests(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	manyImages := make([]MediaReference, 0, 10)
	for index := 0; index < 10; index++ {
		manyImages = append(manyImages, MediaReference{URL: "https://cdn.example.com/x.jpg", Kind: "image", Order: index})
	}
	cases := map[string]GenerationRequest{
		"missing prompt": {
			Capability: CapabilityVideo,
			Model:      "minimax h3",
			Images:     []MediaReference{{URL: "https://cdn.example.com/a.jpg", Kind: "image"}},
		},
		"single first_frame": {
			Capability: CapabilityVideo,
			Model:      "minimax h3",
			Prompt:     "单帧",
			Images:     []MediaReference{{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"}},
		},
		"first frame with reference image": {
			Capability: CapabilityVideo,
			Model:      "minimax h3",
			Prompt:     "混用",
			Images: []MediaReference{
				{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"},
				{Role: "last_frame", URL: "https://cdn.example.com/b.jpg", Kind: "image", Order: 1},
				{Role: "reference_image", URL: "https://cdn.example.com/c.jpg", Kind: "image", Order: 2},
			},
		},
		"too many images":               {Capability: CapabilityVideo, Model: "minimax h3", Prompt: "超限", Images: manyImages},
		"duration below range":          {Capability: CapabilityVideo, Model: "minimax h3", Prompt: "短", Duration: 3},
		"duration above range":          {Capability: CapabilityVideo, Model: "minimax h3", Prompt: "长", Duration: 16},
		"unsupported ratio":             {Capability: CapabilityVideo, Model: "minimax h3", Prompt: "比例", AspectRatio: "2:1"},
		"unsupported resolution":        {Capability: CapabilityVideo, Model: "minimax h3", Prompt: "清晰度", Resolution: "4k"},
		"prompt longer than 7000 chars": {Capability: CapabilityVideo, Model: "minimax h3", Prompt: strings.Repeat("长", 7001)},
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil {
				t.Fatalf("%s must be rejected", name)
			}
		})
	}
}

func TestTack2AIH3ResponseMapping(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"task_1","object":"video","status":"queued","progress":0}`))
	if err != nil || created.TaskID != "task_1" || created.Status != StatusPending {
		t.Fatalf("created = %#v error=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: "task_1"})
	if err != nil || poll.Method != "GET" || poll.Path != "/videos/task_1" || poll.Headers["X-TD-Contract"] != "td.video.v1" {
		t.Fatalf("poll = %#v error=%v", poll, err)
	}
	running, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{"id":"task_1","status":"in_progress","progress":42}`))
	if err != nil || running.Status != StatusProcessing {
		t.Fatalf("running = %#v error=%v", running, err)
	}
	completed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{"id":"task_1","status":"completed","progress":100}`))
	if err != nil || completed.Status != StatusSucceeded {
		t.Fatalf("completed = %#v error=%v", completed, err)
	}
	unknown, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{"id":"task_1","status":"unknown"}`))
	if err != nil || unknown.Status != StatusPending {
		t.Fatalf("unknown = %#v error=%v", unknown, err)
	}
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{"id":"task_1","status":"failed","error":{"code":"invalid_request","message":"生成参数不符合模型要求"}}`))
	if err != nil || failed.Status != StatusFailed || failed.Message != "生成参数不符合模型要求" {
		t.Fatalf("failed = %#v error=%v", failed, err)
	}
	inlined, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{"id":"task_1","status":"completed","content":{"video_url":"https://cdn.example.com/out.mp4"}}`))
	if err != nil || inlined.Result == nil || len(inlined.Result.Videos) != 1 || inlined.Result.Videos[0].URL != "https://cdn.example.com/out.mp4" {
		t.Fatalf("inlined = %#v error=%v", inlined, err)
	}
}

func TestTack2AIH3ResultEndpoint(t *testing.T) {
	adapter := tack2aiH3Adapter(t)
	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("adapter must support the result endpoint")
	}
	spec, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: "task_1"})
	if err != nil || spec.Method != "GET" || spec.Path != "/videos/task_1/content" || spec.Headers["Accept"] != "video/mp4" {
		t.Fatalf("result spec = %#v error=%v", spec, err)
	}
}
