# 验证记录

## 当前

- 只读核对：现有语言模块没有 TTS/音频播放；现有 WASM catalog 没有可执行 speech 能力。
- 有道和 Google 官方文档读取成功，未发送学习文本或真实凭据。
- 检查点 1：`go test ./internal/modules/speech ./internal/migration ./internal/config ./internal/app` 全部通过。
- Provider fixture 覆盖官方地址/请求头、Google 音色过滤与 base64、有道 Unicode 长文本 v3 签名、JSON 错误、超大/空音频、取消、重定向禁止。
- Service/API 回归覆盖用户/语言偏好隔离、非法语言音色和语速、缓存并发去重/过期/条数限制、鉴权、家庭只读、原始音频与 no-store、迁移往返。
- `pnpm -C web gen:api` 通过；尚未执行浏览器播放验收。

## 待执行

- Google/有道请求、响应与签名 fixtures，异常响应和限制校验。
- 当前用户与家庭视角、偏好独立、缓存隔离、旧数据迁移。
- 前端播放取消、唯一音频、URL 清理、音色加载匹配、只读状态。
- 全量测试、构建与本地 fixture 独立服务流程。
- 浏览器可用时执行实际点击和音频验收；真实云服务听感不由 fixture 验证替代。
