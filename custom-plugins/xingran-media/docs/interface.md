# 星燃 AI 图片 接口字段

## 协议身份

- 插件 ID：`xingran-media`。
- Provider ID：`xingran-image`。
- 能力：`image`。
- 默认 Base URL：`https://118.178.188.163`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/images/generate`。
- 查询：`GET /v1/tasks/{{taskId}}`。
- 取消：`POST /v1/tasks/{{taskId}}/cancel`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 图片模型 ID。 |
| `prompt` | string | 是 | `prompt` | 图片提示词。 |
| `images` | media[] | 否 | `provider image/reference fields` | 参考图或编辑源图，role 由业务层确定。 |
| `aspectRatio` | string | 否 | `size/aspect_ratio` | 比例或尺寸，语义按协议说明。 |
| `resolution` | string | 否 | `resolution` | 分辨率档位，按模型 Schema 传 1K/2K 等档位。 |
| `providerOptions` | object | 否 | `provider-specific fields` | 插件命名空间内的厂商扩展字段。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/images/generate"` |
| `create.contentType` | `"application/json"` |
| `create.headers.Idempotency-Key` | `{"$ref":"request.extra.idempotencyKey"}` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.prompt` | `{"$ref":"request.prompt"}` |
| `create.body.size` | `{"$omitEmpty":{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.aspectRatio"}}},["","auto"]]},"then":null,"else":{"$ref":"request.aspectRatio"}}}}` |
| `create.body.resolution` | `{"$omitEmpty":{"$ref":"request.resolution"}}` |
| `create.body.references` | `{"$omitEmpty":{"$concatArrays":[{"$map":{"from":{"$sortByOrder":{"$ref":"request.images"}},"as":"media","in":{"kind":{"$coalesce":[{"$ref":"media.kind"},"image"]},"role":{"$if":{"condition":{"$and":[{"$ref":"request.providerOptions.xingran-image.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"},"else":"reference"}},"parameter":{"$coalesce":[{"$ref":"request.providerOptions.xingran-image.imageParameter"},{"$ref":"request.providerOptions.xingran-image.parameter"},{"$switch":{"cases":[{"when":{"$and":[{"$ref":"request.providerOptions.xingran-image.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"}}],"default":"referenceImages"}}]},"url":{"$ref":"media.value"}}}}]}}` |
| `create.body.model_options` | `{"$omitEmpty":{"$coalesce":[{"$ref":"request.providerOptions.xingran-image.model_options"},{"$ref":"request.providerOptions.xingran-image.modelOptions"}]}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/tasks/{{taskId}}"` |
| `cancel.method` | `"POST"` |
| `cancel.path` | `"/v1/tasks/{{taskId}}/cancel"` |

## Provider 扩展键

- `providerOptions.xingran-image.frameRoles`
- `providerOptions.xingran-image.imageParameter`
- `providerOptions.xingran-image.modelOptions`
- `providerOptions.xingran-image.model_options`
- `providerOptions.xingran-image.parameter`

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.task.id"},{"$ref":"response.taskId"},{"$ref":"response.id"}]}` |
| `response.status` | `{"$coalesce":[{"$ref":"response.task.status"},{"$ref":"response.status"},"pending"]}` |
| `response.message` | `{"$coalesce":[{"$ref":"response.task.error.message"},{"$ref":"response.error.message"},{"$ref":"response.message"}]}` |
| `response.stage` | `{"$coalesce":[{"$ref":"response.task.activity.label"},{"$ref":"response.task.status"}]}` |
| `response.images` | `{"$map":{"from":{"$filter":{"from":{"$ref":"response.task.output"},"as":"item","where":{"$ref":"item.available"}}},"as":"item","in":{"$omitEmpty":{"$ref":"item.content_url"}}}}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.messagePaths[0]` | `"error.message"` |
| `response.resultKind` | `"image"` |
| `response.resultEphemeral` | `true` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

线协议固定为星燃 /v1/images/generate：创建带 Idempotency-Key（宿主幂等键），用 GET /v1/tasks/{id} 查询，未扣费准备阶段可 POST /v1/tasks/{id}/cancel 取消；结果取 task.output[].content_url，这是限时签名直链，宿主必须立即下载。references[] 是星燃的素材合同：每项只能有一个来源（url / file_id / file_field），kind、role、parameter 在该模型 Schema 里通常是常量（例如 kind=image、role=reference、parameter=referenceImages），因此默认只发 role=reference，首尾帧角色需 providerOptions.xingran-image.frameRoles=true 才发送。size 传画幅比例（如 9:16），像素尺寸由模型 Schema 决定；resolution 传 1K/2K 等档位。模型编号、参数枚举与售价一律以当前 Key 的 GET /v1/models/{id}/schema 为准。

---

# 星燃 AI 视频 接口字段

## 协议身份

- 插件 ID：`xingran-media`。
- Provider ID：`xingran-video`。
- 能力：`video`。
- 默认 Base URL：`https://118.178.188.163`。
- 鉴权驱动：`bearer`。
- 创建：`POST /v1/videos/generate`。
- 查询：`GET /v1/tasks/{{taskId}}`。
- 取消：`POST /v1/tasks/{{taskId}}/cancel`。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | API Key |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | 视频模型 ID。 |
| `prompt` | string | 是 | `prompt/content/input` | 视频提示词。 |
| `images` | media[] | 否 | `first/last/reference image` | 显式 role 图片输入。 |
| `videos` | media[] | 否 | `reference video` | 参考视频。 |
| `audios` | media[] | 否 | `reference audio/voice` | 参考音频或音色。 |
| `duration` | integer | 否 | `duration/seconds` | 时长秒数。 |
| `aspectRatio` | string | 否 | `ratio/aspect_ratio/size` | 画幅比例或尺寸。 |
| `resolution` | string | 否 | `resolution` | 分辨率档位。 |
| `generateAudio` | boolean | 否 | `generate_audio` | 是否生成音频。 |
| `watermark` | boolean | 否 | `providerOptions.xingran-video.model_options.watermark` | 模型 Schema 声明水印开关时才发送；星燃 model_options 不接受未声明字段。 |
| `providerOptions` | object | 否 | `provider-specific fields` | 插件命名空间内的厂商扩展字段。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/videos/generate"` |
| `create.contentType` | `"application/json"` |
| `create.headers.Idempotency-Key` | `{"$ref":"request.extra.idempotencyKey"}` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.prompt` | `{"$ref":"request.prompt"}` |
| `create.body.model_options` | `{"$merge":[{"duration":{"$omitEmpty":{"$if":{"condition":{"$gt":[{"$toInt":{"$ref":"request.duration"}},0]},"then":{"$toInt":{"$ref":"request.duration"}},"else":null}}},"aspectRatio":{"$omitEmpty":{"$if":{"condition":{"$in":[{"$lower":{"$trim":{"$ref":"request.aspectRatio"}}},["","auto"]]},"then":null,"else":{"$ref":"request.aspectRatio"}}}},"resolution":{"$omitEmpty":{"$ref":"request.resolution"}},"generateAudio":{"$omitEmpty":{"$coalesce":[{"$ref":"request.providerOptions.xingran-video.generateAudio"},{"$if":{"condition":{"$ref":"request.generateAudio"},"then":{"$ref":"request.generateAudio"},"else":null}}]}}},{"$coalesce":[{"$ref":"request.providerOptions.xingran-video.model_options"},{"$ref":"request.providerOptions.xingran-video.modelOptions"},{}]}]}` |
| `create.body.references` | `{"$omitEmpty":{"$concatArrays":[{"$map":{"from":{"$sortByOrder":{"$ref":"request.images"}},"as":"media","in":{"kind":{"$coalesce":[{"$ref":"media.kind"},"image"]},"role":{"$if":{"condition":{"$and":[{"$ref":"request.providerOptions.xingran-video.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"},"else":"reference"}},"parameter":{"$coalesce":[{"$ref":"request.providerOptions.xingran-video.imageParameter"},{"$ref":"request.providerOptions.xingran-video.parameter"},{"$switch":{"cases":[{"when":{"$and":[{"$ref":"request.providerOptions.xingran-video.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"}}],"default":"referenceImages"}}]},"url":{"$ref":"media.value"}}}},{"$map":{"from":{"$sortByOrder":{"$ref":"request.videos"}},"as":"media","in":{"kind":{"$coalesce":[{"$ref":"media.kind"},"video"]},"role":{"$if":{"condition":{"$and":[{"$ref":"request.providerOptions.xingran-video.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"},"else":"reference"}},"parameter":{"$coalesce":[{"$ref":"request.providerOptions.xingran-video.videoParameter"},{"$ref":"request.providerOptions.xingran-video.parameter"},{"$switch":{"cases":[{"when":{"$and":[{"$ref":"request.providerOptions.xingran-video.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"}}],"default":"referenceVideos"}}]},"url":{"$ref":"media.value"}}}},{"$map":{"from":{"$sortByOrder":{"$ref":"request.audios"}},"as":"media","in":{"kind":{"$coalesce":[{"$ref":"media.kind"},"audio"]},"role":{"$if":{"condition":{"$and":[{"$ref":"request.providerOptions.xingran-video.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"},"else":"reference"}},"parameter":{"$coalesce":[{"$ref":"request.providerOptions.xingran-video.audioParameter"},{"$ref":"request.providerOptions.xingran-video.parameter"},{"$switch":{"cases":[{"when":{"$and":[{"$ref":"request.providerOptions.xingran-video.frameRoles"},{"$in":[{"$ref":"media.role"},["first_frame","last_frame"]]}]},"then":{"$ref":"media.role"}}],"default":"referenceAudios"}}]},"url":{"$ref":"media.value"}}}}]}}` |
| `create.body.max_charge_points` | `{"$omitEmpty":{"$ref":"request.providerOptions.xingran-video.max_charge_points"}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/tasks/{{taskId}}"` |
| `poll.intervalSeconds` | `5` |
| `cancel.method` | `"POST"` |
| `cancel.path` | `"/v1/tasks/{{taskId}}/cancel"` |

## Provider 扩展键

- `providerOptions.xingran-video.audioParameter`
- `providerOptions.xingran-video.frameRoles`
- `providerOptions.xingran-video.generateAudio`
- `providerOptions.xingran-video.imageParameter`
- `providerOptions.xingran-video.max_charge_points`
- `providerOptions.xingran-video.modelOptions`
- `providerOptions.xingran-video.model_options`
- `providerOptions.xingran-video.parameter`
- `providerOptions.xingran-video.videoParameter`

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.task.id"},{"$ref":"response.taskId"},{"$ref":"response.id"}]}` |
| `response.status` | `{"$coalesce":[{"$ref":"response.task.status"},{"$ref":"response.status"},"pending"]}` |
| `response.message` | `{"$coalesce":[{"$ref":"response.task.error.message"},{"$ref":"response.error.message"},{"$ref":"response.message"}]}` |
| `response.stage` | `{"$coalesce":[{"$ref":"response.task.activity.label"},{"$ref":"response.task.status"}]}` |
| `response.videos` | `{"$map":{"from":{"$filter":{"from":{"$ref":"response.task.output"},"as":"item","where":{"$ref":"item.available"}}},"as":"item","in":{"$omitEmpty":{"$ref":"item.content_url"}}}}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.messagePaths[0]` | `"error.message"` |
| `response.resultKind` | `"video"` |
| `response.resultEphemeral` | `true` |

## 响应与错误

插件把上游 task/status/text/media/usage 映射为统一结果。临时媒体 URL 标记为 ephemeral，由宿主立即下载持久化。HTTP 错误、业务 code 和 error object 保持失败语义，不包装成成功。

## 兼容边界

线协议固定为星燃 /v1/videos/generate：创建带 Idempotency-Key（宿主幂等键），用 GET /v1/tasks/{id} 按 task.retry_after_seconds 回查，未扣费准备阶段可 POST /v1/tasks/{id}/cancel 取消；结果取 task.output[].content_url，这是限时签名直链，宿主必须立即下载。model_options 在星燃是 additionalProperties:false，只放 duration、aspectRatio、resolution、generateAudio 这类该模型 Schema 声明的字段；未声明的开关（例如 watermark）必须通过 providerOptions.xingran-video.model_options 显式透传，插件不再自动下发。references[] 每项只能有一个来源，kind、role、parameter 依模型 Schema 取常量；插件默认只发 role=reference，并按类用 imageParameter / videoParameter / audioParameter 覆盖 parameter（全局 fallback 是 parameter），首尾帧角色需 frameRoles=true 才发送。videoReferences 声明 layout=references、token=参考图{n}、dramaTailFrame=reference-image：宿主据此把提示词里的「参考图N」对应到实际发送的 references[] 顺序（只统计 kind=image 的项，参考音频不占号），短剧续接时把上一段尾帧作为一张参考图下发。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "xingran-media",
  "name": "星燃 AI 图片 / 视频",
  "version": "1.0.2",
  "author": "星燃 AI / 影策",
  "description": "星燃 AI（Xingran）图片与视频异步生成协议插件，一个 API Key 覆盖 /v1/images/generate 与 /v1/videos/generate，共用 /v1/tasks/{id} 查询。",
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "xingran-image",
        "label": "星燃 AI 图片",
        "capabilities": [
          "image"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://118.178.188.163",
        "requiresPublicMediaUrls": true,
        "idempotentCreate": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "imageParameters": [
          {
            "name": "size",
            "label": "画幅比例",
            "type": "string",
            "binding": "aspectRatio",
            "encoding": "ratio",
            "pricing": true,
            "allowCustom": true,
            "values": [
              "1:1",
              "4:3",
              "3:4",
              "16:9",
              "9:16",
              "3:2",
              "2:3"
            ]
          },
          {
            "name": "imageResolution",
            "label": "分辨率档位",
            "type": "string",
            "binding": "resolution",
            "pricing": true,
            "allowCustom": true,
            "values": [
              "1K",
              "2K",
              "4K"
            ],
            "default": "1K"
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "图片模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "图片提示词。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "provider image/reference fields",
            "description": "参考图或编辑源图，role 由业务层确定。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "size/aspect_ratio",
            "description": "比例或尺寸，语义按协议说明。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "分辨率档位，按模型 Schema 传 1K/2K 等档位。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "插件命名空间内的厂商扩展字段。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/images/generate",
          "contentType": "application/json",
          "headers": {
            "Idempotency-Key": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "size": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$in": [
                      {
                        "$lower": {
                          "$trim": {
                            "$ref": "request.aspectRatio"
                          }
                        }
                      },
                      [
                        "",
                        "auto"
                      ]
                    ]
                  },
                  "then": null,
                  "else": {
                    "$ref": "request.aspectRatio"
                  }
                }
              }
            },
            "resolution": {
              "$omitEmpty": {
                "$ref": "request.resolution"
              }
            },
            "references": {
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
                        "kind": {
                          "$coalesce": [
                            {
                              "$ref": "media.kind"
                            },
                            "image"
                          ]
                        },
                        "role": {
                          "$if": {
                            "condition": {
                              "$and": [
                                {
                                  "$ref": "request.providerOptions.xingran-image.frameRoles"
                                },
                                {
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
                              ]
                            },
                            "then": {
                              "$ref": "media.role"
                            },
                            "else": "reference"
                          }
                        },
                        "parameter": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.xingran-image.imageParameter"
                            },
                            {
                              "$ref": "request.providerOptions.xingran-image.parameter"
                            },
                            {
                              "$switch": {
                                "cases": [
                                  {
                                    "when": {
                                      "$and": [
                                        {
                                          "$ref": "request.providerOptions.xingran-image.frameRoles"
                                        },
                                        {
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
                                      ]
                                    },
                                    "then": {
                                      "$ref": "media.role"
                                    }
                                  }
                                ],
                                "default": "referenceImages"
                              }
                            }
                          ]
                        },
                        "url": {
                          "$ref": "media.value"
                        }
                      }
                    }
                  }
                ]
              }
            },
            "model_options": {
              "$omitEmpty": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.xingran-image.model_options"
                  },
                  {
                    "$ref": "request.providerOptions.xingran-image.modelOptions"
                  }
                ]
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/tasks/{{taskId}}"
        },
        "cancel": {
          "method": "POST",
          "path": "/v1/tasks/{{taskId}}/cancel"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task.id"
              },
              {
                "$ref": "response.taskId"
              },
              {
                "$ref": "response.id"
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
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.task.error.message"
              },
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "stage": {
            "$coalesce": [
              {
                "$ref": "response.task.activity.label"
              },
              {
                "$ref": "response.task.status"
              }
            ]
          },
          "images": {
            "$map": {
              "from": {
                "$filter": {
                  "from": {
                    "$ref": "response.task.output"
                  },
                  "as": "item",
                  "where": {
                    "$ref": "item.available"
                  }
                }
              },
              "as": "item",
              "in": {
                "$omitEmpty": {
                  "$ref": "item.content_url"
                }
              }
            }
          },
          "errorPaths": [
            "error.code"
          ],
          "messagePaths": [
            "error.message"
          ],
          "resultKind": "image",
          "resultEphemeral": true
        }
      },
      {
        "id": "xingran-video",
        "label": "星燃 AI 视频",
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
        "baseUrl": "https://118.178.188.163",
        "requiresPublicMediaUrls": true,
        "idempotentCreate": true,
        "videoReferences": {
          "layout": "references",
          "token": "参考图{n}",
          "dramaTailFrame": "reference-image"
        },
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
            "mapping": "providerOptions.xingran-video.model_options.watermark",
            "description": "模型 Schema 声明水印开关时才发送；星燃 model_options 不接受未声明字段。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "provider-specific fields",
            "description": "插件命名空间内的厂商扩展字段。"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos/generate",
          "contentType": "application/json",
          "headers": {
            "Idempotency-Key": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "model_options": {
              "$merge": [
                {
                  "duration": {
                    "$omitEmpty": {
                      "$if": {
                        "condition": {
                          "$gt": [
                            {
                              "$toInt": {
                                "$ref": "request.duration"
                              }
                            },
                            0
                          ]
                        },
                        "then": {
                          "$toInt": {
                            "$ref": "request.duration"
                          }
                        },
                        "else": null
                      }
                    }
                  },
                  "aspectRatio": {
                    "$omitEmpty": {
                      "$if": {
                        "condition": {
                          "$in": [
                            {
                              "$lower": {
                                "$trim": {
                                  "$ref": "request.aspectRatio"
                                }
                              }
                            },
                            [
                              "",
                              "auto"
                            ]
                          ]
                        },
                        "then": null,
                        "else": {
                          "$ref": "request.aspectRatio"
                        }
                      }
                    }
                  },
                  "resolution": {
                    "$omitEmpty": {
                      "$ref": "request.resolution"
                    }
                  },
                  "generateAudio": {
                    "$omitEmpty": {
                      "$coalesce": [
                        {
                          "$ref": "request.providerOptions.xingran-video.generateAudio"
                        },
                        {
                          "$if": {
                            "condition": {
                              "$ref": "request.generateAudio"
                            },
                            "then": {
                              "$ref": "request.generateAudio"
                            },
                            "else": null
                          }
                        }
                      ]
                    }
                  }
                },
                {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.xingran-video.model_options"
                    },
                    {
                      "$ref": "request.providerOptions.xingran-video.modelOptions"
                    },
                    {}
                  ]
                }
              ]
            },
            "references": {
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
                        "kind": {
                          "$coalesce": [
                            {
                              "$ref": "media.kind"
                            },
                            "image"
                          ]
                        },
                        "role": {
                          "$if": {
                            "condition": {
                              "$and": [
                                {
                                  "$ref": "request.providerOptions.xingran-video.frameRoles"
                                },
                                {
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
                              ]
                            },
                            "then": {
                              "$ref": "media.role"
                            },
                            "else": "reference"
                          }
                        },
                        "parameter": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.xingran-video.imageParameter"
                            },
                            {
                              "$ref": "request.providerOptions.xingran-video.parameter"
                            },
                            {
                              "$switch": {
                                "cases": [
                                  {
                                    "when": {
                                      "$and": [
                                        {
                                          "$ref": "request.providerOptions.xingran-video.frameRoles"
                                        },
                                        {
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
                                      ]
                                    },
                                    "then": {
                                      "$ref": "media.role"
                                    }
                                  }
                                ],
                                "default": "referenceImages"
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
                        "$sortByOrder": {
                          "$ref": "request.videos"
                        }
                      },
                      "as": "media",
                      "in": {
                        "kind": {
                          "$coalesce": [
                            {
                              "$ref": "media.kind"
                            },
                            "video"
                          ]
                        },
                        "role": {
                          "$if": {
                            "condition": {
                              "$and": [
                                {
                                  "$ref": "request.providerOptions.xingran-video.frameRoles"
                                },
                                {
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
                              ]
                            },
                            "then": {
                              "$ref": "media.role"
                            },
                            "else": "reference"
                          }
                        },
                        "parameter": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.xingran-video.videoParameter"
                            },
                            {
                              "$ref": "request.providerOptions.xingran-video.parameter"
                            },
                            {
                              "$switch": {
                                "cases": [
                                  {
                                    "when": {
                                      "$and": [
                                        {
                                          "$ref": "request.providerOptions.xingran-video.frameRoles"
                                        },
                                        {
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
                                      ]
                                    },
                                    "then": {
                                      "$ref": "media.role"
                                    }
                                  }
                                ],
                                "default": "referenceVideos"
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
                        "$sortByOrder": {
                          "$ref": "request.audios"
                        }
                      },
                      "as": "media",
                      "in": {
                        "kind": {
                          "$coalesce": [
                            {
                              "$ref": "media.kind"
                            },
                            "audio"
                          ]
                        },
                        "role": {
                          "$if": {
                            "condition": {
                              "$and": [
                                {
                                  "$ref": "request.providerOptions.xingran-video.frameRoles"
                                },
                                {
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
                              ]
                            },
                            "then": {
                              "$ref": "media.role"
                            },
                            "else": "reference"
                          }
                        },
                        "parameter": {
                          "$coalesce": [
                            {
                              "$ref": "request.providerOptions.xingran-video.audioParameter"
                            },
                            {
                              "$ref": "request.providerOptions.xingran-video.parameter"
                            },
                            {
                              "$switch": {
                                "cases": [
                                  {
                                    "when": {
                                      "$and": [
                                        {
                                          "$ref": "request.providerOptions.xingran-video.frameRoles"
                                        },
                                        {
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
                                      ]
                                    },
                                    "then": {
                                      "$ref": "media.role"
                                    }
                                  }
                                ],
                                "default": "referenceAudios"
                              }
                            }
                          ]
                        },
                        "url": {
                          "$ref": "media.value"
                        }
                      }
                    }
                  }
                ]
              }
            },
            "max_charge_points": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.xingran-video.max_charge_points"
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/tasks/{{taskId}}",
          "intervalSeconds": 5
        },
        "cancel": {
          "method": "POST",
          "path": "/v1/tasks/{{taskId}}/cancel"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task.id"
              },
              {
                "$ref": "response.taskId"
              },
              {
                "$ref": "response.id"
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
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.task.error.message"
              },
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "stage": {
            "$coalesce": [
              {
                "$ref": "response.task.activity.label"
              },
              {
                "$ref": "response.task.status"
              }
            ]
          },
          "videos": {
            "$map": {
              "from": {
                "$filter": {
                  "from": {
                    "$ref": "response.task.output"
                  },
                  "as": "item",
                  "where": {
                    "$ref": "item.available"
                  }
                }
              },
              "as": "item",
              "in": {
                "$omitEmpty": {
                  "$ref": "item.content_url"
                }
              }
            }
          },
          "errorPaths": [
            "error.code"
          ],
          "messagePaths": [
            "error.message"
          ],
          "resultKind": "video",
          "resultEphemeral": true
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
