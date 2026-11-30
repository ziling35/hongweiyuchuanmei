# 源点动力 Seedance 2.5 视频（OpenAI 兼容）

源点动力（`https://ai.tack2ai.cn`）`doubao-seedance-2-5-260628` 的 **OpenAI 兼容协议**视频插件。一个包一个 provider，覆盖文生视频、图生视频、首尾帧和多素材参考（参考图 / 参考视频 / 参考音频）。

| 步骤 | 请求 |
| --- | --- |
| 创建 | `POST /v1/videos` |
| 查询 | `GET /v1/videos/{TASK_ID}` |
| 下载 | `GET /v1/videos/{TASK_ID}/content` |

三个请求都**不带** `X-TD-Contract` 头，只用 `Authorization: Bearer <API_KEY>`。这与 `tack2ai-seedance-25`（TD 专用协议 `td.video.v1`）是两条独立入口，可以同时安装。

## 安装与配置

1. 管理员在「插件 → 导入插件」上传 `tack2ai-seedance-2-5-1130.yingce-plugin` 并启用。
2. 在系统渠道或用户自定义渠道里选择「源点动力 Seedance 2.5 视频（OpenAI 兼容）」。
3. 填源点动力 API Key（Bearer）。Base URL 默认 `https://ai.tack2ai.cn/v1`，换网关只改主机名。
4. 模型名填 `doubao-seedance-2-5-260628`（严格区分大小写与空格），插件原样下发。

## 字段映射

| 统一字段 | 上游字段 | 边界 |
| --- | --- | --- |
| `model` | `model` | 固定 `doubao-seedance-2-5-260628` |
| `prompt` | `prompt` | 1–30000 字符，必填 |
| `duration` | `seconds` | 4–30 秒；未配置或 `-1` 下发 `"-1"`（智能时长） |
| `aspectRatio` | `size` | 像素尺寸（`1280x720`）原样；`adaptive` / `auto` / 空不发送 |
| `resolution` | `size` | `480p` / `720p` / `1080p`；`aspectRatio` 不是像素尺寸时占用 `size` |
| `images` | `input_reference.image_url` 或 `references[type=image]` | ≤30 张；单图且无其他素材走 `input_reference`，否则走 `references[]` |
| `videos` | `references[type=video]` | ≤10 段，role 固定 `reference_video` |
| `audios` | `references[type=audio]` | ≤10 条，role 固定 `reference_audio` |
| `providerOptions` | 顶层请求体合并 | 命名空间 `tack2ai-seedance-2-5-1130.body`，`$merge` 后写覆盖先写 |

`size` 是这条协议里唯一的几何字段：上游没有独立的比例/分辨率字段，所以插件按「像素尺寸 → 清晰度档位 → 比例字符串」的优先级只发一个值。需要精确控制时用 `providerOptions.tack2ai-seedance-2-5-1130.body.size` 覆盖。

## 参考图编号（本包未启用）

这个 1.0.2 包**不声明** `videoReferences`，是给还没有 `references` 参考图布局读取器的后端用的回退版：

- 宿主按「普通图片附件」协议处理本段：预演会在正文前加资产名清单表头，正文里用**角色、造型、场景、道具名称**描述画面（例如「王建国」「李秀兰」「家中卫生间」）。
- 正文出现「参考图1」「参考图2」这类编号会被预演和准入拒绝（`视频协议 tack2ai-seedance-2-5-1130 未声明参考图编号规则`）。这是刻意拒绝：不能用猜测的顺序把图片发出去。
- 后端升级到带 `references` layout（读顶层 `references[]` 的 `type=image`，并回退单图 `input_reference.image_url`）的版本后，导入下一个带 `videoReferences: {layout: "references", token: "参考图{n}"}` 的插件版本即可恢复编号能力；插件其余字段与编号无关，不需要改渠道配置。
- 包本身在旧后端上的可导入性由 `TestUploadedSeedance1130PackageInstalls` 保证（解析、校验、登记表写入、重复导入幂等）。

## 边界

- 素材必须是网关可直接抓取的公网 URL（`requiresPublicMediaUrls`）。宿主没配置服务器访问地址时直接报错，不回退 base64。
- 声明 `detachedPolling`：提交受理后释放执行位，由任务调度回查原任务；只查询原任务，不重提收费任务。
- 成片按临时地址处理（`resultEphemeral`），由宿主立即下载并持久化。
- 上游 `DELETE` 取消入口未在文档中给出，插件不声明取消。
- 内容审核、余额、权限错误按上游 `error.code` / `error.message` 原文透出，不静默成功。

完整字段见 [docs/interface.md](docs/interface.md)。
