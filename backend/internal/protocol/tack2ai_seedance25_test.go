package protocol

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// 自建插件 tack2ai-seedance-25：清单加载、mode 推导、请求组包与响应映射。
// 读取的是 custom-plugins 里的打包产物，所以改了 manifest 必须重新执行
// `node custom-plugins/build.mjs tack2ai-seedance-25`，否则这里会拿旧包。
func tack2aiSeedanceAdapter(t *testing.T) Adapter {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "custom-plugins", "tack2ai-seedance-25.yingce-plugin"))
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
	if len(adapters) != 1 || adapters[0].Metadata().ID != "tack2ai-seedance-25" {
		t.Fatalf("adapters = %#v", adapters)
	}
	return adapters[0]
}

func TestTack2AISeedance25TextToVideo(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	request := GenerationRequest{Capability: CapabilityVideo, Model: "Seedance2.5 value", Prompt: "海边日落"}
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
	if body["mode"] != "text_to_video" || body["duration"] != float64(-1) || body["ratio"] != "adaptive" || body["resolution"] != "720p" {
		t.Fatalf("text body = %#v", body)
	}
	if _, ok := body["input"]; ok {
		t.Fatalf("text_to_video must not send input: %#v", body)
	}
	params, _ := body["parameters"].(map[string]any)
	if params["watermark"] != false || params["generate_audio"] != false {
		t.Fatalf("parameters = %#v", params)
	}
	for _, key := range []string{"priority", "return_last_frame", "output_format", "omni_reference_task_type", "execution_expires_after"} {
		if _, ok := params[key]; ok {
			t.Fatalf("unset %s must be omitted: %#v", key, params)
		}
	}
}

func TestTack2AISeedance25FirstLastFrame(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	request := GenerationRequest{
		Capability:    CapabilityVideo,
		Model:         "Seedance2.5 value",
		Prompt:        "推近",
		Duration:      8,
		AspectRatio:   "16:9",
		Resolution:    "1080P",
		GenerateAudio: true,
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
	if body["mode"] != "first_last_frame" || body["duration"] != float64(8) || body["resolution"] != "1080p" {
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
	if params, _ := body["parameters"].(map[string]any); params["generate_audio"] != true {
		t.Fatalf("audio = %#v", params)
	}
}

func TestTack2AISeedance25MultiReference(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "Seedance2.5 value",
		Prompt:     "参考",
		Duration:   5,
		Images:     []MediaReference{{Role: "subject_reference", URL: "https://cdn.example.com/c.jpg", Kind: "image"}},
		Videos:     []MediaReference{{URL: "https://cdn.example.com/d.mp4", Kind: "video"}},
		Audios:     []MediaReference{{URL: "https://cdn.example.com/e.mp3", Kind: "audio"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "multi_ref" {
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
}

func TestTack2AISeedance25SingleImageAndProviderOptions(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "Seedance2.5 value",
		Prompt:     "单图",
		Duration:   6,
		Images:     []MediaReference{{URL: "https://cdn.example.com/c.jpg", Kind: "image"}},
		ProviderOptions: map[string]map[string]any{
			"tack2ai-seedance-25": {
				"output_format":            "MOV",
				"priority":                 5,
				"omni_reference_task_type": "Reference",
				"execution_expires_after":  7200,
				"return_last_frame":        true,
				"generate_audio":           true,
				"body":                     map[string]any{"draft": false},
			},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["mode"] != "image_to_video" || body["draft"] != false {
		t.Fatalf("body = %#v", body)
	}
	media, _ := body["input"].(map[string]any)["media"].([]any)
	if len(media) != 1 {
		t.Fatalf("media = %#v", media)
	}
	if item, _ := media[0].(map[string]any); item["type"] != "reference_image" {
		t.Fatalf("media item = %#v", item)
	}
	params, _ := body["parameters"].(map[string]any)
	if params["output_format"] != "mov" || params["priority"] != float64(5) || params["omni_reference_task_type"] != "reference" {
		t.Fatalf("parameters = %#v", params)
	}
	if params["execution_expires_after"] != float64(7200) || params["return_last_frame"] != true || params["generate_audio"] != true {
		t.Fatalf("parameters = %#v", params)
	}
}

func TestTack2AISeedance25RejectsInvalidRequests(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	cases := map[string]GenerationRequest{
		"single first_frame": {
			Capability: CapabilityVideo,
			Model:      "m",
			Prompt:     "单帧",
			Images:     []MediaReference{{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"}},
		},
		"first frame with reference image": {
			Capability: CapabilityVideo,
			Model:      "m",
			Prompt:     "混用",
			Images: []MediaReference{
				{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"},
				{Role: "last_frame", URL: "https://cdn.example.com/b.jpg", Kind: "image", Order: 1},
				{Role: "reference_image", URL: "https://cdn.example.com/c.jpg", Kind: "image", Order: 2},
			},
		},
		"duration below range":   {Capability: CapabilityVideo, Model: "m", Prompt: "短", Duration: 3},
		"duration above range":   {Capability: CapabilityVideo, Model: "m", Prompt: "长", Duration: 31},
		"empty prompt and media": {Capability: CapabilityVideo, Model: "m"},
		"unsupported ratio":      {Capability: CapabilityVideo, Model: "m", Prompt: "比例", AspectRatio: "2:1"},
		"unsupported resolution": {Capability: CapabilityVideo, Model: "m", Prompt: "清晰度", Resolution: "4k"},
		"unsupported output format": {
			Capability: CapabilityVideo,
			Model:      "m",
			Prompt:     "格式",
			ProviderOptions: map[string]map[string]any{
				"tack2ai-seedance-25": {"output_format": "avi"},
			},
		},
		"priority above range": {
			Capability: CapabilityVideo,
			Model:      "m",
			Prompt:     "优先级",
			ProviderOptions: map[string]map[string]any{
				"tack2ai-seedance-25": {"priority": 12},
			},
		},
		"execution expiry below range": {
			Capability: CapabilityVideo,
			Model:      "m",
			Prompt:     "超时",
			ProviderOptions: map[string]map[string]any{
				"tack2ai-seedance-25": {"execution_expires_after": 60},
			},
		},
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil {
				t.Fatalf("%s must be rejected", name)
			}
		})
	}
}

func TestTack2AISeedance25ResponseMapping(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"task_id":"task_1","status":"queued"}`))
	if err != nil || created.TaskID != "task_1" || created.Status != StatusPending {
		t.Fatalf("created = %#v error=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: "task_1"})
	if err != nil || poll.Method != "GET" || poll.Path != "/tasks/task_1" || poll.Headers["X-TD-Contract"] != "td.video.v1" {
		t.Fatalf("poll = %#v error=%v", poll, err)
	}
	state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{
		"task_id": "task_1",
		"status": "SUCCEEDED",
		"content": {"video_url": "https://cdn.example.com/out.mp4", "last_frame_url": "https://cdn.example.com/last.png"}
	}`))
	if err != nil || state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 {
		t.Fatalf("state = %#v error=%v", state, err)
	}
	if got := state.Result.Videos[0]; got.URL != "https://cdn.example.com/out.mp4" || !got.Ephemeral {
		t.Fatalf("video = %#v", got)
	}
	if len(state.Result.Images) != 1 || state.Result.Images[0].URL != "https://cdn.example.com/last.png" {
		t.Fatalf("last frame = %#v", state.Result.Images)
	}
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{"status":"failed","error":{"message":"内容审核未通过"}}`))
	if err != nil || failed.Status != StatusFailed || failed.Message != "内容审核未通过" {
		t.Fatalf("failed = %#v error=%v", failed, err)
	}
	artifacts, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "task_1"}, []byte(`{
		"artifacts": [
			{"type": "image", "url": "https://cdn.example.com/frame.png"},
			{"type": "video", "url": "https://cdn.example.com/art.mp4"}
		]
	}`))
	if err != nil || artifacts.Result == nil || len(artifacts.Result.Videos) != 1 || artifacts.Result.Videos[0].URL != "https://cdn.example.com/art.mp4" {
		t.Fatalf("artifacts = %#v error=%v", artifacts, err)
	}
}

func TestTack2AISeedance25ResultEndpoint(t *testing.T) {
	adapter := tack2aiSeedanceAdapter(t)
	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("adapter must support the result endpoint")
	}
	spec, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: "task_1"})
	if err != nil || spec.Method != "GET" || spec.Path != "/tasks/task_1/artifacts" || spec.Headers["X-TD-Contract"] != "td.video.v1" {
		t.Fatalf("result spec = %#v error=%v", spec, err)
	}
}
