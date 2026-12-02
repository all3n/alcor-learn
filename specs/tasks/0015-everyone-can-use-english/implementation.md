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
