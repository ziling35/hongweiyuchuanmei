# Wan 3.0 视频（tp-api 网关）接口字段

## 协议身份

- 插件 ID / Provider ID：`chinadatapay-wan3-video`；能力 `video`；作用域 `admin.system-channel`、`user.custom-channel`、`canvas`、`creation`、`agent`。
- 默认 Base URL：`https://tp-api.chinadatapay.com:8000`（渠道里可改成反代地址，路径不变）。
- 鉴权：`bearer`，字段 `apiKey` → `Authorization: Bearer <网关Token>`。
- 创建：`POST /api/v1/services/aigc/video-generation/video-synthesis`；查询：`GET /api/v1/tasks/{{taskId}}`。两个路径都是网关根下的绝对路径，插件声明 `originPath`，不会叠加版本前缀。
- 关键声明：`requiresPublicMediaUrls: true`、`resultEphemeral: true`。
- 不声明取消：网关本期没有取消接口，宿主“停止任务”不会向上游撤单。

`X-DashScope-Async: enable` 由网关代发，插件**不发送**这个请求头；上游 Wan 的密钥由网关管理，渠道里只填网关 Token。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | tp-api 网关签发的 Token，以 Bearer 发送 |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游位置 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 只接受 `wan3.0-video` 或 `wan3.0-video-prime` |
| `prompt` | string | 否 | `input.prompt` | 与素材至少提供一个；建议 ≤20000 字符 |
| `images` | media[] | 否 | `input.media[type=first_frame/last_frame/reference_image]` | role 原样映射，缺省 `reference_image` |
| `videos` | media[] | 否 | `input.media[type=reference_video]` | 参考视频 |
| `audios` | media[] | 否 | `input.media[type=reference_audio]` | 参考音频；`reference_voice` 归一为 `reference_audio` |
| `duration` | integer | 否 | `parameters.duration` | 2–30 秒或 `-1`（智能时长）；未选（0）时不下发，网关按 5 秒预扣 |
| `aspectRatio` | string | 否 | `parameters.ratio` | `adaptive` / `16:9` / `4:3` / `1:1` / `3:4` / `9:16`；未选不下发，由上游处理 |
| `resolution` | string | 否 | `parameters.resolution` | 480P / 720P / 1080P（下发转大写）；未选不下发，网关默认 1080P |
| `generateAudio` | boolean | 否 | `parameters.audio` | 可用 `providerOptions.chinadatapay-wan3-video.audio` 覆盖 |
| `watermark` | boolean | 否 | `parameters.watermark` | 默认关（由渠道能力配置决定） |
| `providerOptions` | object | 否 | `parameters` / `input.media` | 见下方扩展键 |

### 扩展键（`providerOptions.chinadatapay-wan3-video`）

- `audio`：覆盖 `parameters.audio`。
- `seed`：`parameters.seed`，遵循 Wan 官方取值。
- `prompt_extend`：默认 `true`；用 `file` / `link` 素材时必须开启。
- `media`：`[{ "type": "file" | "link" | "reference_image" | ..., "url": "..." }]`，追加在自动映射之后，用于 `file` / `link` 等插件不推断的类型。

### 素材类型映射

- 图片 role：`first_frame`、`last_frame`、`reference_image`；`subject_reference` / `style_reference` 归一为 `reference_image`。
- 视频 role：`reference_video`；音频 role：`reference_audio`、`reference_voice`（归一为 `reference_audio`）。
- 其它类型（`file`、`link`）只能通过 `providerOptions.media` 显式追加。

## 输入约束

- `prompt` 与 `media` 至少提供一个。
- 首帧、尾帧各最多一张，尾帧必须与首帧配对；`first_frame` / `last_frame` 不能与 `reference_image`、`reference_video`、`reference_audio`、`file`、`link` 混用。
- 参考图最多 10 张，参考视频最多 5 段，参考音频最多 5 段。
- 素材必须是上游可访问的公网 URL；视频、音频素材已知时长时，参考视频/参考音频各自合计不超过 15 秒，输入视频与指定输出时长之和不超过 30 秒。素材真实格式、大小和时长仍由上游校验。
- 使用 `file` / `link` 素材必须开启 `prompt_extend`。

## 状态词表

| 网关 `output.task_status` | 宿主归一 |
| --- | --- |
| `PENDING`、`RUNNING` | 排队 / 处理中（继续轮询） |
| `SUCCEEDED` | 成功，读取 `output.video_url` |
| `FAILED`、`CANCELED` | 失败 / 已取消 |
| `UNKNOWN` | 插件显式映射为失败，避免无限轮询；此时先按已有任务 ID 核对，不要重复创建 |

查询建议间隔约 15 秒；任务通常数分钟完成。

## 响应映射

| 映射位置 | 上游路径 |
| --- | --- |
| `response.taskId` | `output.task_id` |
| `response.status` | `output.task_status`（`UNKNOWN` → `failed`） |
| `response.videos` | `output.video_url` |
| `response.message` | `output.message`、`message`、`error.message`、`fail_reason` |
| `response.errorPaths` | `code`、`output.code` |
| `response.usage` | `usage`（含 `output_video_duration`、`duration`、`ratio` 等） |
| `response.resultEphemeral` | `true`，宿主立即下载持久化 |

`video_url` 有效期通常 24 小时，网关不承诺长期保存；宿主下载失败需要重新生成，不要依赖原链接。

## 错误与重试

- 网关参数/鉴权错误：HTTP 4xx + 顶层 `{code, message, data}`，例如 `invalid_wan_duration`、`invalid_wan_resolution`、`invalid_wan_input`、`invalid_wan_model`。
- `401`：Token 缺失或无效；`404 InvalidParameter`：任务不存在、不属于当前用户，或误用了上游真实任务 ID；`413`：请求体过大；`500 InternalError`：网关内部错误。
- 创建请求被转发到上游后，网关保留上游状态码与错误体：`InvalidParameter`、`Model not exist`、`Failed to download multimodal content`、`Invalid video file`、`read image error`、`Arrearage`、`No backend server available` 等。
- 创建超时**不能**判定任务未创建：先按已有任务 ID 查询，不要自动重复 POST（会重复建单与计费）；宿主对 5xx/传输错误的重试策略同样受这条约束。
- 查询遇到 429 / 5xx / 暂时无法解析时，网关会返回本地最新快照，客户端退避重试即可。

## 计费口径（网关侧）

- 按输出秒数 × 分辨率单价计费；默认参考价 480P `0.3 元/秒`、720P `0.6 元/秒`、1080P `1.2 元/秒`，实际以网关配置与任务创建时的价格快照为准。
- 创建时按预计时长预扣；成功优先用 `usage.output_video_duration`，缺失时回退 `usage.duration` 结算；失败或取消按网关规则退回。
- `duration: -1` 创建时按 30 秒预扣，成功后按实际输出时长结算；未传 `duration` 按 5 秒预扣。
- 是否输出音频不改变单价。

## 兼容边界

- 不支持取消任务、回调通知、批量查询、结果永久转存。
- 网关公开任务 ID 与上游真实任务 ID 不同，不能用上游 ID 查询。
- 平台侧的积分报价与计费仍按渠道模型的价格档计算，与网关自身计费相互独立。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "chinadatapay-wan3-video",
  "name": "Wan 3.0 视频（tp-api 网关）",
  "version": "1.0.0",
  "author": "影策",
  "description": "tp-api 网关（https://tp-api.chinadatapay.com:8000）的 Wan 3.0 视频协议插件：POST /api/v1/services/aigc/video-generation/video-synthesis 创建，GET /api/v1/tasks/{task_id} 轮询，Bearer 网关 Token 鉴权，异步请求头由网关代发。",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "网关 Token",
        "required": true,
        "description": "tp-api 网关签发的 API Token，以 Authorization: Bearer <token> 发送；上游 Wan 的密钥由网关管理，不要填在这里。"
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "chinadatapay-wan3-video",
        "label": "Wan 3.0 视频（tp-api 网关）",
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
        "baseUrl": "https://tp-api.chinadatapay.com:8000",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "input-media",
          "token": "参考图{n}",
          "dramaTailFrame": "reference-image"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "视频模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt/content/input",
            "description": "视频提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "first/last/reference image",
            "description": "显式 role 图片输入。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "reference video",
            "description": "参考视频。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "reference audio/voice",
            "description": "参考音频或音色。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration/seconds",
            "description": "时长秒数。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio/aspect_ratio/size",
            "description": "画幅比例或尺寸。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "分辨率档位。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "required": false,
            "mapping": "generate_audio",
            "description": "是否生成音频。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "required": false,
            "mapping": "watermark",
            "description": "水印开关。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "插件命名空间内的厂商扩展字段。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$ref": "request.model"
                  }
                },
                [
                  "wan3.0-video-prime",
                  "wan3.0-video"
                ]
              ]
            },
            "message": "Wan 3.0 Video 仅支持 wan3.0-video-prime 或 wan3.0-video"
          },
          {
            "assert": {
              "$or": [
                {
                  "$trim": {
                    "$ref": "request.prompt"
                  }
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "request.inputs"
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "Wan 3.0 需要提示词或输入素材"
          },
          {
            "assert": {
              "$in": [
                {
                  "$lower": {
                    "$ref": "request.resolution"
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
            "message": "Wan 3.0 只支持 480P、720P、1080P"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.aspectRatio"
                },
                [
                  "",
                  "adaptive",
                  "16:9",
                  "4:3",
                  "1:1",
                  "3:4",
                  "9:16"
                ]
              ]
            },
            "message": "Wan 3.0 不支持该画幅比例"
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
                        2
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
            "message": "Wan 3.0 输出时长须为 2～30 秒或智能时长 -1"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          "first_frame"
                        ]
                      }
                    }
                  }
                },
                1
              ]
            },
            "message": "Wan 3.0 最多一个首帧"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          "last_frame"
                        ]
                      }
                    }
                  }
                },
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          "first_frame"
                        ]
                      }
                    }
                  }
                }
              ]
            },
            "message": "Wan 3.0 尾帧必须与首帧配对"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$filter": {
                          "from": {
                            "$ref": "request.inputs"
                          },
                          "as": "media",
                          "where": {
                            "$in": [
                              {
                                "$coalesce": [
                                  {
                                    "$if": {
                                      "condition": {
                                        "$in": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          [
                                            "subject_reference",
                                            "style_reference"
                                          ]
                                        ]
                                      },
                                      "then": "reference_image",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.role"
                                              },
                                              "reference_voice"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.role"
                                          }
                                        }
                                      }
                                    }
                                  },
                                  {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "image"
                                        ]
                                      },
                                      "then": "reference_image",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "video"
                                            ]
                                          },
                                          "then": "reference_video",
                                          "else": {
                                            "$if": {
                                              "condition": {
                                                "$eq": [
                                                  {
                                                    "$ref": "media.kind"
                                                  },
                                                  "audio"
                                                ]
                                              },
                                              "then": "reference_audio",
                                              "else": {
                                                "$ref": "media.kind"
                                              }
                                            }
                                          }
                                        }
                                      }
                                    }
                                  }
                                ]
                              },
                              [
                                "first_frame",
                                "last_frame"
                              ]
                            ]
                          }
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$len": {
                        "$filter": {
                          "from": {
                            "$ref": "request.inputs"
                          },
                          "as": "media",
                          "where": {
                            "$in": [
                              {
                                "$coalesce": [
                                  {
                                    "$if": {
                                      "condition": {
                                        "$in": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          [
                                            "subject_reference",
                                            "style_reference"
                                          ]
                                        ]
                                      },
                                      "then": "reference_image",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.role"
                                              },
                                              "reference_voice"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.role"
                                          }
                                        }
                                      }
                                    }
                                  },
                                  {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "image"
                                        ]
                                      },
                                      "then": "reference_image",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "video"
                                            ]
                                          },
                                          "then": "reference_video",
                                          "else": {
                                            "$if": {
                                              "condition": {
                                                "$eq": [
                                                  {
                                                    "$ref": "media.kind"
                                                  },
                                                  "audio"
                                                ]
                                              },
                                              "then": "reference_audio",
                                              "else": {
                                                "$ref": "media.kind"
                                              }
                                            }
                                          }
                                        }
                                      }
                                    }
                                  }
                                ]
                              },
                              [
                                "first_frame",
                                "last_frame"
                              ]
                            ]
                          }
                        }
                      }
                    },
                    {
                      "$add": [
                        {
                          "$len": {
                            "$ref": "request.inputs"
                          }
                        },
                        {
                          "$len": {
                            "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                          }
                        }
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Wan 3.0 首尾帧不能与全能参考素材混用"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          "reference_image"
                        ]
                      }
                    }
                  }
                },
                10
              ]
            },
            "message": "Wan 3.0 reference_image 上限为 10"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          "reference_video"
                        ]
                      }
                    }
                  }
                },
                5
              ]
            },
            "message": "Wan 3.0 reference_video 上限为 5"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          "reference_audio"
                        ]
                      }
                    }
                  }
                },
                5
              ]
            },
            "message": "Wan 3.0 reference_audio 上限为 5"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$add": [
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "video"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "video"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "video"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        2
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "video"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        3
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "video"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        4
                      ]
                    }
                  ]
                },
                15000
              ]
            },
            "message": "Wan 3.0 video 素材总时长不能超过 15 秒"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$add": [
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "audio"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "audio"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "audio"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        2
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "audio"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        3
                      ]
                    },
                    {
                      "$at": [
                        {
                          "$map": {
                            "from": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.inputs"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.kind"
                                    },
                                    "audio"
                                  ]
                                }
                              }
                            },
                            "as": "media",
                            "in": {
                              "$ref": "media.metadata.durationMs"
                            }
                          }
                        },
                        4
                      ]
                    }
                  ]
                },
                15000
              ]
            },
            "message": "Wan 3.0 audio 素材总时长不能超过 15 秒"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$add": [
                    {
                      "$add": [
                        {
                          "$at": [
                            {
                              "$map": {
                                "from": {
                                  "$filter": {
                                    "from": {
                                      "$ref": "request.inputs"
                                    },
                                    "as": "media",
                                    "where": {
                                      "$eq": [
                                        {
                                          "$ref": "media.kind"
                                        },
                                        "video"
                                      ]
                                    }
                                  }
                                },
                                "as": "media",
                                "in": {
                                  "$ref": "media.metadata.durationMs"
                                }
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$at": [
                            {
                              "$map": {
                                "from": {
                                  "$filter": {
                                    "from": {
                                      "$ref": "request.inputs"
                                    },
                                    "as": "media",
                                    "where": {
                                      "$eq": [
                                        {
                                          "$ref": "media.kind"
                                        },
                                        "video"
                                      ]
                                    }
                                  }
                                },
                                "as": "media",
                                "in": {
                                  "$ref": "media.metadata.durationMs"
                                }
                              }
                            },
                            1
                          ]
                        },
                        {
                          "$at": [
                            {
                              "$map": {
                                "from": {
                                  "$filter": {
                                    "from": {
                                      "$ref": "request.inputs"
                                    },
                                    "as": "media",
                                    "where": {
                                      "$eq": [
                                        {
                                          "$ref": "media.kind"
                                        },
                                        "video"
                                      ]
                                    }
                                  }
                                },
                                "as": "media",
                                "in": {
                                  "$ref": "media.metadata.durationMs"
                                }
                              }
                            },
                            2
                          ]
                        },
                        {
                          "$at": [
                            {
                              "$map": {
                                "from": {
                                  "$filter": {
                                    "from": {
                                      "$ref": "request.inputs"
                                    },
                                    "as": "media",
                                    "where": {
                                      "$eq": [
                                        {
                                          "$ref": "media.kind"
                                        },
                                        "video"
                                      ]
                                    }
                                  }
                                },
                                "as": "media",
                                "in": {
                                  "$ref": "media.metadata.durationMs"
                                }
                              }
                            },
                            3
                          ]
                        },
                        {
                          "$at": [
                            {
                              "$map": {
                                "from": {
                                  "$filter": {
                                    "from": {
                                      "$ref": "request.inputs"
                                    },
                                    "as": "media",
                                    "where": {
                                      "$eq": [
                                        {
                                          "$ref": "media.kind"
                                        },
                                        "video"
                                      ]
                                    }
                                  }
                                },
                                "as": "media",
                                "in": {
                                  "$ref": "media.metadata.durationMs"
                                }
                              }
                            },
                            4
                          ]
                        }
                      ]
                    },
                    {
                      "$multiply": [
                        {
                          "$ref": "request.duration"
                        },
                        1000
                      ]
                    }
                  ]
                },
                30000
              ]
            },
            "message": "Wan 3.0 输入视频和输出时长之和不能超过 30 秒"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.inputs"
                  }
                },
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$in": [
                          {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
                          },
                          [
                            "first_frame",
                            "last_frame",
                            "reference_image",
                            "reference_video",
                            "reference_audio"
                          ]
                        ]
                      }
                    }
                  }
                }
              ]
            },
            "message": "Wan 3.0 不支持该输入角色"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$and": [
                          {
                            "$eq": [
                              {
                                "$ref": "media.kind"
                              },
                              "image"
                            ]
                          },
                          {
                            "$not": {
                              "$in": [
                                {
                                  "$coalesce": [
                                    {
                                      "$if": {
                                        "condition": {
                                          "$in": [
                                            {
                                              "$ref": "media.role"
                                            },
                                            [
                                              "subject_reference",
                                              "style_reference"
                                            ]
                                          ]
                                        },
                                        "then": "reference_image",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "media.role"
                                                },
                                                "reference_voice"
                                              ]
                                            },
                                            "then": "reference_audio",
                                            "else": {
                                              "$ref": "media.role"
                                            }
                                          }
                                        }
                                      }
                                    },
                                    {
                                      "$if": {
                                        "condition": {
                                          "$eq": [
                                            {
                                              "$ref": "media.kind"
                                            },
                                            "image"
                                          ]
                                        },
                                        "then": "reference_image",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "media.kind"
                                                },
                                                "video"
                                              ]
                                            },
                                            "then": "reference_video",
                                            "else": {
                                              "$if": {
                                                "condition": {
                                                  "$eq": [
                                                    {
                                                      "$ref": "media.kind"
                                                    },
                                                    "audio"
                                                  ]
                                                },
                                                "then": "reference_audio",
                                                "else": {
                                                  "$ref": "media.kind"
                                                }
                                              }
                                            }
                                          }
                                        }
                                      }
                                    }
                                  ]
                                },
                                [
                                  "first_frame",
                                  "last_frame",
                                  "reference_image"
                                ]
                              ]
                            }
                          }
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "Wan 3.0 image 素材与所选角色不匹配"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$and": [
                          {
                            "$eq": [
                              {
                                "$ref": "media.kind"
                              },
                              "audio"
                            ]
                          },
                          {
                            "$not": {
                              "$in": [
                                {
                                  "$coalesce": [
                                    {
                                      "$if": {
                                        "condition": {
                                          "$in": [
                                            {
                                              "$ref": "media.role"
                                            },
                                            [
                                              "subject_reference",
                                              "style_reference"
                                            ]
                                          ]
                                        },
                                        "then": "reference_image",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "media.role"
                                                },
                                                "reference_voice"
                                              ]
                                            },
                                            "then": "reference_audio",
                                            "else": {
                                              "$ref": "media.role"
                                            }
                                          }
                                        }
                                      }
                                    },
                                    {
                                      "$if": {
                                        "condition": {
                                          "$eq": [
                                            {
                                              "$ref": "media.kind"
                                            },
                                            "image"
                                          ]
                                        },
                                        "then": "reference_image",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "media.kind"
                                                },
                                                "video"
                                              ]
                                            },
                                            "then": "reference_video",
                                            "else": {
                                              "$if": {
                                                "condition": {
                                                  "$eq": [
                                                    {
                                                      "$ref": "media.kind"
                                                    },
                                                    "audio"
                                                  ]
                                                },
                                                "then": "reference_audio",
                                                "else": {
                                                  "$ref": "media.kind"
                                                }
                                              }
                                            }
                                          }
                                        }
                                      }
                                    }
                                  ]
                                },
                                [
                                  "reference_audio"
                                ]
                              ]
                            }
                          }
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "Wan 3.0 audio 素材与所选角色不匹配"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.inputs"
                      },
                      "as": "media",
                      "where": {
                        "$and": [
                          {
                            "$eq": [
                              {
                                "$ref": "media.kind"
                              },
                              "video"
                            ]
                          },
                          {
                            "$not": {
                              "$in": [
                                {
                                  "$coalesce": [
                                    {
                                      "$if": {
                                        "condition": {
                                          "$in": [
                                            {
                                              "$ref": "media.role"
                                            },
                                            [
                                              "subject_reference",
                                              "style_reference"
                                            ]
                                          ]
                                        },
                                        "then": "reference_image",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "media.role"
                                                },
                                                "reference_voice"
                                              ]
                                            },
                                            "then": "reference_audio",
                                            "else": {
                                              "$ref": "media.role"
                                            }
                                          }
                                        }
                                      }
                                    },
                                    {
                                      "$if": {
                                        "condition": {
                                          "$eq": [
                                            {
                                              "$ref": "media.kind"
                                            },
                                            "image"
                                          ]
                                        },
                                        "then": "reference_image",
                                        "else": {
                                          "$if": {
                                            "condition": {
                                              "$eq": [
                                                {
                                                  "$ref": "media.kind"
                                                },
                                                "video"
                                              ]
                                            },
                                            "then": "reference_video",
                                            "else": {
                                              "$if": {
                                                "condition": {
                                                  "$eq": [
                                                    {
                                                      "$ref": "media.kind"
                                                    },
                                                    "audio"
                                                  ]
                                                },
                                                "then": "reference_audio",
                                                "else": {
                                                  "$ref": "media.kind"
                                                }
                                              }
                                            }
                                          }
                                        }
                                      }
                                    }
                                  ]
                                },
                                [
                                  "reference_video"
                                ]
                              ]
                            }
                          }
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "Wan 3.0 video 素材与所选角色不匹配"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                    },
                    null
                  ]
                },
                {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                        },
                        {
                          "$filter": {
                            "from": {
                              "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                            },
                            "as": "extra",
                            "where": {
                              "$and": [
                                {
                                  "$in": [
                                    {
                                      "$ref": "extra.type"
                                    },
                                    [
                                      "file",
                                      "link"
                                    ]
                                  ]
                                },
                                {
                                  "$at": [
                                    {
                                      "$split": [
                                        {
                                          "$ref": "extra.url"
                                        },
                                        "://"
                                      ]
                                    },
                                    1
                                  ]
                                },
                                {
                                  "$in": [
                                    {
                                      "$lower": {
                                        "$first": {
                                          "$split": [
                                            {
                                              "$ref": "extra.url"
                                            },
                                            "://"
                                          ]
                                        }
                                      }
                                    },
                                    {
                                      "$if": {
                                        "condition": {
                                          "$eq": [
                                            {
                                              "$ref": "extra.type"
                                            },
                                            "file"
                                          ]
                                        },
                                        "then": [
                                          "http",
                                          "https",
                                          "oss"
                                        ],
                                        "else": [
                                          "http",
                                          "https"
                                        ]
                                      }
                                    }
                                  ]
                                }
                              ]
                            }
                          }
                        }
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$filter": {
                              "from": {
                                "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                              },
                              "as": "extra",
                              "where": {
                                "$and": [
                                  {
                                    "$in": [
                                      {
                                        "$ref": "extra.type"
                                      },
                                      [
                                        "file",
                                        "link"
                                      ]
                                    ]
                                  },
                                  {
                                    "$at": [
                                      {
                                        "$split": [
                                          {
                                            "$ref": "extra.url"
                                          },
                                          "://"
                                        ]
                                      },
                                      1
                                    ]
                                  },
                                  {
                                    "$in": [
                                      {
                                        "$lower": {
                                          "$first": {
                                            "$split": [
                                              {
                                                "$ref": "extra.url"
                                              },
                                              "://"
                                            ]
                                          }
                                        }
                                      },
                                      {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "extra.type"
                                              },
                                              "file"
                                            ]
                                          },
                                          "then": [
                                            "http",
                                            "https",
                                            "oss"
                                          ],
                                          "else": [
                                            "http",
                                            "https"
                                          ]
                                        }
                                      }
                                    ]
                                  }
                                ]
                              }
                            }
                          }
                        },
                        1
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Wan 3.0 媒体扩展仅接受一个文件或网页，图像、视频和音频须使用宿主引用"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                      }
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$coalesce": [
                        {
                          "$ref": "request.providerOptions.chinadatapay-wan3-video.prompt_extend"
                        },
                        true
                      ]
                    },
                    true
                  ]
                }
              ]
            },
            "message": "Wan 3.0 文件或网页输入必须开启 prompt_extend"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/api/v1/services/aigc/video-generation/video-synthesis",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "input": {
              "prompt": {
                "$omitEmpty": {
                  "$ref": "request.prompt"
                }
              },
              "media": {
                "$omitEmpty": {
                  "$concatArrays": [
                    {
                      "$map": {
                        "from": {
                          "$sortByOrder": {
                            "$ref": "request.inputs"
                          }
                        },
                        "as": "media",
                        "in": {
                          "type": {
                            "$coalesce": [
                              {
                                "$if": {
                                  "condition": {
                                    "$in": [
                                      {
                                        "$ref": "media.role"
                                      },
                                      [
                                        "subject_reference",
                                        "style_reference"
                                      ]
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.role"
                                          },
                                          "reference_voice"
                                        ]
                                      },
                                      "then": "reference_audio",
                                      "else": {
                                        "$ref": "media.role"
                                      }
                                    }
                                  }
                                }
                              },
                              {
                                "$if": {
                                  "condition": {
                                    "$eq": [
                                      {
                                        "$ref": "media.kind"
                                      },
                                      "image"
                                    ]
                                  },
                                  "then": "reference_image",
                                  "else": {
                                    "$if": {
                                      "condition": {
                                        "$eq": [
                                          {
                                            "$ref": "media.kind"
                                          },
                                          "video"
                                        ]
                                      },
                                      "then": "reference_video",
                                      "else": {
                                        "$if": {
                                          "condition": {
                                            "$eq": [
                                              {
                                                "$ref": "media.kind"
                                              },
                                              "audio"
                                            ]
                                          },
                                          "then": "reference_audio",
                                          "else": {
                                            "$ref": "media.kind"
                                          }
                                        }
                                      }
                                    }
                                  }
                                }
                              }
                            ]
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
                          "$ref": "request.providerOptions.chinadatapay-wan3-video.media"
                        },
                        "as": "extra",
                        "in": {
                          "type": {
                            "$ref": "extra.type"
                          },
                          "url": {
                            "$ref": "extra.url"
                          }
                        }
                      }
                    }
                  ]
                }
              }
            },
            "parameters": {
              "resolution": {
                "$omitEmpty": {
                  "$upper": {
                    "$ref": "request.resolution"
                  }
                }
              },
              "ratio": {
                "$omitEmpty": {
                  "$ref": "request.aspectRatio"
                }
              },
              "duration": {
                "$omitEmpty": {
                  "$ref": "request.duration"
                }
              },
              "audio": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.chinadatapay-wan3-video.audio"
                  },
                  {
                    "$ref": "request.generateAudio"
                  }
                ]
              },
              "seed": {
                "$omitEmpty": {
                  "$ref": "request.providerOptions.chinadatapay-wan3-video.seed"
                }
              },
              "prompt_extend": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.chinadatapay-wan3-video.prompt_extend"
                  },
                  true
                ]
              },
              "watermark": {
                "$ref": "request.watermark"
              }
            }
          },
          "originPath": true
        },
        "poll": {
          "method": "GET",
          "path": "/api/v1/tasks/{{taskId}}",
          "originPath": true
        },
        "response": {
          "taskId": {
            "$ref": "response.output.task_id"
          },
          "status": {
            "$if": {
              "condition": {
                "$eq": [
                  {
                    "$lower": {
                      "$ref": "response.output.task_status"
                    }
                  },
                  "unknown"
                ]
              },
              "then": "failed",
              "else": {
                "$ref": "response.output.task_status"
              }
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
                "$ref": "response.fail_reason"
              }
            ]
          },
          "videos": {
            "$ref": "response.output.video_url"
          },
          "errorPaths": [
            "code",
            "output.code"
          ],
          "resultEphemeral": true,
          "usage": {
            "$ref": "response.usage"
          },
          "messagePaths": [
            "message",
            "output.message"
          ]
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
