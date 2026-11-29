package protocol

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// 自建插件 chinadatapay-wan3-video：tp-api 网关的 Wan 3.0 视频合同。
// 读取的是 custom-plugins 里的打包产物，改了 manifest 必须重新执行
// `node custom-plugins/build.mjs chinadatapay-wan3-video`，否则这里会拿旧包。
const (
	chinadatapayWan3Package  = "chinadatapay-wan3-video.yingce-plugin"
	chinadatapayWan3Provider = "chinadatapay-wan3-video"
)

func chinadatapayWan3Adapter(t *testing.T) Adapter {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "custom-plugins", chinadatapayWan3Package))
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
	if len(adapters) != 1 || adapters[0].Metadata().ID != chinadatapayWan3Provider {
		t.Fatalf("adapters = %#v", adapters)
	}
	return adapters[0]
}

func TestChinadatapayWan3TextToVideo(t *testing.T) {
	adapter := chinadatapayWan3Adapter(t)
	request := GenerationRequest{
		Capability:  CapabilityVideo,
		Model:       "wan3.0-video",
		Prompt:      "一只小猫在月光下的屋顶上奔跑",
		Resolution:  "720p",
		Duration:    5,
		AspectRatio: "16:9",
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	if create.Method != "POST" || create.Path != "/api/v1/services/aigc/video-generation/video-synthesis" || !create.OriginPath {
		t.Fatalf("create = %#v", create)
	}
	if _, has := create.Headers["X-DashScope-Async"]; has {
		t.Fatal("网关自己补异步头，插件不应发送 X-DashScope-Async")
	}
	body := manifestTestBody(t, create)
	if body["model"] != "wan3.0-video" {
		t.Fatalf("model = %v", body["model"])
	}
	input := body["input"].(map[string]any)
	if input["prompt"] != request.Prompt {
		t.Fatalf("prompt = %v", input["prompt"])
	}
	parameters := body["parameters"].(map[string]any)
	if parameters["resolution"] != "720P" || parameters["duration"] != float64(5) || parameters["ratio"] != "16:9" {
		t.Fatalf("parameters = %#v", parameters)
	}
	if parameters["prompt_extend"] != true {
		t.Fatalf("prompt_extend 默认应为 true：%#v", parameters)
	}
	if _, has := parameters["seed"]; has {
		t.Fatalf("未配置时不应下发 seed：%#v", parameters)
	}
}

func TestChinadatapayWan3FrameMedia(t *testing.T) {
	adapter := chinadatapayWan3Adapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "wan3.0-video-prime",
		Prompt:     "镜头缓慢推进",
		Images: []MediaReference{
			{URL: "https://cdn.example/last.png", Role: "last_frame", Order: 2},
			{URL: "https://cdn.example/first.png", Role: "first_frame", Order: 1},
		},
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	media := manifestTestBody(t, create)["input"].(map[string]any)["media"].([]any)
	if len(media) != 2 {
		t.Fatalf("media = %#v", media)
	}
	if first := media[0].(map[string]any); first["type"] != "first_frame" || first["url"] != "https://cdn.example/first.png" {
		t.Fatalf("media[0] = %#v", first)
	}
	if last := media[1].(map[string]any); last["type"] != "last_frame" || last["url"] != "https://cdn.example/last.png" {
		t.Fatalf("media[1] = %#v", last)
	}
}

func TestChinadatapayWan3RejectsMixedFrames(t *testing.T) {
	adapter := chinadatapayWan3Adapter(t)
	request := GenerationRequest{
		Capability: CapabilityVideo,
		Model:      "wan3.0-video",
		Prompt:     "混用",
		Images: []MediaReference{
			{URL: "https://cdn.example/first.png", Role: "first_frame", Order: 1},
			{URL: "https://cdn.example/ref.png", Role: "reference_image", Order: 2},
		},
	}
	if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request}); err == nil {
		t.Fatal("首尾帧与全能参考混用必须被拒")
	}
}

func TestChinadatapayWan3AcceptsGatewayTaskID(t *testing.T) {
	adapter := chinadatapayWan3Adapter(t)
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"output":{"task_id":"task_7K4M2P9Q8R6T3V5X1Y0A4B7C9D2E6F8G","task_status":"PENDING"},"request_id":"req_1"}`))
	if err != nil || created.TaskID != "task_7K4M2P9Q8R6T3V5X1Y0A4B7C9D2E6F8G" || created.Status != StatusPending {
		t.Fatalf("created = %#v, err = %v", created, err)
	}

	running, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"output":{"task_id":"task_1","task_status":"RUNNING"}}`))
	if err != nil || running.Status != StatusProcessing {
		t.Fatalf("running = %#v, err = %v", running, err)
	}

	done, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"request_id":"req_1","output":{"task_id":"task_1","task_status":"SUCCEEDED","video_url":"https://example.com/result/video.mp4"},"usage":{"video_count":1,"duration":5.0,"output_video_duration":5.0,"ratio":"16:9"}}`))
	if err != nil || done.Status != StatusSucceeded || done.Result == nil || len(done.Result.Videos) != 1 || done.Result.Videos[0].URL != "https://example.com/result/video.mp4" {
		t.Fatalf("done = %#v, err = %v", done, err)
	}

	unknown, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"output":{"task_id":"task_1","task_status":"UNKNOWN"}}`))
	if err != nil || unknown.Status != StatusFailed {
		t.Fatalf("UNKNOWN 应按失败处理：%#v, err = %v", unknown, err)
	}

	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"output":{"task_id":"task_1","task_status":"FAILED","code":"InvalidParameter","message":"Failed to download multimodal content"}}`))
	if err != nil || failed.Status != StatusFailed || failed.Message == "" {
		t.Fatalf("failed = %#v, err = %v", failed, err)
	}
}
