# 源点动力 Seedance 2.5 接口字段（OpenAI 兼容）

## 协议身份

- 插件 ID：`tack2ai-seedance-2-5-1130`。
- Provider ID：`tack2ai-seedance-2-5-1130`，能力 `video`，作用域：系统渠道、用户自定义渠道、画布、创作页、Agent。
- 默认 Base URL：`https://ai.tack2ai.cn/v1`。
- 鉴权驱动：`bearer`，字段 `apiKey`，请求头 `Authorization: Bearer <API_KEY>`。
- 创建：`POST /videos`（`application/json`）。
- 查询：`GET /videos/{{taskId}}`。
- 下载：`GET /videos/{{taskId}}/content`（`Accept: video/mp4`；上游可能 `302` 到临时签名链接，跟随跨站跳转时不转发 `Authorization`）。
- 关键声明：`requiresPublicMediaUrls: true`、`detachedPolling: true`、`resultKind: video`、`resultEphemeral: true`、`videoReferences: {layout: "references", token: "参考图{n}", dramaTailFrame: "reference-image"}`（见「参考图编号」「短剧续接」）；**不声明** `idempotentCreate`、**不声明** `cancel`。

上游是 `doubao-seedance-2-5-260628` 的 **OpenAI 兼容协议**入口（不带 `X-TD-Contract`）。它与 `tack2ai-seedance-25`（`td.video.v1`，`POST /v1/videos` + `GET /v1/tasks/{id}`）是两条独立入口：路径、鉴权头和请求体都不同，互不替代。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | 源点动力 API Key，需具备该模型访问权限且账户有余额 |

## Base URL 拼接

插件声明的是相对路径 `/videos`、`/videos/{{taskId}}`、`/videos/{{taskId}}/content`，由宿主按 OpenAI 兼容默认前缀 `/v1` 拼接：

- Base URL 写 `https://ai.tack2ai.cn/v1`：`/v1` 是宿主已知版本前缀，请求路径原样接上 → `https://ai.tack2ai.cn/v1/videos`。
- Base URL 写 `https://ai.tack2ai.cn`：宿主补默认前缀 `/v1`，结果同上。
- 上游文档给出的另一种写法是 `https://ai.tack2ai.cn/openai/v1`；需要时把 Base URL 改到该前缀即可，插件路径不用动。

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 原样下发，不做型号别名猜测 |
| `prompt` | string | 是 | `prompt` | 去首尾空白；1–30000 字符，空值在插件侧直接拒绝 |
| `images` | media[] | 否 | `input_reference.image_url` 或 `references[].{type,role,url}` | 见「素材编排」 |
| `videos` | media[] | 否 | `references[type=video]` | role 固定 `reference_video` |
| `audios` | media[] | 否 | `references[type=audio]` | role 固定 `reference_audio` |
| `duration` | integer | 否 | `seconds` | 大于 0 时序列化为字符串；未配置（0）或 `-1` 下发 `"-1"` |
| `aspectRatio` | string | 否 | `size` | 像素尺寸原样；空 / `adaptive` / `auto` 不发送 |
| `resolution` | string | 否 | `size` | `aspectRatio` 不是像素尺寸时占用 `size`；两者都为空则不发 `size` |
| `providerOptions` | object | 否 | 顶层请求体合并 | 命名空间 `tack2ai-seedance-2-5-1130.body` |

没有映射的通用开关：上游这条协议没有「生成音频」「水印」字段，`request.generateAudio` / `request.watermark` 不会下发；需要时用 `providerOptions.tack2ai-seedance-2-5-1130.body` 显式补字段，由上游决定是否接受。

### `size` 的优先级

上游只有 `size` 一个几何字段（示例 `1280x720`），同时声明模型支持 `1080p` / `480p` / `720p` 清晰度档位，没有独立的比例字段。插件按下面顺序只发一个值：

1. `aspectRatio` 是像素尺寸（形如 `1280x720`，含 `x`）→ 原样下发；
2. 否则 `resolution` 有值 → 下发小写档位（`480p` / `720p` / `1080p`）；
3. 否则 `aspectRatio` 有值且不是 `adaptive` / `auto` → 原样下发（比例字符串，如 `16:9`）；
4. 都不满足 → 不发送 `size`，由上游按素材决定。

需要精确控制时用 `providerOptions.tack2ai-seedance-2-5-1130.body.size` 覆盖，`$merge` 后写覆盖先写。

### 扩展键（`providerOptions.tack2ai-seedance-2-5-1130.*`）

| 键 | 上游位置 | 说明 |
| --- | --- | --- |
| `body` | 顶层请求体 | 对象按 `$merge` 合并，后写覆盖先写；用来透传网关后续新增字段（如 `file_id`、`metadata`） |

## 素材编排

上游只有两种素材形状，且**二者互斥**：

| 条件 | 请求体 |
| --- | --- |
| 只有 1 张图片，且没有参考视频 / 参考音频 | `input_reference.image_url` 为这张图片 |
| 其他情况（图片 ≥2 张，或带参考视频 / 音频） | `references[]`，按「图片 → 视频 → 音频」顺序展开 |

`references[]` 每项是 `{type, role, url}`：

- 图片：`type=image`，`role` 取 `first_frame` / `last_frame` / `reference_image`，其他 role（含空）统一 `reference_image`；
- 视频：`type=video`，`role=reference_video`；
- 音频：`type=audio`，`role=reference_audio`。

素材顺序按 `order` 稳定排序。上游限制：参考图 ≤30、参考视频 ≤10、参考音频 ≤10、合计 ≤50；参考视频与参考音频单段 2–30 秒、累计 ≤30 秒（`edit` 模式参考视频需 4–30 秒）。上游还要求各模式素材种类匹配（文生视频不带素材、图生视频 1 张、首尾帧 2 张、多参考 ≥1 个支持类型的素材），插件只做数量与 role 归一，模式合法性由上游校验。

## 校验（提交前在插件侧失败，不发上游）

- `prompt` 去空白后不能为空；
- 参考图 ≤30、参考视频 ≤10、参考音频 ≤10、合计 ≤50；
- `duration` 为 0（未配置）、`-1` 或 4–30；
- `aspectRatio` 为空、`adaptive`、`auto`、`21:9`、`16:9`、`4:3`、`1:1`、`3:4`、`9:16`，或 `1280x720` 形式的像素尺寸；
- `resolution` 为空、`480p`、`720p`、`1080p`。

## 参考图编号

短剧的「参考图N」编号靠 `videoReferences` 合同：`layout` 决定宿主从请求体哪个字段按顺序读图片槽位，`token` 决定每个槽位在提示词里的写法。本插件声明：

```json
"videoReferences": { "layout": "references", "token": "参考图{n}", "dramaTailFrame": "reference-image" }
```

- `layout: references` 读顶层 `references[]`，只统计 `type=image` 的项（`first_frame` / `last_frame` / `reference_image` 都占号，参考视频与参考音频不占号）；没有 `references` 时回退读顶层 `input_reference.image_url`（或 `file_id`），记为参考图1。
- 宿主按实际发出的槽位顺序绑定编号：第 1 张图 = `参考图1`……。正文引用了本次不发送、或没有图片的资产时，预演与准入都会拒绝，不会按猜测顺序发送。
- `token` 与逻辑编号同形，正文不发生字面改写；要换成 `@图片{n}` 这类写法时只改 `token`（同源的火山方舟 Seedance 系列插件用 `参考图{n}`）。
- 该合同要求宿主端存在 `references` layout 读取器；装到没有这个读取器的旧后端，会在导入阶段被拒绝（`插件包校验失败…若使用 videoReferences，请确认当前影策后端支持该参考图布局`），不会静默丢参考图。
- 上游文档给出的是 `references[]` 字段形状，没有说明正文引用参考图的确切写法（`参考图1` 还是别的）。真机联调若发现模型不认该写法，只改 `token`，不用改宿主。
- 版本注记：1.0.2 是不声明该合同的回退版（旧后端可装，正文须写资产名称）；1.0.3 起恢复编号能力；1.0.4 起短剧尾帧按参考图下发（见下节），插件 ID 不变，后端升级后原地导入即可。
- 首尾帧 + 参考图的组合不再出现：`dramaTailFrame: reference-image` 让宿主的短剧续接统一走参考图模式（见「短剧续接」）。

## 短剧续接

上游把「首帧/尾帧」与「参考图」视为互斥模式，混发会被拒（`图生视频需要一张参考图片，请只上传一张参考图`）。插件用 `dramaTailFrame: "reference-image"` 声明：短剧续接时上一段尾帧按 `role=reference_image` 下发，和角色、造型、场景参考图并列在同一个 `references[]` 里，全程不带 `first_frame`。

| 本段素材 | 宿主 operation | 请求形态 |
| --- | --- | --- |
| 只有上一段尾帧（渠道「最多图片引用」≤1） | `image_to_video` | 单图 `input_reference.image_url` |
| 尾帧 + ≥1 张可用角色/场景参考（「最多图片引用」≥2） | `reference_to_video` | `references[]`：尾帧 `reference_image` 在前，其后是各参考图 |

编号：宿主给尾帧使用逻辑标签「参考图0」，发送前按实际槽位改写成 `参考图{n}` 的第一个（通常是 `参考图1`）；角色/场景沿用各自编号，正文不需要手改。若渠道模型只支持单图，把「最多图片引用」设为 1，短剧会自动退回只带尾帧的单图续接，不会把注定 400 的请求发出去。

## 状态词表

宿主按 `pending` / `processing` / `succeeded` / `failed` / `cancelled` 归一。插件先取 `status` 或 `data.status` 第一个非空值并转小写，再按下表匹配，未命中一律 `pending`（继续查询）：

| 上游取值 | 归一 |
| --- | --- |
| `completed` / `succeeded` / `success` / `done` / `finished` | `succeeded` |
| `failed` / `failure` / `error` / `expired` / `timeout` | `failed` |
| `cancelled` / `canceled` | `cancelled` |
| `in_progress` / `processing` / `running` / `generating` | `processing` |
| `queued` / `pending` / `unknown` / 其他 | `pending` |

## 响应映射

| 映射位置 | 上游路径 |
| --- | --- |
| `response.taskId` | `id` → `task_id` → `data.id` → `data.task_id` → 提交时的任务 ID |
| `response.status` | `status` / `data.status` |
| `response.message` | `error.message` → `message` → `detail` → `error` |
| `response.videos` | `video_url` → `url` → `output.video_url` → `data.video_url` → `output.url` |
| `errorPaths` | `error.code` / `code` / `error.type` |
| `messagePaths` | `error.message` / `message` / `detail` |

成片本身走 `GET /videos/{{taskId}}/content` 的二进制（可能是 `302`），标记 `resultEphemeral`，由宿主立即下载并持久化；`response.videos` 只覆盖网关直接在 JSON 里给地址的情况。

## 错误与重试

- HTTP 4xx：参数、权限、余额或内容审核问题，不重试，直接透出上游 `error.code` / `error.message`。
- HTTP 429 / 5xx / 传输错误：创建支持 `Idempotency-Key`（宿主幂等键，UUID）。上游没有承诺「同键不重复建单」，插件**不声明** `idempotentCreate`，因此创建失败不会自动重投；请到源点动力控制台确认是否已建单，再决定是否重试。
- 已有任务 ID 时优先 `GET /videos/{id}`，不要重新提交同一提示词。

## 使用示例

```bash
# 创建（文生视频，智能时长）
curl -sS -X POST 'https://ai.tack2ai.cn/v1/videos' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "doubao-seedance-2-5-260628",
    "prompt": "海边日落，镜头缓慢向前推进",
    "seconds": "-1",
    "size": "1080p"
  }'

# 创建（单图生视频）
curl -sS -X POST 'https://ai.tack2ai.cn/v1/videos' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "doubao-seedance-2-5-260628",
    "prompt": "镜头缓慢推近",
    "seconds": "8",
    "input_reference": {"image_url": "https://cdn.example.com/first-frame.png"}
  }'

# 创建（首尾帧 + 参考音频）
curl -sS -X POST 'https://ai.tack2ai.cn/v1/videos' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "doubao-seedance-2-5-260628",
    "prompt": "两个人从相拥到转身离开",
    "seconds": "8",
    "references": [
      {"type": "image", "role": "first_frame", "url": "https://cdn.example.com/a.jpg"},
      {"type": "image", "role": "last_frame", "url": "https://cdn.example.com/b.jpg"},
      {"type": "audio", "role": "reference_audio", "url": "https://cdn.example.com/c.mp3"}
    ]
  }'

# 查询与下载
curl -sS 'https://ai.tack2ai.cn/v1/videos/TASK_ID' -H "Authorization: Bearer $TACK2AI_API_KEY"
curl -sS 'https://ai.tack2ai.cn/v1/videos/TASK_ID/content' -H "Authorization: Bearer $TACK2AI_API_KEY" -o out.mp4
```

## 兼容边界

- 素材必须是上游可直接抓取的公网 URL；宿主未配置「服务器访问地址」/`CANVAS_PUBLIC_BASE_URL` 时会明确报错，不静默回退 base64。
- 只覆盖视频生成：模型列表、余额、计价、文件上传（`/v1/files`）不属于本插件；需要 `file_id` 时用 `providerOptions.tack2ai-seedance-2-5-1130.body` 透传。
- 不提供视频编辑、延长等独立入口；上游的 `edit` 语义只能通过素材角色与 `body` 扩展表达。
- 内容审核由上游执行，参数与素材合规仍可能被拒绝，错误按上游原文展示。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "tack2ai-seedance-2-5-1130",
  "name": "源点动力 Seedance 2.5 视频（OpenAI 兼容）",
  "version": "1.0.4",
  "author": "影策",
  "description": "源点动力（ai.tack2ai.cn）doubao-seedance-2-5-260628 的 OpenAI 兼容视频协议插件：POST /v1/videos 提交、GET /v1/videos/{id} 轮询、GET /v1/videos/{id}/content 下载成片。单张参考图走 input_reference，多素材走 references[]（type/role/url），请求不携带 X-TD-Contract 头。",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "源点动力 API Key",
        "required": true,
        "description": "源点动力控制台「API 令牌」页创建的 sk-...，以 Authorization: Bearer 发送。Base URL 默认 https://ai.tack2ai.cn/v1；插件只声明 /videos、/videos/{id}、/videos/{id}/content，换网关时只改主机名。"
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "tack2ai-seedance-2-5-1130",
        "label": "源点动力 Seedance 2.5 视频（OpenAI 兼容）",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://ai.tack2ai.cn/v1",
        "requiresPublicMediaUrls": true,
        "detachedPolling": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "references",
          "token": "参考图{n}",
          "dramaTailFrame": "reference-image"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "当前模型固定填 `doubao-seedance-2-5-260628`（严格区分大小写与空格）；插件原样下发，不猜型号别名。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "视频画面与运镜提示词，1–30000 字符。该 OpenAI 兼容入口把 prompt 列为必填，因此不做空值降级。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "input_reference.image_url / references[type=image]",
            "description": "最多 30 张。只有一张图片、且没有参考视频/音频时下发单图 input_reference；多图或带其他素材时改发 references[]，role 为 first_frame / last_frame / reference_image，其他 role（含空）统一 reference_image。素材必须是网关可直接抓取的公网 URL。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "references[type=video]",
            "description": "最多 10 段参考视频，role 固定 reference_video；上游限制单段 2–30 秒、累计 ≤30 秒，编辑模式需 4–30 秒。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "references[type=audio]",
            "description": "最多 10 条参考音频，role 固定 reference_audio；上游限制单段 2–30 秒、累计 ≤30 秒。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "seconds",
            "description": "固定成片秒数 4–30，按上游要求序列化为字符串；未配置（0）或 -1 时下发 \"-1\" 表示智能时长。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "size",
            "values": [
              "adaptive",
              "21:9",
              "16:9",
              "4:3",
              "1:1",
              "3:4",
              "9:16"
            ],
            "description": "像素尺寸（如 1280x720）原样下发；比例值与分辨率二选一占用 size。adaptive / auto 与空值不发送。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "size",
            "values": [
              "480p",
              "720p",
              "1080p"
            ],
            "description": "清晰度档位 480p / 720p / 1080p。aspectRatio 不是像素尺寸时，用它占用 size；两者都为空则不发送 size，由上游按素材决定。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "顶层请求体合并",
            "description": "命名空间 tack2ai-seedance-2-5-1130：`body` 对象按 $merge 合并进请求体，后写覆盖先写，用来透传网关后续新增字段（如 file_id、metadata）。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$gt": [
                {
                  "$len": {
                    "$trim": {
                      "$coalesce": [
                        {
                          "$ref": "request.prompt"
                        },
                        ""
                      ]
                    }
                  }
                },
                0
              ]
            },
            "message": "Seedance 2.5 的 OpenAI 兼容入口要求提示词不能为空"
          },
          {
            "assert": {
              "$and": [
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    30
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    10
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    },
                    10
                  ]
                },
                {
                  "$lte": [
                    {
                      "$ref": "bindings.mediaCount"
                    },
                    50
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 的素材上限是参考图 30 张、参考视频 10 段、参考音频 10 条，合计不超过 50 条"
          },
          {
            "assert": {
              "$or": [
                {
                  "$in": [
                    {
                      "$ref": "request.duration"
                    },
                    [
                      0,
                      -1
                    ]
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$ref": "request.duration"
                        },
                        4
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$ref": "request.duration"
                        },
                        30
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 的成片时长必须是 4–30 秒，-1 表示智能时长"
          },
          {
            "assert": {
              "$or": [
                {
                  "$in": [
                    {
                      "$lower": {
                        "$trim": {
                          "$coalesce": [
                            {
                              "$ref": "request.aspectRatio"
                            },
                            ""
                          ]
                        }
                      }
                    },
                    [
                      "",
                      "adaptive",
                      "auto",
                      "21:9",
                      "16:9",
                      "4:3",
                      "1:1",
                      "3:4",
                      "9:16"
                    ]
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$split": [
                          {
                            "$lower": {
                              "$trim": {
                                "$coalesce": [
                                  {
                                    "$ref": "request.aspectRatio"
                                  },
                                  ""
                                ]
                              }
                            }
                          },
                          "x"
                        ]
                      }
                    },
                    1
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 只支持 adaptive、21:9、16:9、4:3、1:1、3:4、9:16 画面比例，或 1280x720 形式的像素尺寸"
          },
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$trim": {
                      "$coalesce": [
                        {
                          "$ref": "request.resolution"
                        },
                        ""
                      ]
                    }
                  }
                },
                [
                  "",
                  "480p",
                  "720p",
                  "1080p"
                ]
              ]
            },
            "message": "Seedance 2.5 只支持 480p、720p、1080p 清晰度档位"
          }
        ],
        "requestBindings": [
          {
            "name": "mediaCount",
            "value": {
              "$len": {
                "$ref": "request.inputs"
              }
            }
          },
          {
            "name": "useReferences",
            "value": {
              "$or": [
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    1
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    },
                    0
                  ]
                }
              ]
            }
          },
          {
            "name": "singleImageUrl",
            "value": {
              "$first": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.images"
                    }
                  },
                  "as": "media",
                  "in": {
                    "$ref": "media.value"
                  }
                }
              }
            }
          }
        ],
        "create": {
          "method": "POST",
          "path": "/videos",
          "contentType": "application/json",
          "headers": {
            "Idempotency-Key": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "$merge": [
              {
                "model": {
                  "$ref": "request.model"
                },
                "prompt": {
                  "$trim": {
                    "$ref": "request.prompt"
                  }
                },
                "seconds": {
                  "$if": {
                    "condition": {
                      "$gt": [
                        {
                          "$ref": "request.duration"
                        },
                        0
                      ]
                    },
                    "then": {
                      "$toString": {
                        "$ref": "request.duration"
                      }
                    },
                    "else": "-1"
                  }
                },
                "size": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$gt": [
                          {
                            "$len": {
                              "$split": [
                                {
                                  "$lower": {
                                    "$trim": {
                                      "$coalesce": [
                                        {
                                          "$ref": "request.aspectRatio"
                                        },
                                        ""
                                      ]
                                    }
                                  }
                                },
                                "x"
                              ]
                            }
                          },
                          1
                        ]
                      },
                      "then": {
                        "$trim": {
                          "$ref": "request.aspectRatio"
                        }
                      },
                      "else": {
                        "$if": {
                          "condition": {
                            "$ne": [
                              {
                                "$trim": {
                                  "$coalesce": [
                                    {
                                      "$ref": "request.resolution"
                                    },
                                    ""
                                  ]
                                }
                              },
                              ""
                            ]
                          },
                          "then": {
                            "$lower": {
                              "$trim": {
                                "$ref": "request.resolution"
                              }
                            }
                          },
                          "else": {
                            "$if": {
                              "condition": {
                                "$in": [
                                  {
                                    "$lower": {
                                      "$trim": {
                                        "$coalesce": [
                                          {
                                            "$ref": "request.aspectRatio"
                                          },
                                          ""
                                        ]
                                      }
                                    }
                                  },
                                  [
                                    "",
                                    "adaptive",
                                    "auto"
                                  ]
                                ]
                              },
                              "then": null,
                              "else": {
                                "$trim": {
                                  "$ref": "request.aspectRatio"
                                }
                              }
                            }
                          }
                        }
                      }
                    }
                  }
                },
                "input_reference": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$not": {
                          "$ref": "bindings.useReferences"
                        }
                      },
                      "then": {
                        "image_url": {
                          "$ref": "bindings.singleImageUrl"
                        }
                      },
                      "else": null
                    }
                  }
                },
                "references": {
                  "$omitEmpty": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.useReferences"
                      },
                      "then": {
                        "$concatArrays": [
                          {
                            "$map": {
                              "from": {
                                "$sortByOrder": {
                                  "$ref": "request.images"
                                }
                              },
                              "as": "media",
                              "in": {
                                "type": "image",
                                "role": {
                                  "$switch": {
                                    "cases": [
                                      {
                                        "when": {
                                          "$in": [
                                            {
                                              "$ref": "media.role"
                                            },
                                            [
                                              "first_frame",
                                              "last_frame",
                                              "reference_image"
                                            ]
                                          ]
                                        },
                                        "then": {
                                          "$ref": "media.role"
                                        }
                                      }
                                    ],
                                    "default": "reference_image"
                                  }
                                },
                                "url": {
                                  "$ref": "media.value"
                                }
                              }
                            }
                          },
                          {
                            "$map": {
                              "from": {
                                "$sortByOrder": {
                                  "$ref": "request.videos"
                                }
                              },
                              "as": "media",
                              "in": {
                                "type": "video",
                                "role": "reference_video",
                                "url": {
                                  "$ref": "media.value"
                                }
                              }
                            }
                          },
                          {
                            "$map": {
                              "from": {
                                "$sortByOrder": {
                                  "$ref": "request.audios"
                                }
                              },
                              "as": "media",
                              "in": {
                                "type": "audio",
                                "role": "reference_audio",
                                "url": {
                                  "$ref": "media.value"
                                }
                              }
                            }
                          }
                        ]
                      },
                      "else": null
                    }
                  }
                }
              },
              {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.tack2ai-seedance-2-5-1130.body"
                  },
                  {}
                ]
              }
            ]
          }
        },
        "poll": {
          "method": "GET",
          "path": "/videos/{{taskId}}"
        },
        "result": {
          "method": "GET",
          "path": "/videos/{{taskId}}/content",
          "headers": {
            "Accept": "video/mp4"
          }
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.data.id"
              },
              {
                "$ref": "response.data.task_id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$switch": {
              "cases": [
                {
                  "when": {
                    "$in": [
                      {
                        "$lower": {
                          "$coalesce": [
                            {
                              "$ref": "response.status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            ""
                          ]
                        }
                      },
                      [
                        "completed",
                        "succeeded",
                        "success",
                        "done",
                        "finished"
                      ]
                    ]
                  },
                  "then": "succeeded"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$lower": {
                          "$coalesce": [
                            {
                              "$ref": "response.status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            ""
                          ]
                        }
                      },
                      [
                        "failed",
                        "failure",
                        "error",
                        "expired",
                        "timeout"
                      ]
                    ]
                  },
                  "then": "failed"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$lower": {
                          "$coalesce": [
                            {
                              "$ref": "response.status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            ""
                          ]
                        }
                      },
                      [
                        "cancelled",
                        "canceled"
                      ]
                    ]
                  },
                  "then": "cancelled"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$lower": {
                          "$coalesce": [
                            {
                              "$ref": "response.status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            ""
                          ]
                        }
                      },
                      [
                        "in_progress",
                        "processing",
                        "running",
                        "generating"
                      ]
                    ]
                  },
                  "then": "processing"
                }
              ],
              "default": "pending"
            }
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.message"
              },
              {
                "$ref": "response.detail"
              },
              {
                "$ref": "response.error"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.url"
              },
              {
                "$ref": "response.output.video_url"
              },
              {
                "$ref": "response.data.video_url"
              },
              {
                "$ref": "response.output.url"
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "code",
            "error.type"
          ],
          "messagePaths": [
            "error.message",
            "message",
            "detail"
          ],
          "resultKind": "video",
          "resultEphemeral": true
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
