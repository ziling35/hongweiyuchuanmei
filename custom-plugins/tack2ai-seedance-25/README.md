# 源点动力 Seedance 2.5 视频

源点动力（`https://ai.tack2ai.cn`）`td.video.v1` 视频协议插件。一个包内含一个 provider，覆盖 Seedance 2.5 的文生视频、图生视频、首尾帧补间和多模态参考四种模式：

| 步骤 | 请求 |
| --- | --- |
| 创建 | `POST /v1/videos` |
| 查询 | `GET /v1/tasks/{TASK_ID}` |
| 产物 | `GET /v1/tasks/{TASK_ID}/artifacts` |

三个请求固定带 `X-TD-Contract: td.video.v1`，鉴权用 `Authorization: Bearer <API_KEY>`。

## 安装与配置

1. 管理员在「插件 → 导入插件」上传 `tack2ai-seedance-25.yingce-plugin`，并启用插件。
2. 在系统渠道或用户自定义渠道里选择 `源点动力 Seedance 2.5 视频`。
3. 填入源点动力 API Key（Bearer）。Base URL 默认 `https://ai.tack2ai.cn/v1`；换网关时只改主机名，插件声明的 `/videos`、`/tasks/{id}` 路径不变。
4. 模型名按源点动力「模型参数」页的允许值填写：文档写作 `Seedance2.5 value`（含空格，原样照抄）。插件不做模型名映射，也不猜型号别名，填什么就下发什么。

## 模式自动推导

上游要求显式传 `mode`，且每种模式的素材种类互斥。插件按实际素材推导，不需要用户手选：

| 素材情况 | 推导 `mode` | 说明 |
| --- | --- | --- |
| 有 `first_frame` 或 `last_frame` | `first_last_frame` | 必须正好一张首帧 + 一张尾帧，且不带其他素材，否则插件在提交前报错 |
| 有参考视频或参考音频 | `multi_ref` | 全模态参考 |
| 参考图 ≥ 2 张 | `multi_ref` | 多图参考 |
| 参考图正好 1 张 | `image_to_video` | 图生视频 |
| 无素材 | `text_to_video` | 文生视频，请求里不带 `input` |

首尾帧与参考图不能混用：想在多图参考里放“开场构图”，请把 role 留空或设为 `reference_image`，不要用 `first_frame`。

## 参数

| 统一字段 | 上游字段 | 边界 |
| --- | --- | --- |
| `prompt` | `prompt` | 最长 30000 字符；与素材至少给一项 |
| `images` / `videos` / `audios` | `input.media[].{type,url}` | 参考图 ≤30、参考视频 ≤10、参考音频 ≤10，合计 ≤50 |
| `duration` | `duration` | 4–30 秒；未配置时下发 `-1`（智能时长） |
| `aspectRatio` | `ratio` | `adaptive` `21:9` `16:9` `4:3` `1:1` `3:4` `9:16`；未配置时 `adaptive` |
| `resolution` | `resolution` | `720p` `1080p`；未配置时 `720p` |
| `generateAudio` | `parameters.generate_audio` | 上游默认 true，但宿主未开音频开关时下发 false |
| `watermark` | `parameters.watermark` | 默认 false |
| `providerOptions` | `parameters.*` | 见下方扩展键 |

扩展键都在 `providerOptions.tack2ai-seedance-25` 命名空间下：`omni_reference_task_type`（`auto`/`reference`/`edit`/`extend`）、`output_format`（`mp4`/`mov`）、`priority`（0–9）、`generate_audio`、`return_last_frame`、`execution_expires_after`（3600–259200 秒），以及 `body`——对象原样合并进请求体，后写覆盖先写，用来透传后续新增字段。

## 边界

- 素材必须是源点动力可直接抓取的公网 URL（声明 `requiresPublicMediaUrls`）；宿主没有配置服务器访问地址时会明确报错，不回退 base64。
- 上游没有文档化的幂等键，插件不声明 `idempotentCreate`，创建失败不会用同一请求体重试，避免重复建单计费。已有任务 ID 时直接查询状态，不要重新提交。
- 产物地址按临时地址处理（`resultEphemeral`），由宿主立即下载并持久化。
- 上游文档没有给出任务查询与产物的响应体样例；插件对 `status` / `task_id` / 产物地址做了多路径兜底映射，实际字段见 [docs/interface.md](docs/interface.md)。真机联调时若发现新字段，补到 `response` 映射即可，不需要改后端。
- 审核：源点动力会对输入输出做内容审核，参数与素材都合规仍可能被拒绝，错误信息按上游原文展示。

完整接口见 [docs/interface.md](docs/interface.md)。
