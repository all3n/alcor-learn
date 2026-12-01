# 实现记录

- 当前状态：`verified`

## 阶段进度

- [x] 检查点 1：同步脚本、配置项与后端 `data/vendor` 安全扫描/直导 API（Commit: `3357a53`）
- [x] 检查点 2：前端本地 `data/vendor` 词书分类浏览与搜索秒导界面（Commit: `27b5529`）
- [x] 检查点 3：真实 `data/vendor` 全量端到端验收与文档交付

## 检查点 1 明细（Commit: `3357a53`）

- 新增 `scripts/sync-vendor-datasets.sh`、`Makefile` `vendor-datasets` 目标、`config.example.yaml` `datasets.vendor_dir` 示例。
- 新增 `server/internal/modules/language/vendor_store.go`、`vendor_store_test.go`，扩展 `config.go`、`config_test.go`、`model.go`、`remote_import.go`、`service.go`、`wordbooks.go`、`handler.go`、`app.go`、`vocab_books_test.go`、`api/openapi.yaml`、`web/src/api/schema.d.ts`。

## 检查点 2 明细（Commit: `27b5529`）

- 修改 `web/src/api/client.ts`、`web/src/vocab-book.ts`、`web/src/vocab-shelf.tsx`、`web/src/language.tsx`、`web/scripts/test-vocab-books.mjs`。
- 完成本地 `data/vendor` 词书目录分类过滤、关键词即时搜索、标签自动推断与秒导入口，前端测试、类型检查与 Vite 构建全部通过。

## 检查点 3 明细

- 更新 `README.md`、`specs/README.md` 与 `specs/tasks/0013-local-vendor-datasets/{README.md,implementation.md,verification.md}`，记录真实浅克隆目录全量验收数据并更新任务状态为 `verified`。
