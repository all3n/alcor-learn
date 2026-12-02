# 0015 实现记录

## 进度流水

- 2026-12-03：完成 `ZuodaoTech/everyone-can-use-english` 仓库结构调研并获得用户确认（深度整合阅读器与 1000 小时训练台、`data/vendor` 稀疏检出跳过 `enjoy/`、整合于「语言学习」页内标签）。
- 2026-12-03（Checkpoint 1）：
  - 新增数据库迁移 `server/internal/migration/m20261202_0011_english_1000h.go` 并注册到 `migration.go`，补充 `TestEnglish1000hMigration`。
  - 实现 `server/internal/modules/english1000h/`：
    - `parser.go`：安全转换 `<span class="pho">`、行内原声 `<span class="speak-word-inline">`、HTML 音标对照表、`/images/*.svg` 与 `/audios/*.mp3` 为 GFM Markdown 与 `alcor-audio://` / `alcor-img://` 协议链接；
    - `store.go`：只读本地仓库目录排序扫描与 `filepath.EvalSymlinks` 越权阻断、允许音频/图片 MIME 解析；
    - `model.go` / `repository.go` / `service.go` / `handler.go`：挂载 `/api/v1/language/1000h/*` 接口（总览里程碑、章节正文与 `Range` 音频图片流、阅读打卡与学习记录、训练卡片 CRUD、AI 中文想法转书面/口语双版本与核心短语、跟读打卡、快速收词入英语词库）。
  - 在 `server/internal/app/app.go` 装配 `english1000h` 模块，补充 `server/internal/app/english1000h_test.go`、`api/openapi.yaml` 契约，并扩展 `scripts/sync-vendor-datasets.sh` 使用稀疏检出同步 `1000-hours`、`book`、`new-edition-drafts`。
- 2026-12-03（Checkpoint 2）：
  - 运行 `make gen` 生成最新 `web/src/api/schema.d.ts`，并在 `web/src/api/client.ts` 新增 `/language/1000h/*` 接口与鉴权 Blob 拉取方法 `english1000hAssetBlob`。
  - 创建纯辅助逻辑 `web/src/english1000hModel.ts` 与单元测试 `web/scripts/test-english-1000h.mjs`，接入 `web/package.json` 与 `Makefile`。
  - 实现 `web/src/english1000h.tsx`（1000h 里程碑仪表盘、音标与原声 MP3/SVG 图解安全阅读器、AI 中文想法双语改写、逐句 TTS 发音 + 本地 `MediaRecorder` 录音对比、一键收词入词本与打卡记账），并挂载至 `web/src/language.tsx` 英语语种 Tab。
- 2026-12-03（Checkpoint 3）：
  - 完成 `make test` 全仓回归与 `make build VERSION=test-english-1000h` 单二进制构建。
  - 运行 `./scripts/sync-vendor-datasets.sh` 成功稀疏同步 `ZuodaoTech/everyone-can-use-english` 至 `data/vendor/ZuodaoTech/everyone-can-use-english/`（仅保留 `1000-hours/`、`book/`、`new-edition-drafts/`，跳过 `enjoy/`）。
  - 启动单二进制 `./bin/alcor serve` 对接真实 `data/vendor/` 完成全链路 E2E 验收并补充 `README.md` 与规格验证文档。


