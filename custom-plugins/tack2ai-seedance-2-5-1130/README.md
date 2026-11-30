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

## 参考图编号

**支持「参考图N」。** 插件声明 `videoReferences: {layout: "references", token: "参考图{n}", dramaTailFrame: "reference-image"}`：宿主按实际发出的图片槽位核对编号 —— 多素材走顶层 `references[]` 时只统计 `type=image` 的项（参考视频/音频不占号），单图走 `input_reference.image_url` 时记为参考图1。

- 短剧正文沿用逻辑编号「参考图1」…，预演、准入与真实发送共用同一份绑定；缺图、编号越界或本次不发送的资产都会被拒绝，不会按猜测的顺序发送。
- `token` 与逻辑编号同形（`参考图{n}`），正文不会发生字面改写；换成 `@图片{n}` 之类的命名约定时才需要改写。
- 该编号合同要求宿主带有 `references` layout 读取器（读顶层 `references[]` 的 `type=image`，并回退单图 `input_reference.image_url` / `file_id`）。导入到没有这个读取器的旧后端会被拒绝（`插件包校验失败…若使用 videoReferences，请确认当前影策后端支持该参考图布局`），不会静默把参考图丢掉。
- 旧后端只能先用 1.0.2：那个版本不声明 `videoReferences`，宿主按「普通图片附件」处理（预演加资产名清单表头，正文写「王建国」「李秀兰」「家中卫生间」这类名称，出现「参考图N」会被拒绝）。后端升级后导入本版本即可原地恢复编号，渠道配置不用改。

## 短剧续接

上游把「首帧/尾帧」和「参考图」当两种互斥模式，混在一个请求里会被拒（`图生视频需要一张参考图片，请只上传一张参考图`）。所以插件声明 `dramaTailFrame: "reference-image"`：短剧续接时，**上一段的尾帧按普通参考图（`role=reference_image`）下发**，和角色、造型、场景参考图并列在同一个 `references[]` 里，全程不使用 `first_frame`。

| 本段素材 | 宿主选择的操作 | 实际请求 |
| --- | --- | --- |
| 只有上一段尾帧（渠道「最多图片引用」≤1） | `image_to_video` | 单图 `input_reference.image_url` |
| 尾帧 + 至少一张可用角色/场景参考（「最多图片引用」≥2） | `reference_to_video` | `references[]`：尾帧 `reference_image` + 各参考图，编号依次为 参考图1、参考图2… |

正文里上一段尾帧写作「参考图0」，发送前按实际槽位改写成 `参考图{n}` 的第一个（通常是 `参考图1`）；角色/场景继续用它们自己的编号。这样既保住短剧的“接着上一段”连续性，又不会触发上游的首尾帧与参考图混用限制。

## 边界

- 素材必须是网关可直接抓取的公网 URL（`requiresPublicMediaUrls`）。宿主没配置服务器访问地址时直接报错，不回退 base64。
- 声明 `detachedPolling`：提交受理后释放执行位，由任务调度回查原任务；只查询原任务，不重提收费任务。
- 成片按临时地址处理（`resultEphemeral`），由宿主立即下载并持久化。
- 上游 `DELETE` 取消入口未在文档中给出，插件不声明取消。
- 内容审核、余额、权限错误按上游 `error.code` / `error.message` 原文透出，不静默成功。

完整字段见 [docs/interface.md](docs/interface.md)。
