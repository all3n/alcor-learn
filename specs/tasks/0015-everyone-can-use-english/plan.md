# 0015 实施计划

## 提交检查点

1. **Checkpoint 1 — 规格文档、迁移 `0011`、后端 `english1000h` 模块、OpenAPI 与同步脚本**
   - 范围：`specs/tasks/0015-everyone-can-use-english/*`、`server/internal/migration/m20261202_0011_english_1000h.go`、`server/internal/migration/migration.go`、`server/internal/migration/migration_test.go`、`server/internal/modules/english1000h/*`、`server/internal/app/app.go`、`server/internal/app/english1000h_test.go`、`api/openapi.yaml`、`scripts/sync-vendor-datasets.sh`。
   - 验证：`cd server && go test -race ./internal/migration/... ./internal/modules/english1000h/... ./internal/app/...`
   - 提交：`feat(english1000h): add 1000h & everyone-can-use-english reader, drill API and sparse vendor sync`

2. **Checkpoint 2 — 前端「一千小时 & 人人都能用英语」阅读器与训练工作台**
   - 范围：`web/src/api/schema.d.ts`、`web/src/api/client.ts`、`web/src/english1000hModel.ts`、`web/src/english1000h.tsx`、`web/src/language.tsx`、`web/src/styles.css`、`web/scripts/test-english-1000h.mjs`、`web/package.json`、`Makefile`。
   - 验证：`make gen && pnpm -C web typecheck && pnpm -C web test:english-1000h && pnpm -C web build`
   - 提交：`feat(web): add 1000h & everyone-can-use-english reader and shadowing studio`

3. **Checkpoint 3 — 稀疏仓库同步、全量回归、实机 E2E 与文档收尾**
   - 范围：`README.md`、`specs/tasks/0015-everyone-can-use-english/{README,implementation,verification}.md`。
   - 验证：`make test`、`make build VERSION=test-english-1000h`、`./scripts/sync-vendor-datasets.sh` 验证稀疏同步（无 `enjoy/`），并以单二进制实跑端到端验证（目录、语音课 SVG/MP3 Range、章节打卡、训练卡打卡与快速收词）。
   - 提交：`docs(english1000h): document everyone-can-use-english integration and E2E verification`
