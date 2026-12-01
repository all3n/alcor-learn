# 实现记录

- 当前状态：`in_progress`

## 阶段进度

- [x] 检查点 1：同步脚本、配置项与后端 `data/vendor` 安全扫描/直导 API（Commit: `3357a53`）
- [x] 检查点 2：前端本地 `data/vendor` 词书分类浏览与搜索秒导界面
- [ ] 检查点 3：真实 `data/vendor` 全量端到端验收与文档交付

## 检查点 1 明细（Commit: `3357a53`）

- 新增 `scripts/sync-vendor-datasets.sh`、`Makefile` `vendor-datasets` 目标、`config.example.yaml` `datasets.vendor_dir` 示例。
- 新增 `server/internal/modules/language/vendor_store.go`、`vendor_store_test.go`，扩展 `config.go`、`model.go`、`remote_import.go`、`service.go`、`wordbooks.go`、`handler.go`、`app.go`、`vocab_books_test.go`、`api/openapi.yaml`、`web/src/api/schema.d.ts`。
- `make gen` 与 `cd server && go test -race ./internal/config/... ./internal/modules/language/... ./internal/app/...` 全部通过。

## 检查点 2 明细

### 变更文件

- 修改 `web/src/api/client.ts`（导出 `LanguageVendorFile`、`LanguageVendorCatalog` 类型，新增 `languageVendorDatasets` 与 `importLanguageVocabVendor` 客户端方法）
- 修改 `web/src/vocab-book.ts`（新增 `filterVendorFiles` 与 `suggestVendorTags` 辅助函数）
- 修改 `web/src/vocab-shelf.tsx`、`web/src/language.tsx`（在开源词库导入页签接入“本地 `data/vendor` 词库直导”卡片，支持目录分类筛选、关键词检索、自动推断标签与秒级导入）
- 修改 `web/scripts/test-vocab-books.mjs`

### 验证结果

- `pnpm -C web test:vocab-books`：8/8 测试通过。
- `pnpm -C web typecheck`：通过。
- `pnpm -C web build`：通过。
