# Wan 3.0 视频（tp-api 网关）

tp-api 网关（`https://tp-api.chinadatapay.com:8000`）的 Wan 3.0 视频协议插件。异步任务：先创建，再用网关公开任务 ID 轮询。

- 创建：`POST /api/v1/services/aigc/video-generation/video-synthesis`
- 查询：`GET /api/v1/tasks/{task_id}`
- 鉴权：`Authorization: Bearer <网关Token>`
- 请求体：`model`、`input.prompt`、`input.media[]`、`parameters.*`
- 状态：`PENDING` / `RUNNING` / `SUCCEEDED` / `FAILED` / `CANCELED`，`UNKNOWN` 按失败处理避免死循环

`first_frame` / `last_frame` 与 `reference_image` / `reference_video` / `reference_audio` / `file` / `link` 互斥；首帧、尾帧各最多一张，参考图最多十张，参考视频与参考音频各最多五段。素材必须是上游可访问的公网 URL。

网关自己补 `X-DashScope-Async: enable`，所以插件不发送这个请求头；上游 Wan 密钥由网关管理，渠道里只填网关 Token。

完整字段与边界见 [`docs/interface.md`](docs/interface.md)。
