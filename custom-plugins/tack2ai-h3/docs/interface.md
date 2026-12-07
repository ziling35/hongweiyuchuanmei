# 源点动力 MiniMax H3 接口字段

## 协议身份

- 插件 ID：`tack2ai-h3`。
- Provider ID：`tack2ai-h3`，能力 `video`，作用域：系统渠道、用户自定义渠道、画布、创作页、Agent。
- 默认 Base URL：`https://ai.tack2ai.cn/v1`。
- 鉴权驱动：`bearer`，字段 `apiKey`，请求头 `Authorization: Bearer <API_KEY>`。
- 协议头：创建与查询固定带 `X-TD-Contract: td.video.v1`。
- 创建：`POST /videos`（`application/json`），另带 `Idempotency-Key`（宿主幂等键）。
- 查询：`GET /videos/{{taskId}}`。
- 结果：`GET /videos/{{taskId}}/content`，返回 MP4 二进制流或 `302` 跳到对象存储临时签名链接；宿主只做一次下载，不解析 JSON 清单。
- 关键声明：`requiresPublicMediaUrls: true`、`idempotentCreate: true`、`resultKind: video`、`resultEphemeral: true`、`intervalSeconds: 10`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | 源点动力 API Key（`sk-...`），需具备 MiniMax H3 调用权限且账户有余额 |

## Base URL 拼接

插件声明的是相对路径 `/videos`、`/videos/{{taskId}}`、`/videos/{{taskId}}/content`，由宿主按渠道 Base URL 拼接：

- Base URL 写 `https://ai.tack2ai.cn/v1`（默认）：`/v1` 已是宿主已知版本前缀，请求路径原样接上，得到 `https://ai.tack2ai.cn/v1/videos`。
- Base URL 写 `https://ai.tack2ai.cn`：宿主补默认前缀 `/v1`，结果同上。
- 换网关只改主机名，路径不用动。

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 原样下发。上游文档固定值 `minimax h3`（含空格、严格区分大小写） |
| `prompt` | string | 是 | `prompt` | 去掉首尾空白后下发，1–7000 字符 |
| `images` | media[] | 否 | `input.media[].{type,url}` | role 为 `first_frame` / `last_frame` 原样作为 `type`，其他 role 一律 `reference_image` |
| `videos` | media[] | 否 | `input.media[type=reference_video]` | 统一 `reference_video` |
| `audios` | media[] | 否 | `input.media[type=reference_audio]` | 统一 `reference_audio` |
| `duration` | integer | 否 | `duration` | 大于 0 原样下发（4–15），否则下发 5 |
| `aspectRatio` | string | 否 | `ratio` | 未配置时 `adaptive` |
| `resolution` | string | 否 | `resolution` | 去掉空白后转大写，未配置时 `768P` |
| `watermark` | boolean | 否 | `parameters.aigc_watermark` | 直接取 `request.watermark`，默认 false |
| `providerOptions` | object | 否 | `parameters.*` / 请求体合并 | 见下方扩展键 |

素材顺序：图片按 `order` 排序后排在前面，其次是参考视频、参考音频。`input` 整体为空（`text_to_video`）时不下发 `input` 键。

### 扩展键（`providerOptions.tack2ai-h3.*`）

| 键 | 上游位置 | 边界 |
| --- | --- | --- |
| `context_ir_enabled` | `parameters.context_ir_enabled` | 布尔；未设置时不下发（上游默认 false） |
| `parameters` | `parameters.*` | 对象按 `$merge` 合并，后写覆盖先写 |
| `body` | 顶层请求体 | 对象按 `$merge` 合并进请求体顶层，后写覆盖先写，用来透传后续新增字段 |

上游 `parameters` 只声明了 `aigc_watermark` 与 `context_ir_enabled`；需要其他字段时用 `body` 覆盖，不要塞在 `parameters` 外层。

## mode 推导

上游要求 `mode` 与素材种类严格匹配，插件按 `requestBindings` 推导后下发：

| 条件（按顺序判定） | `mode` | 上游该模式的素材约束 |
| --- | --- | --- |
| 图片里出现 `first_frame` 或 `last_frame` | `first_last_frame` | 只允许 `first_frame` + `last_frame`，正好 2 项 |
| 有参考视频或参考音频 | `multi_ref` | 只允许 `reference_image` / `reference_video` / `reference_audio` |
| 参考图 ≥ 2 张 | `multi_ref` | 同上 |
| 参考图正好 1 张 | `image_to_video` | 只允许 1 张参考图 |
| 无素材 | `text_to_video` | 不允许任何素材 |

校验规则（提交前在插件侧失败，不发上游）：

- 提示词去空白后长度 1–7000。
- 首尾帧必须正好一张 `first_frame` 加一张 `last_frame`，且不能同时带参考图、参考视频、参考音频。
- 参考图 ≤ 9、参考视频 ≤ 3、参考音频 ≤ 3，合计 ≤ 12。
- `duration` 为 0（未配置）或 4–15。
- `aspectRatio` ∈ `adaptive` / `21:9` / `16:9` / `4:3` / `1:1` / `3:4` / `9:16`。
- `resolution`（转小写）∈ `480p` / `768p` / `1080p` / `2k`。

参考视频单段 2–15 秒、累计 ≤ 15 秒，参考音频单段 2–15 秒、累计 ≤ 15 秒：这两条按素材时长判定，插件只能从 `metadata.durationMs` 读到宿主已知的时长，无法在提交前完整校验，由上游返回错误时原样透出。

## 状态词表

宿主按 `pending` / `processing` / `succeeded` / `failed` / `cancelled` 归一。插件先把 `status`、`state`、`task_status`、`data.status` 中第一个非空值转小写，再按下表匹配，未命中一律 `pending`：

| 上游取值 | 归一 |
| --- | --- |
| `completed` / `succeeded` / `success` / `complete` / `done` / `finished` | `succeeded` |
| `failed` / `failure` / `error` / `expired` / `timeout` | `failed` |
| `cancelled` / `canceled` | `cancelled` |
| `in_progress` / `running` / `processing` / `generating` | `processing` |
| `queued` / `pending` / `unknown` / 其他 | `pending`（继续查询） |

上游 `unknown` 不在文档给出的终态里，插件按 `pending` 继续轮询，靠宿主的总时限收尾。

## 响应映射

| 映射位置 | 上游路径 |
| --- | --- |
| `response.taskId` | `id` → `task_id` → `data.id` → `data.task_id` → `output.task_id` → 提交时的任务 ID |
| `response.status` | `status` / `state` / `task_status` / `data.status` |
| `response.message` | `error.message` → `message` → `detail` → `error` |
| `response.videos` | `content.video_url` → `video_url` → `output.video_url` → `data.video_url`（上游 TD 轮询不返回成片地址，正常走独立 `/content` 下载） |
| `errorPaths` | `error.code` / `error.type` / `code` |
| `messagePaths` | `error.message` / `message` / `detail` |

## 错误与重试

- HTTP 4xx：参数、权限、余额或内容审核问题，宿主不重试，直接把上游 `error.message` 透出（`request_id` 在错误体里）。
- HTTP 429：按 `Retry-After` 退避，插件不自行重试。
- HTTP 502 / 503 / 504 与传输错误：插件声明 `idempotentCreate`，创建阶段宿主最多用同一 `Idempotency-Key` 与原请求体重试 3 次；`504` 时网关可能已建单，恢复链路凭宿主幂等键与原任务 ID 查询，不重新提交。
- 结果下载：`/content` 返回 `302` 时宿主跟随跳转，跨站重定向丢弃 `Authorization` 并只允许 HTTPS；下载失败按视频下载重试策略重试，仍失败则任务失败，不落空素材。

## 使用示例

等价于直接用源点动力网关调用（文生视频）：

```bash
curl -sS -X POST 'https://ai.tack2ai.cn/v1/videos' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'X-TD-Contract: td.video.v1' \
  -H 'Idempotency-Key: 00000000-0000-4000-8000-000000000001' \
  -H 'Content-Type: application/json' \
  -d '{
  "model": "minimax h3",
  "prompt": "海边日落，镜头缓慢向前推进",
  "mode": "text_to_video",
  "duration": 5,
  "ratio": "16:9",
  "resolution": "768P",
  "parameters": {"aigc_watermark": false}
}'

curl -sS 'https://ai.tack2ai.cn/v1/videos/TASK_ID' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" \
  -H 'X-TD-Contract: td.video.v1'

curl -sS -L 'https://ai.tack2ai.cn/v1/videos/TASK_ID/content' \
  -H "Authorization: Bearer $TACK2AI_API_KEY" -o out.mp4
```

首尾帧请求体由插件自动补 `mode` 与 `input.media`：

```json
{
  "model": "minimax h3",
  "prompt": "两个人从相拥到转身离开",
  "mode": "first_last_frame",
  "duration": 8,
  "ratio": "adaptive",
  "resolution": "1080P",
  "parameters": {"aigc_watermark": false},
  "input": {
    "media": [
      {"type": "first_frame", "url": "https://cdn.example.com/a.jpg"},
      {"type": "last_frame", "url": "https://cdn.example.com/b.jpg"}
    ]
  }
}
```

## 兼容边界

- 素材必须是上游可直接抓取的公网 HTTPS URL；宿主未配置「服务器访问地址」/`CANVAS_PUBLIC_BASE_URL` 时会明确报错，不静默回退 base64。
- 上游另有 OpenAI 兼容入口（`POST /openai/v1/videos`、`GET /openai/v1/videos/{id}`、`GET /openai/v1/videos/{id}/content`，`seconds` / `size` / `input_reference` / `references[]` 字段）。本包走 TD 原生协议，只覆盖 TD 路径；需要 OpenAI 兼容写法时另建插件包。
- 画布和创作页只按 `text_to_video` / `image_to_video` / `first_last_frame` / `multi_ref` 四种模式出片，不提供单独的视频编辑、延长入口。
- 插件未声明 `videoReferences`：短剧正文里的「参考图N」编号目前不被协议识别，请在正文里用资产名称描述，不要写编号；需要编号布局时补 `input-media-top-prompt` 读取器对应的合同即可（不改后端）。
- 比例、清晰度、时长等未配置项按上游默认值补齐（`adaptive` / `768P` / `5` 秒），插件不按型号猜档位；超出范围由上游返回错误，错误信息原样透出。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "tack2ai-h3",
  "name": "源点动力 MiniMax H3 视频",
  "version": "1.0.0",
  "author": "影策",
  "description": "源点动力（ai.tack2ai.cn）MiniMax H3 的 td.video.v1 视频协议插件：POST /videos 提交（带 X-TD-Contract: td.video.v1 与幂等键）、GET /videos/{id} 轮询、GET /videos/{id}/content 取成片。按首尾帧、单图生视频、多模态参考自动推导 mode，素材以公网 URL 直接下发。",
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
        "description": "在源点动力控制台「API 令牌」页面创建的密钥（sk-...），以 Bearer 方式发送。Base URL 默认 https://ai.tack2ai.cn/v1；换网关时只改主机名，插件声明的 /videos、/videos/{id}、/videos/{id}/content 路径不变。"
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "tack2ai-h3",
        "label": "源点动力 MiniMax H3 视频",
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
        "idempotentCreate": true,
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
            "description": "源点动力文档给出的模型标识为 `minimax h3`（含空格，严格区分大小写，按其「模型参数」页允许值原样填写）；换了渠道别名时按该渠道实际可调用的模型标识填写，插件原样下发。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "视频画面与运镜提示词，1–7000 字符。上游把 prompt 列为必填，文生视频、图生视频、首尾帧和多参考模式都要写提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "input.media[type=first_frame|last_frame|reference_image]",
            "description": "最多 9 张、单张 ≤ 50 MiB。role 为 first_frame / last_frame 时作为首帧/尾帧下发，其他 role（含空）统一按 reference_image 下发。首尾帧必须成对且不能与参考图、参考视频、参考音频混用。素材必须是源点动力可直接抓取的公网 HTTPS URL。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "input.media[type=reference_video]",
            "description": "最多 3 段参考视频，统一按 reference_video 下发；单段 2–15 秒且累计 ≤ 15 秒，带参考视频即进入 multi_ref 模式。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "input.media[type=reference_audio]",
            "description": "最多 3 条参考音频，统一按 reference_audio 下发；单段 2–15 秒且累计 ≤ 15 秒，带参考音频即进入 multi_ref 模式。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "成片秒数 4–15；未配置时下发上游默认的 5 秒。"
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
              "480p",
              "768p",
              "1080p",
              "2k"
            ],
            "description": "输出清晰度档位 480P / 768P / 1080P / 2K；上游按大写档位字面值校验，插件发送前统一转大写。未配置时下发 768P（上游默认）。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "required": false,
            "mapping": "parameters.aigc_watermark",
            "description": "是否添加 AIGC 水印，上游默认 false。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "parameters.* / 请求体合并",
            "description": "命名空间 tack2ai-h3：context_ir_enabled（布尔，透传上游同名参数）、parameters（对象合并进 parameters，后写覆盖先写）、body（对象原样合并进请求体顶层，用来透传后续新增字段）。"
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
            "message": "MiniMax H3 必须填写提示词：上游把 prompt 列为必填，文生视频和纯参考素材生成都要写"
          },
          {
            "assert": {
              "$lte": [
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
                7000
              ]
            },
            "message": "MiniMax H3 的提示词最长 7000 字符"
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
                    9
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    3
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    },
                    3
                  ]
                },
                {
                  "$lte": [
                    {
                      "$ref": "bindings.mediaCount"
                    },
                    12
                  ]
                }
              ]
            },
            "message": "MiniMax H3 的素材上限是参考图 9 张、参考视频 3 段、参考音频 3 条，合计不超过 12 条"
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
                  "$eq": [
                    {
                      "$ref": "request.duration"
                    },
                    0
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
                        15
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "MiniMax H3 的成片时长必须是 4–15 秒，未配置时按上游默认 5 秒"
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
            "message": "MiniMax H3 只支持 adaptive、21:9、16:9、4:3、1:1、3:4、9:16 画面比例"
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
                      "480p",
                      "768p",
                      "1080p",
                      "2k"
                    ]
                  ]
                }
              ]
            },
            "message": "MiniMax H3 只支持 480P、768P、1080P、2K 清晰度档位"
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
            "X-TD-Contract": "td.video.v1",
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
                    "$coalesce": [
                      {
                        "$ref": "request.prompt"
                      },
                      ""
                    ]
                  }
                },
                "mode": {
                  "$ref": "bindings.mode"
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
                    "else": 5
                  }
                },
                "ratio": {
                  "$coalesce": [
                    {
                      "$trim": {
                        "$ref": "request.aspectRatio"
                      }
                    },
                    "adaptive"
                  ]
                },
                "resolution": {
                  "$upper": {
                    "$coalesce": [
                      {
                        "$trim": {
                          "$ref": "request.resolution"
                        }
                      },
                      "768p"
                    ]
                  }
                },
                "parameters": {
                  "$merge": [
                    {
                      "aigc_watermark": {
                        "$ref": "request.watermark"
                      },
                      "context_ir_enabled": {
                        "$omitEmpty": {
                          "$ref": "request.providerOptions.tack2ai-h3.context_ir_enabled"
                        }
                      }
                    },
                    {
                      "$coalesce": [
                        {
                          "$ref": "request.providerOptions.tack2ai-h3.parameters"
                        },
                        {}
                      ]
                    }
                  ]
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
                    "$ref": "request.providerOptions.tack2ai-h3.body"
                  },
                  {}
                ]
              }
            ]
          }
        },
        "poll": {
          "method": "GET",
          "path": "/videos/{{taskId}}",
          "intervalSeconds": 10,
          "headers": {
            "X-TD-Contract": "td.video.v1"
          }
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
                "$ref": "response.output.task_id"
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
              }
            ]
          },
          "errorPaths": [
            "error.code",
            "error.type",
            "code"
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
