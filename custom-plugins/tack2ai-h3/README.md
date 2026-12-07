# 源点动力 MiniMax H3 视频（ai.tack2ai.cn）

接入 [源点动力](https://ai.tack2ai.cn) 网关 **MiniMax H3** 的 **TD 原生协议**（`td.video.v1`）的声明式协议插件。影策后端按 TD 结构提交任务并轮询，成片从 `/content` 接口按二进制流下载落库。

```
影策后端 ──POST /v1/videos（X-TD-Contract: td.video.v1）──▶ 源点动力
   ▲                                                        │
   ├──GET /v1/videos/{id}───────────────────────────────────┘ 轮询 status → completed
   └──GET /v1/videos/{id}/content ──▶ mp4 二进制流或 302 签名直链
```

## 导入与配置

1. 后台 → 插件 → 导入插件 → 上传 `custom-plugins/tack2ai-h3.yingce-plugin`。导入后不需要重启后端。
2. 渠道管理 → 新建渠道：接口选本插件，Base URL 填 `https://ai.tack2ai.cn/v1`（插件已内置该默认值），API Key 填控制台「API 令牌」里创建的 `sk-...` 密钥。
3. 模型名照抄上游允许值：`minimax h3`（**含空格、区分大小写**）。插件不做型号别名映射，填什么就下发什么。
4. 每个模型在渠道里配置能力与价格档（清晰度 / 画幅 / 时长 / 模式）；价格档必须显式覆盖（免费也要填 0），否则用户侧不出现对应选项。

## 模式自动推导

上游要求显式传 `mode`，且每种模式的素材种类互斥。插件按实际素材推导，不需要用户手选：

| 素材情况 | 推导 `mode` | 说明 |
| --- | --- | --- |
| 有 `first_frame` 或 `last_frame` | `first_last_frame` | 必须正好一张首帧 + 一张尾帧，且不带其他素材，否则插件在提交前报错 |
| 有参考视频或参考音频 | `multi_ref` | 全模态参考 |
| 参考图 ≥ 2 张 | `multi_ref` | 多图参考 |
| 参考图正好 1 张 | `image_to_video` | 图生视频 |
| 无素材 | `text_to_video` | 文生视频，请求里不带 `input` |

## 参数映射

| 统一字段 | 上游位置 | 说明 |
| --- | --- | --- |
| `model` | `model` | 档位原样发送，缺省 `minimax h3` |
| `prompt` | `prompt` | 必填，1–7000 字符；空值在宿主侧直接拦下 |
| `images` | `input.media[].{type,url}` | 按 order 排序，role 取 `first_frame` / `last_frame`，其他 role 统一 `reference_image`；最多 9 张、单张 ≤ 50 MiB |
| `videos` | `input.media[type=reference_video]` | 参考视频最多 3 段，单段 2–15 秒、累计 ≤ 15 秒 |
| `audios` | `input.media[].type=reference_audio` | 参考音频最多 3 条，单段 2–15 秒、累计 ≤ 15 秒 |
| `duration` | `duration` | 整数秒 4–15，未设置时发 5（上游默认） |
| `aspectRatio` | `ratio` | 16:9 / 1:1 / 21:9 / 3:4 / 4:3 / 9:16 / adaptive（默认） |
| `resolution` | `resolution` | 480P / 768P（默认）/ 1080P / 2K，发送前统一转大写 |
| `watermark` | `parameters.aigc_watermark` | 默认 false |

`providerOptions` 命名空间是 `tack2ai-h3`：

```json
{ "providerOptions": { "tack2ai-h3": { "context_ir_enabled": true } } }
```

| 键 | 上游位置 | 说明 |
| --- | --- | --- |
| `context_ir_enabled` | `parameters.context_ir_enabled` | 布尔，未设置时不下发（上游默认 false） |
| `parameters` | `parameters.*` | 对象合并进 `parameters`，后写覆盖先写 |
| `body` | 顶层请求体 | 对象原样合并进请求体顶层，用来透传后续新增字段 |

## 模型约束

| 限制项 | 上游规格 |
| --- | --- |
| 提示词 | 1–7000 字符，**必填** |
| 参考素材 | 参考图 ≤ 9、参考视频 ≤ 3、参考音频 ≤ 3，合计 ≤ 12 |
| 各模式素材要求 | 文生视频不传素材；图生视频 1 张图；首尾帧 2 张图；多参考 ≥ 1 个素材 |
| 输出时长 | 4–15 秒 |
| 清晰度 / 画幅 | 1080P / 2K / 480P / 768P；16:9 / 1:1 / 21:9 / 3:4 / 4:3 / 9:16 / adaptive |
| 素材格式 | 图片 PNG / JPG / WEBP / BMP（≤ 50 MiB）；视频 MP4 / MOV；音频 MP3 / WAV / M4A |

素材必须是**公网 HTTPS** 地址，由源点动力抓取并校验。插件声明 `requiresPublicMediaUrls`，宿主没有配置服务器访问地址时会明确报错，不回退 base64。

## 结果交付

- `status` 变 `completed` 后插件调用 `GET /videos/{id}/content`；上游可能直接返回 MP4 流，也可能 `302` 跳到对象存储临时签名链接，宿主下载时按跨站规则丢带 `Authorization`。
- 成片按临时地址处理（`resultEphemeral`），由宿主立即下载并持久化。
- 创建请求带 `Idempotency-Key`（宿主幂等键，UUID）并声明 `idempotentCreate`：网络超时或断线时宿主用同一幂等键与原请求体重试，不会重复建单计费。已有任务 ID 时只查询状态，不重新提交。

## 错误码

| HTTP | 上游 code | 场景 |
| --- | --- | --- |
| 400 | `invalid_request` | 字段不合法、素材不符合要求、素材地址不可抓取 |
| 401 | `unauthorized` | API Key 缺失、无效或已禁用 |
| 403 | `forbidden` | 余额不足或无该模型访问权限 |
| 404 | `not_found` | 模型、任务或资源不存在 |
| 413 | `payload_too_large` | 上传文件或请求体超限 |
| 429 | `rate_limited` | 频率或并发达到上限，按 `Retry-After` 退避 |
| 502 / 503 / 504 | `gateway_error` / `service_busy` / `gateway_timeout` | 生成链路异常或负载保护；504 请先查询原任务状态，避免重复提交计费 |

上游错误体为 `{ "error": { "code", "message", "type", "param", "request_id" } }`，插件按 `error.message` 原样透出，排障时请附 `request_id` 或任务 ID。

## 打包

```bash
# 在仓库根目录
node custom-plugins/build.mjs tack2ai-h3
```

脚本先把 README 与 `docs/interface.md` 的 manifest 契约写回 `manifest.json`，再生成 `custom-plugins/tack2ai-h3.yingce-plugin` 并打印 sha256。改了包内任何文件都要提升 `manifest.json` 的 `version`，否则导入会被摘要校验拒绝。
