# BYY H3 视频（byy.jj.link）

接入 [BYY 开发者 API](https://byy.jj.link/developers) 的 **H3 兼容接口**（官方 H3 视频生成 v2 协议）的声明式协议插件。影策后端直接按官方 v2 结构提交任务并轮询，BYY 侧把 `content` 数组翻译成 MiniMax H3 的请求。

```
影策后端 ──POST /api/h3/v2/video_generation──▶ BYY（https://byy.jj.link）
   ▲                                              │
   └──GET /api/h3/v2/query/video_generation/{id}──┘ 轮询 status → succeeded，取 task.content.url
```

## 导入与配置

1. 后台 → 插件 → 导入插件 → 上传 `custom-plugins/byy-h3.yingce-plugin`。导入后不需要重启后端。
2. 渠道管理 → 新建渠道：接口选本插件，Base URL 填 `https://byy.jj.link`（插件已内置该默认值），API Key 填工作区里创建的 `sc_live_...` 密钥。
   - 密钥绑定创建它的工作区，不能拿 A 站密钥调用 B 站域名；
   - 网页与 API 用同一套积分与售价，价格以携带密钥查询 `GET /api/open/v1/models` 的返回为准。
3. 模型名照抄上游档位：`h3-video`（普通 H3 Video，默认别名 `MiniMax-H3`）、`h3-video-flex`（多参）、`h3-video-prism`（最长 30 秒）、`h3-video-frames`（首尾帧）。
4. 每个模型在渠道里配置能力与价格档（分辨率 / 画幅 / 时长 / 模式）；价格档必须显式覆盖（免费也要填 0），否则用户侧不出现对应选项。

## 参数映射

| 统一字段 | 上游位置 | 说明 |
| --- | --- | --- |
| `model` | `model` | 档位原样发送，缺省 `MiniMax-H3` |
| `prompt` | `content[].text` | 必填，空值在宿主侧直接拦下；可用 `@图片1` / `@视频1` / `@音频1` 或官方 `<Picture N>` 标签引用素材 |
| `images` | `content[].image_url` | 按 order 排序，`role` 取 `reference_image`（默认）/ `first_frame` / `last_frame`，最多 9 张 |
| `videos` | `content[].video_url` | 参考视频，最多 3 段，`role` 有值才下发 |
| `audios` | `content[].audio_url` | 独立参考音频，最多 3 段、总长 ≤ 15 秒 |
| `duration` | `duration` | 整数秒 4–30，未设置时发 6 |
| `aspectRatio` | `ratio` | 16:9（默认）/ 9:16 / 4:3 / 3:4 / 1:1 / 21:9 |
| `resolution` | `resolution` | 480P / 720P / 768P（默认）/ 960P / 1080P，发送前统一转大写 |
| `providerOptions.byy-h3.*` | `extra` / 覆盖字段 | `prompt_expansion_mode: balanced \| quality` 开启提示词优化；`resolution` / `duration` / `ratio` 可覆盖同名默认值 |

`providerOptions` 命名空间就是 `byy-h3`：

```json
{ "providerOptions": { "byy-h3": { "prompt_expansion_mode": "balanced" } } }
```

提示词优化在视频价格之外加收 5 积分，只有视频成功且真的用了优化后的提示词才扣；优化失败会自动用原提示词继续生成，不额外收费。实际使用的提示词在任务的 `optimized_prompt` 字段返回。

## 模型约束

| 模型 | 时长 | 分辨率 | 参考素材 | 说明 |
| --- | --- | --- | --- | --- |
| `h3-video` / `h3-video-flex` | 4–15 秒 | 480P–1080P | 最多 9 图 / 3 视频 / 3 音频 | 720P 只支持 16:9、9:16 |
| `h3-video-prism` | 4–30 秒 | 480P–1080P | 同上，但 16–30 秒不能有参考视频 | 16–30 秒只支持 480P/720P/768P 与 16:9/9:16/4:3/3:4/1:1 |
| `h3-video-frames` | 4–15 秒 | 480P–1080P | 只有首帧 / 尾帧，各最多一张 | 不能混入参考图、视频、音频；首尾帧不参与 `@图片编号` |

素材必须是**公网 HTTPS** 地址，由 BYY 抓取并校验。图片单张最大 24 MiB，宽高至少 64 像素、总像素不超过 1200 万。

## 结果交付

- `status` 为 `succeeded` 时取 `task.content.url`（签名直链，无需携带密钥），插件声明 `resultEphemeral`，宿主会立即下载落库。
- 链接失效时间以 `task.content.expires_at` 为准；平台仅提供临时存储，**生成成功后保留 7 天**，过期自动清理。
- 已结束任务的查询有频控（同一 API Key 每 10 分钟 5 次），宿主进入终态后停止轮询即可。
- 排队中的任务可以调 `cancel`（`POST /api/h3/v2/video_generation/{task_id}/cancel`）；已经开跑的任务会照常完成并扣费（409 `GENERATION_STARTED`）。

## 错误码

| HTTP | 上游 code | 场景 |
| --- | --- | --- |
| 400 | `INVALID_ARGUMENT` | 字段不合法、未列出的字段、素材地址不可抓取 |
| 401 | `UNAUTHORIZED` / `INVALID_API_KEY` | 密钥无效或不属于该站点 |
| 402 | `API_KEY_LIMIT_EXCEEDED` | 密钥累计额度用尽 |
| 404 | `TASK_NOT_FOUND` | 任务不存在（或已被清理） |
| 409 | `GENERATION_STARTED` | 任务已开始生成，不能取消 |
| 429 | `RATE_LIMITED` | 触发限流，按 `Retry-After` 退避后重试 |

错误体沿用官方 H3 格式并带 `request_id`：`{ "error": { "code", "message", "type" }, "request_id": "..." }`。排障时请附上 `request_id` 或任务 ID。

## 打包

```bash
# 在仓库根目录
node custom-plugins/build.mjs byy-h3
```

脚本先把 README 与 `docs/interface.md` 的 manifest 契约写回 `manifest.json`，再生成 `custom-plugins/byy-h3.yingce-plugin` 并打印 sha256。改了包内任何文件都要提升 `manifest.json` 的 `version`，否则导入会被摘要校验拒绝。
