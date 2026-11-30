package app

import (
	"os"
	"path/filepath"
	"testing"
)

// 「导入插件」的后端运行时路径必须能接受自建包：清单解析、videoReferences 合同校验、
// 登记表写入与重新加载都不依赖数据库，所以这里能直接用临时目录跑。
// 读取的是 custom-plugins 里的打包产物，改了 manifest 必须重新执行
// `node custom-plugins/build.mjs tack2ai-seedance-2-5-1130`。
func TestUploadedSeedance1130PackageInstalls(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "custom-plugins", "tack2ai-seedance-2-5-1130.yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	center, err := newPluginRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	result, err := center.install(data, "tack2ai-seedance-2-5-1130.yingce-plugin")
	if err != nil {
		t.Fatalf("install failed: %v", err)
	}
	if result.PluginView.Manifest.ID != "tack2ai-seedance-2-5-1130" || result.PluginView.Manifest.Version != "1.0.4" {
		t.Fatalf("installed plugin = %#v", result.PluginView.Manifest)
	}
	if result.PluginView.SHA256 != pluginHash(data) {
		t.Fatalf("sha256 = %s", result.PluginView.SHA256)
	}
	// 同一份包重复导入是幂等的，不再报「摘要不同」。
	if _, err := center.install(data, "tack2ai-seedance-2-5-1130.yingce-plugin"); err != nil {
		t.Fatalf("reinstall failed: %v", err)
	}
}
