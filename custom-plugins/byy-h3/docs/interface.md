# BYY H3 兼容接口（影策渠道对接说明）

BYY 的 H3 兼容接口按官方 MiniMax H3 视频生成 **v2** 协议实现，把 Base URL 指到 `https://byy.jj.link/api/h3` 即可复用官方 H3 的既有集成方式。本插件把影策的统一生成参数翻译成该协议，并负责轮询、取消与结果交付。

## 鉴权

```
Authorization: Bearer sc_live_...
Content-Type: application/json
```

密钥绑定创建它的工作区，不能跨站点使用；每个密钥有独立频率限制：每分钟可查询 1200 次、提交 1200 次，两者分开计数。

## 创建任务

`POST /api/h3/v2/video_generation`

```json
{
  "model": "h3-video-flex",
  "content": [
    { "type": "text", "text": "雨夜的便利店门口，穿黄雨衣的女孩收拢雨伞。" },
    { "type": "image_url", "image_url": { "url": "https://cdn.example.com/ref.png" }, "role": "reference_image" },
    { "type": "video_url", "video_url": { "url": "https://cdn.example.com/ref.mp4" } },
    { "type": "audio_url", "audio_url": { "url": "https://cdn.example.com/voice.mp3" } }
  ],
  "resolution": "768P",
  "duration": 6,
  "ratio": "16:9",
  "extra": { "prompt_expansion_mode": "balanced" }
}
```

- `content` 必须包含一个非空 `text` 项。
- `image_url` 的 `role` 取 `reference_image`（默认）/ `first_frame` / `last_frame`；`h3-video-frames` 只接受首尾帧，各最多一张，且不能混入参考图、视频、音频。
- 参考素材必须是公网 HTTPS 地址，由平台抓取并校验；外部链接与处理过的素材走导入流程。
- `extra.prompt_expansion_mode` 取 `balanced` / `quality` 时开启提示词优化（视频价格外加 5 积分，成功才扣）。
- 也可用顶层 `first_frame_asset_id` / `last_frame_asset_id` / `reference_*_asset_ids` 复用已上传素材；本插件不生成这些字段，统一走 URL。

响应：

```json
{ "task_id": "b1f0c0d2f4a84d0e" }
```

## 查询任务

`GET /api/h3/v2/query/video_generation/{task_id}`

```json
{
  "task": {
    "id": "b1f0c2d4f4a84d0e",
    "status": "succeeded",
    "content": {
      "url": "https://.../output.mp4",
      "expires_at": "2026-01-01T00:00:00Z"
    }
  }
}
```

`status` 取值 `queued` / `running` / `succeeded` / `failed` / `cancelled`。进入终态后停止轮询：同一 API Key 对已结束任务每 10 分钟最多查询 5 次，超出返回 429 与 `Retry-After`。

`content.url` 是签名直链，直接下载即可，**不要向存储域名转发 API Key**。文件成功保存后保留 7 天，到期自动清理；链接有效期以 `content.expires_at` 为准，不要写死时长。

## 取消任务（扩展）

`POST /api/h3/v2/video_generation/{task_id}/cancel`

排队中的任务可以取消；已经开跑的任务返回 409 `GENERATION_STARTED`，会照常完成并扣费。

## 提示词优化（独立接口）

`POST /api/h3/v2/h3_context_ir` 用同样的 `content` 数组只生成结构化 H3 提示词、不生成视频：每次 5 积分，返回 `task_id`，结果在查询接口的 `content.prompt` 中。本插件不调用该接口，生成时的优化通过 `extra.prompt_expansion_mode` 完成。

## 错误

```json
{ "error": { "code": "INVALID_ARGUMENT", "message": "…", "type": "invalid_request_error" }, "request_id": "req_..." }
```

| HTTP | code | 场景 |
| --- | --- | --- |
| 400 | `INVALID_ARGUMENT` | 字段不合法、出现未列出的字段、素材地址不可抓取 |
| 401 | `UNAUTHORIZED` / `INVALID_API_KEY` | 密钥无效或不属于该站点 |
| 402 | `API_KEY_LIMIT_EXCEEDED` | 密钥累计额度用尽，仍可查询已有任务 |
| 404 | `TASK_NOT_FOUND` | 任务不存在或已被清理 |
| 409 | `GENERATION_STARTED` | 任务已开始生成，不能取消 |
| 429 | `RATE_LIMITED` | 触发限流，按 `Retry-After` 退避 |

## 影策侧映射要点

- 创建：`POST /api/h3/v2/video_generation`，`originPath: true`（请求打到渠道 Base URL 的源路径，不加 `/v1` 前缀）。
- 轮询：`GET /api/h3/v2/query/video_generation/{{taskId}}`；任务 ID 取 `task_id`，状态取 `task.status`，成片取 `task.content.url`。
- 取消：`POST /api/h3/v2/video_generation/{{taskId}}/cancel`。
- 结果：`resultEphemeral: true`，宿主拿到 `content.url` 后立即下载落库，不依赖签名链接的存活期。
- 素材：`requiresPublicMediaUrls: true`，影策签发的素材链接必须能让 BYY 访问；生产环境请把「存储服务 → 服务器访问地址」配成对外根地址。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "byy-h3",
  "name": "BYY H3 视频（byy.jj.link）",
  "version": "1.0.0",
  "author": "影策",
  "description": "BYY（byy.jj.link）的 H3 兼容接口协议插件：POST /api/h3/v2/video_generation 提交 content 数组（text + 带 role 的 image_url + video_url + audio_url），GET /api/h3/v2/query/video_generation/{task_id} 轮询到 succeeded，产物取 task.content.url 并按 ephemeral 立即落库；支持 h3-video / h3-video-flex / h3-video-prism / h3-video-frames 四个模型，providerOptions 可开启 extra.prompt_expansion_mode 提示词优化。",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "BYY API Key",
        "required": true,
        "description": "工作区「设置 → API 接入」创建的 sc_live_ 密钥，以 Authorization: Bearer <key> 发送。密钥绑定创建它的工作区，不能跨站点使用。"
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "byy-h3",
        "label": "BYY H3 视频",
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
        "baseUrl": "https://byy.jj.link",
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
            "description": "上游模型 ID：h3-video（默认别名 MiniMax-H3）、h3-video-flex（多参 9 图/3 视频/3 音频）、h3-video-prism（最长 30 秒）、h3-video-frames（首尾帧）。渠道模型名需与档位一致。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "content[0].text",
            "description": "视频提示词，必填。可用 @图片1 / @视频1 / @音频1 引用素材，官方 <Picture N> / <Video N> / <Audio N> 标签同样有效。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "content[].image_url",
            "description": "图片输入，最多 9 张；role 为 reference_image（默认）/ first_frame / last_frame。H3 Frames 只接受首尾帧且各最多一张。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "content[].video_url",
            "description": "参考视频，最多 3 段；H3 Frames 与 Prism 16–30 秒档位不接受参考视频。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "content[].audio_url",
            "description": "独立参考音频，最多 3 段，总时长 ≤ 15 秒；H3 Frames 不接受。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "时长整数秒，4–30 秒，未设置时发 6。Prism 16–30 秒限 480p/720p/768p 且无参考视频。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio",
            "description": "画幅：16:9（默认）/ 9:16 / 4:3 / 3:4 / 1:1 / 21:9；720p 只支持 16:9 与 9:16。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "分辨率：480P / 720P / 768P（默认）/ 960P / 1080P，发送前统一转大写。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "providerOptions.byy-h3",
            "description": "byy-h3 命名空间扩展：prompt_expansion_mode 为 balanced / quality 时开启提示词优化（额外 5 积分，成功才扣）；也可覆盖 resolution / duration / ratio。"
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
            "message": "BYY H3 必须提供提示词：上游要求 content 里至少有一个非空 text 项。"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                9
              ]
            },
            "message": "BYY H3 最多支持 9 张参考图"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                3
              ]
            },
            "message": "BYY H3 最多支持 3 段参考视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                3
              ]
            },
            "message": "BYY H3 最多支持 3 段参考音频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.images"
                      },
                      "as": "image",
                      "where": {
                        "$eq": [
                          {
                            "$ref": "image.role"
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
            "message": "BYY H3 首帧最多一张"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.images"
                      },
                      "as": "image",
                      "where": {
                        "$eq": [
                          {
                            "$ref": "image.role"
                          },
                          "last_frame"
                        ]
                      }
                    }
                  }
                },
                1
              ]
            },
            "message": "BYY H3 尾帧最多一张"
          },
          {
            "assert": {
              "$or": [
                {
                  "$lte": [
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
                        30
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "BYY H3 时长必须是 4–30 的整数秒"
          },
          {
            "assert": {
              "$or": [
                {
                  "$ne": [
                    {
                      "$upper": {
                        "$coalesce": [
                          {
                            "$ref": "request.resolution"
                          },
                          "768P"
                        ]
                      }
                    },
                    "720P"
                  ]
                },
                {
                  "$in": [
                    {
                      "$coalesce": [
                        {
                          "$ref": "request.aspectRatio"
                        },
                        "16:9"
                      ]
                    },
                    [
                      "16:9",
                      "9:16"
                    ]
                  ]
                }
              ]
            },
            "message": "BYY H3 的 720P 只支持 16:9 与 9:16 画幅"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/api/h3/v2/video_generation",
          "originPath": true,
          "contentType": "application/json",
          "body": {
            "model": {
              "$coalesce": [
                {
                  "$ref": "request.model"
                },
                "MiniMax-H3"
              ]
            },
            "content": {
              "$concatArrays": [
                {
                  "$if": {
                    "condition": {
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
                    "then": [
                      {
                        "type": "text",
                        "text": {
                          "$ref": "request.prompt"
                        }
                      }
                    ],
                    "else": []
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.images"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "image_url",
                      "image_url": {
                        "url": {
                          "$coalesce": [
                            {
                              "$ref": "media.url"
                            },
                            {
                              "$ref": "media.dataUrl"
                            }
                          ]
                        }
                      },
                      "role": {
                        "$coalesce": [
                          {
                            "$ref": "media.role"
                          },
                          "reference_image"
                        ]
                      }
                    }
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$ref": "request.videos"
                    },
                    "as": "media",
                    "in": {
                      "type": "video_url",
                      "video_url": {
                        "url": {
                          "$coalesce": [
                            {
                              "$ref": "media.url"
                            },
                            {
                              "$ref": "media.dataUrl"
                            }
                          ]
                        }
                      },
                      "role": {
                        "$omitEmpty": {
                          "$ref": "media.role"
                        }
                      }
                    }
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$ref": "request.audios"
                    },
                    "as": "media",
                    "in": {
                      "type": "audio_url",
                      "audio_url": {
                        "url": {
                          "$coalesce": [
                            {
                              "$ref": "media.url"
                            },
                            {
                              "$ref": "media.dataUrl"
                            }
                          ]
                        }
                      },
                      "role": {
                        "$omitEmpty": {
                          "$ref": "media.role"
                        }
                      }
                    }
                  }
                }
              ]
            },
            "resolution": {
              "$upper": {
                "$coalesce": [
                  {
                    "$ref": "request.resolution"
                  },
                  {
                    "$ref": "request.providerOptions.byy-h3.resolution"
                  },
                  "768P"
                ]
              }
            },
            "duration": {
              "$omitEmpty": {
                "$coalesce": [
                  {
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
                      }
                    }
                  },
                  {
                    "$if": {
                      "condition": {
                        "$gt": [
                          {
                            "$ref": "request.providerOptions.byy-h3.duration"
                          },
                          0
                        ]
                      },
                      "then": {
                        "$ref": "request.providerOptions.byy-h3.duration"
                      }
                    }
                  },
                  6
                ]
              }
            },
            "ratio": {
              "$coalesce": [
                {
                  "$ref": "request.aspectRatio"
                },
                {
                  "$ref": "request.providerOptions.byy-h3.ratio"
                },
                "16:9"
              ]
            },
            "extra": {
              "$omitEmpty": {
                "prompt_expansion_mode": {
                  "$omitEmpty": {
                    "$coalesce": [
                      {
                        "$ref": "request.providerOptions.byy-h3.prompt_expansion_mode"
                      },
                      {
                        "$ref": "request.providerOptions.byy-h3.promptExpansion"
                      }
                    ]
                  }
                }
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/api/h3/v2/query/video_generation/{{taskId}}",
          "originPath": true
        },
        "cancel": {
          "method": "POST",
          "path": "/api/h3/v2/video_generation/{{taskId}}/cancel",
          "originPath": true
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "response.task.id"
              },
              {
                "$ref": "response.data.task_id"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.task.status"
              },
              {
                "$ref": "response.status"
              },
              {
                "$ref": "response.data.status"
              },
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.task.error.message"
              },
              {
                "$ref": "response.task.fail_reason"
              },
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.task.content.url"
              },
              {
                "$ref": "response.task.content.video_url"
              },
              {
                "$ref": "response.content.url"
              },
              {
                "$ref": "response.data.url"
              }
            ]
          },
          "usage": {
            "$coalesce": [
              {
                "$ref": "response.task.usage"
              },
              {
                "$ref": "response.task.content.usage"
              }
            ]
          },
          "errorPaths": [
            "task.error.code",
            "task.error.type",
            "error.code",
            "error.type"
          ],
          "messagePaths": [
            "task.error.message",
            "task.fail_reason",
            "error.message",
            "message"
          ],
          "resultEphemeral": true
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
