package protocol

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// 自建插件 tack2ai-seedance-2-5-1130（OpenAI 兼容入口）：清单加载、素材编排、校验与响应映射。
// 读取的是 custom-plugins 里的打包产物，所以改了 manifest 必须重新执行
// `node custom-plugins/build.mjs tack2ai-seedance-2-5-1130`，否则这里会拿旧包。
func tack2aiSeedance1130Adapter(t *testing.T) Adapter {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "custom-plugins", "tack2ai-seedance-2-5-1130.yingce-plugin"))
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
	if len(adapters) != 1 || adapters[0].Metadata().ID != "tack2ai-seedance-2-5-1130" {
		t.Fatalf("adapters = %#v", adapters)
	}
	return adapters[0]
}

func TestTack2AISeedance1130TextToVideo(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "doubao-seedance-2-5-260628",
		Prompt:     "  海边日落  ",
		Extra:      map[string]any{"idempotencyKey": "idem-1"},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/videos" || create.ContentType != "application/json" {
		t.Fatalf("create spec = %#v", create)
	}
	if create.Headers["Idempotency-Key"] != "idem-1" {
		t.Fatalf("idempotency header = %#v", create.Headers)
	}
	if _, ok := create.Headers["X-TD-Contract"]; ok {
		t.Fatalf("openai compatible create must not send the TD contract: %#v", create.Headers)
	}
	body := manifestTestBody(t, create)
	if body["model"] != "doubao-seedance-2-5-260628" || body["prompt"] != "海边日落" || body["seconds"] != "-1" {
		t.Fatalf("text body = %#v", body)
	}
	for _, key := range []string{"size", "input_reference", "references"} {
		if _, ok := body[key]; ok {
			t.Fatalf("empty %s must be omitted: %#v", key, body)
		}
	}
}

func TestTack2AISeedance1130SingleImage(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "doubao-seedance-2-5-260628",
		Prompt:      "镜头推近",
		Duration:    8,
		AspectRatio: "1280x720",
		Images:      []MediaReference{{URL: "https://cdn.example.com/first.png", Kind: "image", Role: "first_frame"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["seconds"] != "8" || body["size"] != "1280x720" {
		t.Fatalf("single image body = %#v", body)
	}
	reference, _ := body["input_reference"].(map[string]any)
	if reference["image_url"] != "https://cdn.example.com/first.png" {
		t.Fatalf("input reference = %#v", body["input_reference"])
	}
	if _, ok := body["references"]; ok {
		t.Fatalf("single image must not send references: %#v", body)
	}
}

func TestTack2AISeedance1130MultiReference(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "doubao-seedance-2-5-260628",
		Prompt:     "两个人从相拥到转身离开",
		Duration:   8,
		Resolution: "1080P",
		Images: []MediaReference{
			{Role: "first_frame", URL: "https://cdn.example.com/a.jpg", Kind: "image"},
			{Role: "last_frame", URL: "https://cdn.example.com/b.jpg", Kind: "image", Order: 1},
			{Role: "subject_reference", URL: "https://cdn.example.com/c.jpg", Kind: "image", Order: 2},
		},
		Videos: []MediaReference{{URL: "https://cdn.example.com/d.mp4", Kind: "video"}},
		Audios: []MediaReference{{URL: "https://cdn.example.com/e.mp3", Kind: "audio"}},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	if body["size"] != "1080p" {
		t.Fatalf("resolution must fill size: %#v", body)
	}
	if _, ok := body["input_reference"]; ok {
		t.Fatalf("multi media must not send input_reference: %#v", body)
	}
	references, _ := body["references"].([]any)
	if len(references) != 5 {
		t.Fatalf("references = %#v", references)
	}
	want := [][2]string{
		{"image", "first_frame"},
		{"image", "last_frame"},
		{"image", "reference_image"},
		{"video", "reference_video"},
		{"audio", "reference_audio"},
	}
	for index, pair := range want {
		item, _ := references[index].(map[string]any)
		if item["type"] != pair[0] || item["role"] != pair[1] {
			t.Fatalf("references[%d] = %#v", index, item)
		}
	}
	if item, _ := references[0].(map[string]any); item["url"] != "https://cdn.example.com/a.jpg" {
		t.Fatalf("references[0] url = %#v", item)
	}
}

func TestTack2AISeedance1130SizePrecedence(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	cases := []struct {
		name        string
		aspectRatio string
		resolution  string
		want        string
		omitted     bool
	}{
		{name: "pixel size wins", aspectRatio: "720x1280", resolution: "1080p", want: "720x1280"},
		{name: "resolution when ratio only", aspectRatio: "16:9", resolution: "720P", want: "720p"},
		{name: "ratio when no resolution", aspectRatio: "16:9", want: "16:9"},
		{name: "adaptive omitted", aspectRatio: "adaptive", resolution: "1080p", want: "1080p"},
		{name: "nothing set", want: "", omitted: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
				Capability:  CapabilityVideo,
				Model:       "doubao-seedance-2-5-260628",
				Prompt:      "比例",
				AspectRatio: testCase.aspectRatio,
				Resolution:  testCase.resolution,
			}})
			if err != nil {
				t.Fatal(err)
			}
			body := manifestTestBody(t, create)
			value, ok := body["size"]
			if testCase.omitted {
				if ok {
					t.Fatalf("size must be omitted: %#v", body)
				}
				return
			}
			if !ok || value != testCase.want {
				t.Fatalf("size = %#v, want %q", value, testCase.want)
			}
		})
	}
}

func TestTack2AISeedance1130RejectsInvalidRequests(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	images := make([]MediaReference, 0, 31)
	for index := 0; index < 31; index++ {
		images = append(images, MediaReference{URL: "https://cdn.example.com/x.jpg", Kind: "image", Order: index})
	}
	cases := map[string]GenerationRequest{
		"empty prompt":         {Capability: CapabilityVideo, Model: "m"},
		"blank prompt":         {Capability: CapabilityVideo, Model: "m", Prompt: "   "},
		"duration below range": {Capability: CapabilityVideo, Model: "m", Prompt: "短", Duration: 3},
		"duration above range": {Capability: CapabilityVideo, Model: "m", Prompt: "长", Duration: 31},
		"unsupported ratio":    {Capability: CapabilityVideo, Model: "m", Prompt: "比例", AspectRatio: "2:1"},
		"unsupported clarity":  {Capability: CapabilityVideo, Model: "m", Prompt: "清晰度", Resolution: "4k"},
		"too many images":      {Capability: CapabilityVideo, Model: "m", Prompt: "多图", Images: images},
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil {
				t.Fatalf("%s must be rejected", name)
			}
		})
	}
}

func TestTack2AISeedance1130ResponseMapping(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"video_1","object":"video","status":"queued"}`))
	if err != nil || created.TaskID != "video_1" || created.Status != StatusPending {
		t.Fatalf("created = %#v error=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: "video_1"})
	if err != nil || poll.Method != "GET" || poll.Path != "/videos/video_1" {
		t.Fatalf("poll = %#v error=%v", poll, err)
	}
	state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "video_1"}, []byte(`{
		"id": "video_1",
		"status": "COMPLETED",
		"progress": 100,
		"video_url": "https://cdn.example.com/out.mp4"
	}`))
	if err != nil || state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 {
		t.Fatalf("state = %#v error=%v", state, err)
	}
	if got := state.Result.Videos[0]; got.URL != "https://cdn.example.com/out.mp4" || !got.Ephemeral {
		t.Fatalf("video = %#v", got)
	}
	processing, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "video_1"}, []byte(`{"id":"video_1","status":"in_progress","progress":10}`))
	if err != nil || processing.Status != StatusProcessing {
		t.Fatalf("processing = %#v error=%v", processing, err)
	}
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "video_1"}, []byte(`{"id":"video_1","status":"failed","error":{"code":"content_rejected","message":"内容审核未通过"}}`))
	if err != nil || failed.Status != StatusFailed || failed.Message != "内容审核未通过" {
		t.Fatalf("failed = %#v error=%v", failed, err)
	}
	unknown, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: "video_1"}, []byte(`{"id":"video_1","status":"unknown"}`))
	if err != nil || unknown.Status != StatusPending {
		t.Fatalf("unknown must stay pending = %#v error=%v", unknown, err)
	}
}

func TestTack2AISeedance1130ResultEndpoint(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	resultAdapter, ok := adapter.(ResultAdapter)
	if !ok {
		t.Fatal("adapter must support the result endpoint")
	}
	spec, err := resultAdapter.BuildResult(context.Background(), PollContext{TaskID: "video_1"})
	if err != nil || spec.Method != "GET" || spec.Path != "/videos/video_1/content" || spec.Headers["Accept"] != "video/mp4" {
		t.Fatalf("result spec = %#v error=%v", spec, err)
	}
}

// 1.0.2 是不声明 videoReferences 的回退版：编号能力由后端是否带 references layout 决定，
// 这里锁住「本包确实不声明」这一事实，避免打包出来的版本与文档不一致。
func TestTack2AISeedance1130UsesAttachmentsOnly(t *testing.T) {
	adapter := tack2aiSeedance1130Adapter(t)
	if rule := adapter.Metadata().VideoReferences; rule != nil {
		t.Fatalf("1.0.2 must not declare videoReferences: %#v", rule)
	}
}
