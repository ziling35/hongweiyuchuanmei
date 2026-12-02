# 源点动力 Seedance 2.5 接口字段

## 协议身份

- 插件 ID：`tack2ai-seedance-25`。
- Provider ID：`tack2ai-seedance-25`，能力 `video`，作用域：系统渠道、用户自定义渠道、画布、创作页、Agent。
- 默认 Base URL：`https://ai.tack2ai.cn/v1`。
- 鉴权驱动：`bearer`，字段 `apiKey`，请求头 `Authorization: Bearer <API_KEY>`。
- 协议头：创建、查询、产物三个请求都固定带 `X-TD-Contract: td.video.v1`。
- 创建：`POST /videos`（`application/json`）。
- 查询：`GET /tasks/{{taskId}}`。
- 产物：`GET /tasks/{{taskId}}/artifacts`（返回 JSON 时按 `response` 映射再取一次地址；返回二进制时直接落盘）。
- 关键声明：`requiresPublicMediaUrls: true`、`resultEphemeral: true`、`resultKind: video`；未声明 `idempotentCreate`（上游没有文档化幂等键，不重试创建）。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | 源点动力 API Key，需具备该模型的视频调用权限且账户有余额 |

## Base URL 拼接

插件声明的是相对路径 `/videos`、`/tasks/{{taskId}}`、`/tasks/{{taskId}}/artifacts`，由宿主 `ChannelAPIURL` 拼接：

- Base URL 写 `https://ai.tack2ai.cn/v1`（默认）：`/v1` 已是宿主已知版本前缀，请求路径原样接上，得到 `https://ai.tack2ai.cn/v1/videos`。
- Base URL 写 `https://ai.tack2ai.cn`：宿主补默认前缀 `/v1`，结果同上。
- 换网关只改主机名，路径不用动。

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 原样下发，不做型号别名猜测 |
| `prompt` | string | 否 | `prompt` | 去掉首尾空白后下发；为空时不下发该键 |
| `images` | media[] | 否 | `input.media[].{type,url}` | role 为 `first_frame` / `last_frame` 原样作为 `type`，其他 role 一律 `reference_image` |
| `videos` | media[] | 否 | `input.media[type=reference_video]` | 统一 `reference_video` |
| `audios` | media[] | 否 | `input.media[type=reference_audio]` | 统一 `reference_audio` |
| `duration` | integer | 否 | `duration` | 大于 0 原样下发，否则下发 `-1` |
| `aspectRatio` | string | 否 | `ratio` | 未配置时 `adaptive` |
| `resolution` | string | 否 | `resolution` | 转小写后下发，未配置时 `720p` |
| `generateAudio` | boolean | 否 | `parameters.generate_audio` | `providerOptions.tack2ai-seedance-25.generate_audio` → `request.generateAudio` |
| `watermark` | boolean | 否 | `parameters.watermark` | 直接取 `request.watermark` |
| `providerOptions` | object | 否 | `parameters.*` / 请求体合并 | 见下方扩展键 |

素材顺序：图片按 `order` 排序后排在前面，其次是视频、音频。`input` 整体为空（`text_to_video`）时不下发 `input` 键。

### 扩展键（`providerOptions.tack2ai-seedance-25.*`）

| 键 | 上游位置 | 边界 |
| --- | --- | --- |
| `omni_reference_task_type` | `parameters.omni_reference_task_type` | `auto` / `reference` / `edit` / `extend`，转小写；未设置时不下发（上游默认 auto） |
| `output_format` | `parameters.output_format` | `mp4` / `mov`，转小写 |
| `priority` | `parameters.priority` | 0–9 |
| `generate_audio` | `parameters.generate_audio` | 覆盖渠道的音频开关 |
| `return_last_frame` | `parameters.return_last_frame` | 布尔；返回的尾帧按图片结果一并持久化 |
| `execution_expires_after` | `parameters.execution_expires_after` | 3600–259200 秒 |
| `body` | 顶层请求体 | 对象按 `$merge` 规则合并，后写覆盖先写，可覆盖上面任一字段 |

`parameters` 里不允许出现额外字段（上游 `允许额外字段: false`），因此没有透传开关的字段请用 `body` 覆盖，不要塞在 `parameters` 外层。

## mode 推导

上游要求 `mode` 与素材种类严格匹配，插件按 `requestBindings` 推导后下发：

| 条件（按顺序判定） | `mode` | 上游该模式的素材约束 |
| --- | --- | --- |
| 图片里出现 `first_frame` 或 `last_frame` | `first_last_frame` | 只允许 `first_frame` + `last_frame`，正好 2 项 |
| 有参考视频或参考音频 | `multi_ref` | 只允许 `reference_image` / `reference_video` / `reference_audio` |
| 参考图 ≥ 2 张 | `multi_ref` | 同上 |
| 参考图正好 1 张 | `image_to_video` | 只允许 1 张 `reference_image` |
| 无素材 | `text_to_video` | 不允许任何素材 |

校验规则（提交前在插件侧失败，不发上游）：

- 首尾帧必须正好一张 `first_frame` 加一张 `last_frame`，且不能同时带参考图、参考视频、参考音频。
- 提示词与素材不能同时为空。
- 参考图 ≤30、参考视频 ≤10、参考音频 ≤10，合计 ≤50。
- `duration` 为 0（未配置）、`-1` 或 4–30。
- `aspectRatio` ∈ `adaptive` / `21:9` / `16:9` / `4:3` / `1:1` / `3:4` / `9:16`。
- `resolution`（转小写）∈ `720p` / `1080p`。
- `omni_reference_task_type`、`output_format`、`priority`、`execution_expires_after` 按上表边界校验。

## 状态词表

宿主按 `pending` / `processing` / `succeeded` / `failed` / `cancelled` 归一。插件先把 `status`、`state`、`task_status`、`data.status`、`output.task_status` 中第一个非空值转小写，再按下表匹配，未命中一律 `pending`：

| 上游取值 | 归一 |
| --- | --- |
| `succeeded` / `success` / `completed` / `complete` / `done` / `finished` | `succeeded` |
| `failed` / `failure` / `error` / `expired` / `timeout` | `failed` |
| `cancelled` / `canceled` | `cancelled` |
| `running` / `processing` / `in_progress` / `generating` | `processing` |
| `queued` / `pending` / 其他 | `pending`（继续查询） |

产物接口返回的 JSON 里通常没有状态字段，解析后按 `pending` 处理；带媒体地址时宿主会把“已完成但没有媒体”宽限期内继续查询，拿到地址后立即收尾。

## 响应映射

| 映射位置 | 上游路径 |
| --- | --- |
| `response.taskId` | `task_id` → `id` → `data.task_id` → `data.id` → `output.task_id` → `content.task_id` → 提交时的任务 ID |
| `response.status` | `status` / `state` / `task_status` / `data.status` / `output.task_status` |
| `response.message` | `error.message` → `message` → `detail` → `error` |
| `response.videos` | `content.video_url` → `video_url` → `output.video_url` → `data.video_url` → `result.video_url` → `artifacts`（`type` ∈ video / video_url / mp4 / mov）取 `url` → `artifacts` / `outputs` / `videos` 原样列表 |
| `response.images` | `content.last_frame_url` → `last_frame_url` → `output.last_frame_url` → `data.last_frame_url` → `artifacts`（`type` ∈ image / last_frame / 图片扩展名）取 `url` |
| `response.usage` | `usage` → `data.usage` |
| `errorPaths` | `error.code` / `code` / `error.type` |
| `messagePaths` | `error.message` / `message` / `detail` |

上游文档没有附任务查询与产物接口的响应体样例，因此产物地址做了多路径兜底：真机联调时若返回的是别的字段，改 `response.videos` 的路径即可，不需要改后端代码。

## 错误与重试

- HTTP 4xx：参数、权限、余额或内容审核问题，宿主不重试，直接把上游 `error.code` / `error.message` 透出。
- HTTP 429 / 5xx / 传输错误：插件未声明幂等，创建只尝试一次；此时任务在插件侧直接失败，请到源点动力控制台确认是否已经建单，再决定是否重试。
- 已有任务 ID 时优先查询 `GET /tasks/{id}`，不要重新提交同一提示词。

## 使用示例

等价于直接用源点动力网关调用（文生视频）：

```bash
curl -sS -X POST 'https://ai.tack2ai.cn/v1/videos' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'X-TD-Contract: td.video.v1' \
  -H 'Content-Type: application/json' \
  -d '{
  "model": "Seedance2.5 value",
  "prompt": "海边日落，镜头缓慢推进",
  "duration": -1,
  "ratio": "adaptive",
  "resolution": "720p",
  "mode": "text_to_video",
  "parameters": {"generate_audio": true, "watermark": false}
}'

curl -sS 'https://ai.tack2ai.cn/v1/tasks/TASK_ID' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'X-TD-Contract: td.video.v1'

curl -sS 'https://ai.tack2ai.cn/v1/tasks/TASK_ID/artifacts' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'X-TD-Contract: td.video.v1'
```

首尾帧补间的请求体由插件自动补 `mode`：

```json
{
  "model": "Seedance2.5 value",
  "prompt": "两个人从相拥到转身离开",
  "duration": 8,
  "ratio": "adaptive",
  "resolution": "720p",
  "mode": "first_last_frame",
  "parameters": {"generate_audio": true, "watermark": false},
  "input": {
    "media": [
      {"type": "first_frame", "url": "https://cdn.example.com/a.jpg"},
      {"type": "last_frame", "url": "https://cdn.example.com/b.jpg"}
    ]
  }
}
```

## 兼容边界

- 素材必须是上游可直接抓取的公网 URL；宿主未配置「服务器访问地址」/`CANVAS_PUBLIC_BASE_URL` 时会明确报错，不静默回退 base64。
- 覆盖范围是视频生成：`GET /tasks/{id}` 与 `GET /tasks/{id}/artifacts` 之外的模型列表、余额、计价接口不属于本插件。
- 画布和创作页只按 `text_to_video` / `image_to_video` / `first_last_frame` / `multi_ref` 四种模式出片，不提供单独的视频编辑、延长入口；需要上游按编辑或延长处理时，用 `providerOptions.tack2ai-seedance-25.omni_reference_task_type` 显式指定，并按上游要求同时给素材与提示词。
- 比例、分辨率、音频等未配置项按上游文档默认值补齐（`adaptive` / `720p` / `false`），插件不按型号猜档位；超出范围由上游返回错误，错误信息原样透出。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "tack2ai-seedance-25",
  "name": "源点动力 Seedance 2.5 视频",
  "version": "1.0.0",
  "author": "影策",
  "description": "源点动力（ai.tack2ai.cn）td.video.v1 视频协议插件：POST /videos 提交、GET /tasks/{id} 轮询、GET /tasks/{id}/artifacts 取产物，请求固定带 X-TD-Contract: td.video.v1。按首帧尾帧、单图生视频、多模态参考自动推导 mode 字段，素材以公网 URL 直接下发。",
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
        "description": "在源点动力控制台创建的 API 密钥，以 Bearer 方式发送。Base URL 默认 https://ai.tack2ai.cn/v1；换网关时只改主机名，插件声明的 /videos、/tasks/{id} 路径不变。"
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "tack2ai-seedance-25",
        "label": "源点动力 Seedance 2.5 视频",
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
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "源点动力文档给出的模型标识为 `Seedance2.5 value`（含空格，按其「模型参数」页允许值原样填写）；换了渠道别名时按该渠道实际可调用的模型标识填写，插件原样下发。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": false,
            "mapping": "prompt",
            "description": "文本提示词，最长 30000 字符。纯参考素材生成、首尾帧补间允许不写提示词，因此不做必填校验；提示词与素材至少要有一项。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "input.media[type=first_frame|last_frame|reference_image]",
            "description": "最多 30 张。role 为 first_frame / last_frame 时作为首帧/尾帧下发，其他 role（含空）统一按 reference_image 下发。首尾帧必须成对且不能与参考图、参考视频、参考音频混用。素材必须是源点动力可直接抓取的公网 URL。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "input.media[type=reference_video]",
            "description": "最多 10 段参考视频，统一按 reference_video 下发；带参考视频即进入 multi_ref 模式（不是视频编辑接口）。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "input.media[type=reference_audio]",
            "description": "最多 10 条参考音频，统一按 reference_audio 下发；带参考音频即进入 multi_ref 模式。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "成片秒数 4–30；未配置时下发 -1，表示由模型按素材和提示词智能选时长。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio",
            "values": [
              "adaptive",
              "21:9",
              "16:9",
              "4:3",
              "1:1",
              "3:4",
              "9:16"
            ],
            "description": "输出画面比例；未配置时下发 adaptive。首帧/首尾帧任务建议留 adaptive，按输入图自身比例出片。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "values": [
              "720p",
              "1080p"
            ],
            "description": "输出分辨率档位 720p / 1080p；未配置时下发 720p。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "required": false,
            "mapping": "parameters.generate_audio",
            "description": "是否生成音频。上游默认 true，但宿主未开启「生成音频」时下发 false；需要有声视频请在视频能力面板开启该开关，或用 providerOptions.tack2ai-seedance-25.generate_audio 强制覆盖。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "required": false,
            "mapping": "parameters.watermark",
            "description": "是否添加水印，上游默认 false。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "parameters.* / input.media extra",
            "description": "命名空间 tack2ai-seedance-25：omni_reference_task_type（auto/reference/edit/extend）、output_format（mp4/mov）、priority（0–9）、generate_audio、return_last_frame、execution_expires_after（3600–259200 秒），以及 body（对象原样合并进请求体，后写覆盖先写）。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$or": [
                {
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
                {
                  "$gt": [
                    {
                      "$ref": "bindings.mediaCount"
                    },
                    0
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 需要提示词或至少一个输入素材，不能两者都为空"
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
                  "$eq": [
                    {
                      "$ref": "bindings.frameCount"
                    },
                    0
                  ]
                },
                {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.firstFrameCount"
                        },
                        1
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.lastFrameCount"
                        },
                        1
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.referenceImageCount"
                        },
                        0
                      ]
                    },
                    {
                      "$not": {
                        "$ref": "bindings.hasVideo"
                      }
                    },
                    {
                      "$not": {
                        "$ref": "bindings.hasAudio"
                      }
                    }
                  ]
                }
              ]
            },
            "message": "首尾帧模式必须正好一张首帧（first_frame）加一张尾帧（last_frame），且不能与参考图、参考视频、参考音频混用；只给一张开场图请把 role 设为 reference_image 走单图生视频"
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
                  "$not": {
                    "$ref": "request.aspectRatio"
                  }
                },
                {
                  "$in": [
                    {
                      "$lower": {
                        "$ref": "request.aspectRatio"
                      }
                    },
                    [
                      "adaptive",
                      "21:9",
                      "16:9",
                      "4:3",
                      "1:1",
                      "3:4",
                      "9:16"
                    ]
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 只支持 adaptive、21:9、16:9、4:3、1:1、3:4、9:16 画面比例"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "request.resolution"
                  }
                },
                {
                  "$in": [
                    {
                      "$lower": {
                        "$ref": "request.resolution"
                      }
                    },
                    [
                      "720p",
                      "1080p"
                    ]
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 只支持 720p、1080p 分辨率"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "request.providerOptions.tack2ai-seedance-25.omni_reference_task_type"
                  }
                },
                {
                  "$in": [
                    {
                      "$lower": {
                        "$ref": "request.providerOptions.tack2ai-seedance-25.omni_reference_task_type"
                      }
                    },
                    [
                      "auto",
                      "reference",
                      "edit",
                      "extend"
                    ]
                  ]
                }
              ]
            },
            "message": "omni_reference_task_type 仅支持 auto、reference、edit、extend"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "request.providerOptions.tack2ai-seedance-25.output_format"
                  }
                },
                {
                  "$in": [
                    {
                      "$lower": {
                        "$ref": "request.providerOptions.tack2ai-seedance-25.output_format"
                      }
                    },
                    [
                      "mp4",
                      "mov"
                    ]
                  ]
                }
              ]
            },
            "message": "output_format 仅支持 mp4、mov"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "request.providerOptions.tack2ai-seedance-25.priority"
                  }
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$ref": "request.providerOptions.tack2ai-seedance-25.priority"
                        },
                        0
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$ref": "request.providerOptions.tack2ai-seedance-25.priority"
                        },
                        9
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "priority 需在 0–9 之间"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$ref": "request.providerOptions.tack2ai-seedance-25.execution_expires_after"
                  }
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$ref": "request.providerOptions.tack2ai-seedance-25.execution_expires_after"
                        },
                        3600
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$ref": "request.providerOptions.tack2ai-seedance-25.execution_expires_after"
                        },
                        259200
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "execution_expires_after 需在 3600–259200 秒之间"
          }
        ],
        "requestBindings": [
          {
            "name": "firstFrameCount",
            "value": {
              "$len": {
                "$filter": {
                  "from": {
                    "$ref": "request.images"
                  },
                  "as": "media",
                  "where": {
                    "$eq": [
                      {
                        "$ref": "media.role"
                      },
                      "first_frame"
                    ]
                  }
                }
              }
            }
          },
          {
            "name": "lastFrameCount",
            "value": {
              "$len": {
                "$filter": {
                  "from": {
                    "$ref": "request.images"
                  },
                  "as": "media",
                  "where": {
                    "$eq": [
                      {
                        "$ref": "media.role"
                      },
                      "last_frame"
                    ]
                  }
                }
              }
            }
          },
          {
            "name": "frameCount",
            "value": {
              "$add": [
                {
                  "$ref": "bindings.firstFrameCount"
                },
                {
                  "$ref": "bindings.lastFrameCount"
                }
              ]
            }
          },
          {
            "name": "referenceImageCount",
            "value": {
              "$len": {
                "$filter": {
                  "from": {
                    "$ref": "request.images"
                  },
                  "as": "media",
                  "where": {
                    "$not": {
                      "$in": [
                        {
                          "$ref": "media.role"
                        },
                        [
                          "first_frame",
                          "last_frame"
                        ]
                      ]
                    }
                  }
                }
              }
            }
          },
          {
            "name": "hasVideo",
            "value": {
              "$gt": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                0
              ]
            }
          },
          {
            "name": "hasAudio",
            "value": {
              "$gt": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                0
              ]
            }
          },
          {
            "name": "mediaCount",
            "value": {
              "$len": {
                "$ref": "request.inputs"
              }
            }
          },
          {
            "name": "mode",
            "value": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$gt": [
                        {
                          "$ref": "bindings.frameCount"
                        },
                        0
                      ]
                    },
                    "then": "first_last_frame"
                  },
                  {
                    "when": {
                      "$or": [
                        {
                          "$ref": "bindings.hasVideo"
                        },
                        {
                          "$ref": "bindings.hasAudio"
                        }
                      ]
                    },
                    "then": "multi_ref"
                  },
                  {
                    "when": {
                      "$gt": [
                        {
                          "$ref": "bindings.referenceImageCount"
                        },
                        1
                      ]
                    },
                    "then": "multi_ref"
                  },
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "bindings.referenceImageCount"
                        },
                        1
                      ]
                    },
                    "then": "image_to_video"
                  }
                ],
                "default": "text_to_video"
              }
            }
          }
        ],
        "create": {
          "method": "POST",
          "path": "/videos",
          "contentType": "application/json",
          "headers": {
            "X-TD-Contract": "td.video.v1"
          },
          "body": {
            "$merge": [
              {
                "model": {
                  "$ref": "request.model"
                },
                "prompt": {
                  "$omitEmpty": {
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
                "duration": {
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
                      "$ref": "request.duration"
                    },
                    "else": -1
                  }
                },
                "ratio": {
                  "$coalesce": [
                    {
                      "$ref": "request.aspectRatio"
                    },
                    "adaptive"
                  ]
                },
                "resolution": {
                  "$lower": {
                    "$coalesce": [
                      {
                        "$ref": "request.resolution"
                      },
                      "720p"
                    ]
                  }
                },
                "mode": {
                  "$ref": "bindings.mode"
                },
                "parameters": {
                  "execution_expires_after": {
                    "$omitEmpty": {
                      "$ref": "request.providerOptions.tack2ai-seedance-25.execution_expires_after"
                    }
                  },
                  "generate_audio": {
                    "$coalesce": [
                      {
                        "$ref": "request.providerOptions.tack2ai-seedance-25.generate_audio"
                      },
                      {
                        "$ref": "request.generateAudio"
                      }
                    ]
                  },
                  "omni_reference_task_type": {
                    "$omitEmpty": {
                      "$lower": {
                        "$ref": "request.providerOptions.tack2ai-seedance-25.omni_reference_task_type"
                      }
                    }
                  },
                  "output_format": {
                    "$omitEmpty": {
                      "$lower": {
                        "$ref": "request.providerOptions.tack2ai-seedance-25.output_format"
                      }
                    }
                  },
                  "priority": {
                    "$omitEmpty": {
                      "$ref": "request.providerOptions.tack2ai-seedance-25.priority"
                    }
                  },
                  "return_last_frame": {
                    "$omitEmpty": {
                      "$ref": "request.providerOptions.tack2ai-seedance-25.return_last_frame"
                    }
                  },
                  "watermark": {
                    "$ref": "request.watermark"
                  }
                },
                "input": {
                  "$omitEmpty": {
                    "media": {
                      "$omitEmpty": {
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
                                "type": {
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
                                              "last_frame"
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
                                "type": "reference_video",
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
                                "type": "reference_audio",
                                "url": {
                                  "$ref": "media.value"
                                }
                              }
                            }
                          }
                        ]
                      }
                    }
                  }
                }
              },
              {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.tack2ai-seedance-25.body"
                  },
                  {}
                ]
              }
            ]
          }
        },
        "poll": {
          "method": "GET",
          "path": "/tasks/{{taskId}}",
          "headers": {
            "X-TD-Contract": "td.video.v1"
          }
        },
        "result": {
          "method": "GET",
          "path": "/tasks/{{taskId}}/artifacts",
          "headers": {
            "X-TD-Contract": "td.video.v1"
          }
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.id"
              },
              {
                "$ref": "response.data.task_id"
              },
              {
                "$ref": "response.data.id"
              },
              {
                "$ref": "response.output.task_id"
              },
              {
                "$ref": "response.content.task_id"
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
                              "$ref": "response.state"
                            },
                            {
                              "$ref": "response.task_status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            {
                              "$ref": "response.output.task_status"
                            },
                            ""
                          ]
                        }
                      },
                      [
                        "succeeded",
                        "success",
                        "completed",
                        "complete",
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
                              "$ref": "response.state"
                            },
                            {
                              "$ref": "response.task_status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            {
                              "$ref": "response.output.task_status"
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
                              "$ref": "response.state"
                            },
                            {
                              "$ref": "response.task_status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            {
                              "$ref": "response.output.task_status"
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
                              "$ref": "response.state"
                            },
                            {
                              "$ref": "response.task_status"
                            },
                            {
                              "$ref": "response.data.status"
                            },
                            {
                              "$ref": "response.output.task_status"
                            },
                            ""
                          ]
                        }
                      },
                      [
                        "running",
                        "processing",
                        "in_progress",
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
                "$ref": "response.content.video_url"
              },
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.output.video_url"
              },
              {
                "$ref": "response.data.video_url"
              },
              {
                "$ref": "response.result.video_url"
              },
              {
                "$map": {
                  "from": {
                    "$filter": {
                      "from": {
                        "$coalesce": [
                          {
                            "$ref": "response.artifacts"
                          },
                          {
                            "$ref": "response.data.artifacts"
                          },
                          {
                            "$ref": "response.output.artifacts"
                          },
                          {
                            "$ref": "response.outputs"
                          },
                          {
                            "$ref": "response.videos"
                          },
                          []
                        ]
                      },
                      "as": "artifact",
                      "where": {
                        "$in": [
                          {
                            "$lower": {
                              "$ref": "artifact.type"
                            }
                          },
                          [
                            "video",
                            "video_url",
                            "mp4",
                            "mov"
                          ]
                        ]
                      }
                    }
                  },
                  "as": "artifact",
                  "in": {
                    "$ref": "artifact.url"
                  }
                }
              },
              {
                "$coalesce": [
                  {
                    "$ref": "response.artifacts"
                  },
                  {
                    "$ref": "response.data.artifacts"
                  },
                  {
                    "$ref": "response.output.artifacts"
                  },
                  {
                    "$ref": "response.outputs"
                  },
                  {
                    "$ref": "response.videos"
                  }
                ]
              }
            ]
          },
          "images": {
            "$coalesce": [
              {
                "$ref": "response.content.last_frame_url"
              },
              {
                "$ref": "response.last_frame_url"
              },
              {
                "$ref": "response.output.last_frame_url"
              },
              {
                "$ref": "response.data.last_frame_url"
              },
              {
                "$map": {
                  "from": {
                    "$filter": {
                      "from": {
                        "$coalesce": [
                          {
                            "$ref": "response.artifacts"
                          },
                          {
                            "$ref": "response.data.artifacts"
                          },
                          {
                            "$ref": "response.output.artifacts"
                          },
                          {
                            "$ref": "response.outputs"
                          },
                          []
                        ]
                      },
                      "as": "artifact",
                      "where": {
                        "$in": [
                          {
                            "$lower": {
                              "$ref": "artifact.type"
                            }
                          },
                          [
                            "image",
                            "image_url",
                            "last_frame",
                            "png",
                            "jpg",
                            "jpeg",
                            "webp"
                          ]
                        ]
                      }
                    }
                  },
                  "as": "artifact",
                  "in": {
                    "$ref": "artifact.url"
                  }
                }
              }
            ]
          },
          "usage": {
            "$coalesce": [
              {
                "$ref": "response.usage"
              },
              {
                "$ref": "response.data.usage"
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
