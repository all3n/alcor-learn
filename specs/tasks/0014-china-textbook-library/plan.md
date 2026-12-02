# 0014 实施计划

## 提交检查点

1. **Checkpoint 1 — 规格文档、迁移 `0010`、后端 `textbook` 模块、OpenAPI 与同步脚本**
   - 范围：`specs/tasks/0014-china-textbook-library/*`、`server/internal/migration/m20261202_0010_china_textbooks.go`、`server/internal/migration/migration.go`、`server/internal/migration/migration_test.go`、`server/internal/modules/textbook/*`、`server/internal/app/app.go`、`server/internal/app/app_test.go`、`api/openapi.yaml`、`scripts/sync-vendor-datasets.sh`。
   - 验证：`cd server && go test -race ./internal/migration/... ./internal/modules/textbook/... ./internal/app/...`
   - 提交：`feat(textbook): add ChinaTextbook on-demand catalog, split-PDF merger and shelf API`

2. **Checkpoint 2 — 前端教材库、内置 PDF 阅读器与前端单测**
   - 范围：`web/src/api/schema.d.ts`、`web/src/api/client.ts`、`web/src/textbooksModel.ts`、`web/src/textbooks.tsx`、`web/src/App.tsx`、`web/scripts/test-textbooks.mjs`、`web/package.json`、`Makefile`。
   - 验证：`make gen && pnpm -C web typecheck && pnpm -C web test:textbooks && pnpm -C web build`
   - 提交：`feat(web): add ChinaTextbook library, on-demand importer and PDF reader`

3. **Checkpoint 3 — 全量回归、单二进制 E2E 实测与文档收尾**
   - 范围：`README.md`、`specs/tasks/0014-china-textbook-library/{README,implementation,verification}.md`。
   - 验证：`make test`、`make build VERSION=test-china-textbooks` 及孤立临时目录启动单二进制 E2E 验证（含 Range 分段读取、分片合并与只读拦截）。
   - 提交：`docs(textbook): document ChinaTextbook on-demand library and E2E verification`
