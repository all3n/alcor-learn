# 验证记录

## 检查点 1

- 只读核对：现有语言模块没有 TTS/音频播放；现有 WASM catalog 没有可执行 speech 能力。
- 有道和 Google 官方文档读取成功，未发送学习文本或真实凭据。
- 检查点 1：`go test ./internal/modules/speech ./internal/migration ./internal/config ./internal/app` 全部通过。
- Provider fixture 覆盖官方地址/请求头、Google 音色过滤与 base64、有道 Unicode 长文本 v3 签名、JSON 错误、超大/空音频、取消、重定向禁止。
- Service/API 回归覆盖用户/语言偏好隔离、非法语言音色和语速、缓存并发去重/过期/条数限制、鉴权、家庭只读、原始音频与 no-store、迁移往返。
- `pnpm -C web gen:api` 通过；尚未执行浏览器播放验收。

## 检查点 2

- `pnpm -C web typecheck`、`pnpm -C web build` 通过。构建现有大 chunk 提示仍存在。
- `pnpm -C web test:pronunciation`：取消与过期合成结果、播放 promise 延迟/拒绝、结束清理、浏览器语种不匹配、旧事件隔离、无自动备用渠道、鉴权二进制请求、SSR 禁用状态、voiceschanged 异步刷新与退订。
- 2026-12-01 重新检查浏览器：apps/browsers 均为空，browser access host unavailable，Native Computer Use startup failed。无法执行点击、手机视觉与实际音频听感验收；未将模拟测试等同于真实播放。

## 检查点 3：2026-12-01

- `make test`：全部 Go 包、类型检查及前端 22 项回归通过（AI 报告 4、知识 6、计划 4、发音 8）。日志 `/tmp/alcor-speech-full-test.log`。
- `make build VERSION=test-multilingual-speech`：前端和嵌入式 Go 二进制构建成功。日志 `/tmp/alcor-speech-build.log`；现有大 chunk 提示为非阻塞警告。
- `cd server && go test -race ./internal/modules/speech`：通过，日志 `/tmp/alcor-speech-race.log`。
- `cd server && go test -race ./internal/app -run TestSpeech -count=1`：通过，日志 `/tmp/alcor-speech-http-race.log`。
- `TestSpeechLocalFixturesAndDatabaseRestart`：独立临时 SQLite 文件，完整 app localhost HTTP 服务 + 独立 localhost 厂商 fixture。英语 Google/俄语有道分别保存语速、合成返回原始 audio/mpeg，关闭服务与数据库后重开，偏好保留。只有测试 transport 将固定官方 URL 映射到 fixture，生产无可配置 URL 后门。fixture 字节用于协议断言，不代表可听音频质量。
- 独立二进制服务使用 `/tmp/alcor-speech-acceptance.2ZjAs3/config.yaml`，监听 `127.0.0.1:18146`，关闭内容同步及插件后台任务，无 LLM/云发音凭据。未修改现有测试实例或真实数据库。
- `node /tmp/alcor-speech-acceptance.2ZjAs3/smoke.mjs`：页面 200、登录、英语/俄语词库、浏览器默认、云渠道不可用、语言偏好 0.9/1.1、无凭据云请求拒绝 400 通过；报告同目录 `http-report.json`。初次 smoke 发现 seed-demo 不包含语言档案，已用本实例的 API 添加英语/俄语和词句后复验通过；无业务代码问题。
- 二进制版本：`test-multilingual-speech`，构建基线 `d4b7cdf`，包含检查点 3 的保存交互/校验提示修正；构建元信息采用构建时 HEAD，不代表之后的文档提交 SHA。

## 保留限制

- 浏览器连接不可用：实际点击、视角切换的设备播放、手机视觉布局、自动播放策略和真实声音尚未人工验收。
- 本轮未配置真实云凭据，未调用真实付费服务；厂商授权、配额、支持音色与语速、真实听感需在具备条件时验收。
- 云配置按现有方式重启生效。新增厂商需服务端适配器，WASM speech 动态下载/热更新、录音/识别/评分、整篇/批量合成均未实现，属于已约定的非目标。
