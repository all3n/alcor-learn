# 0014 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/migration/... ./internal/modules/textbook/... ./internal/app/...`
- **结果**：全部通过（`migration` 6 项、`textbook` 7 项、`app` 14 项，含 `TestChinaTextbooksMigration` 与 `TestChinaTextbookHTTPWorkflow`）。

## Checkpoint 2 验证

- **命令**：`make gen && pnpm -C web typecheck && pnpm -C web test:textbooks && pnpm -C web build`
- **结果**：全部通过（`tsc --noEmit` 零错误、`test-textbooks.mjs` 2/2 通过、`vite build` 顺利输出 `textbooks` 独立懒加载分片）。

## Checkpoint 3 全量回归、构建与实机 E2E 验证

1. **全量回归与单二进制构建**：
   - 执行 `make test && make build VERSION=test-china-textbooks`（在修复 `git ls-tree -r HEAD` 无 `-l` 后最终重跑）。
   - 结果：Go 全模块测试、OpenAPI 类型生成、`tsc --noEmit`、`test:ai-report`、`test:knowledge`、`test:study-plan`、`test:pronunciation`、`test:vocab-books`、`test:textbooks` 全部通过，`./bin/alcor` 构建成功（exit code 0）。
2. **单二进制隔离 E2E（临时 SQLite + 临时 vendor 目录）**：
   - 验证 `/textbooks` SPA 路由、`GET /api/v1/textbooks/catalog`、`POST /api/v1/textbooks/import`（本地缓存复用）、`GET /api/v1/textbooks/:id/file`（`Range: bytes=0-7` 返回 `206 Partial Content` + `application/pdf`）、`PUT /api/v1/textbooks/:id` 页码笔记保存、`POST /api/v1/textbooks/:id/study-logs` 学习记录生成、`POST /api/v1/textbooks/upload` 本地上传、`DELETE /api/v1/textbooks/:id/cache` 释放缓存后读取返回 `404`。
   - 结果：`SINGLE_BINARY_E2E_PASS`。
3. **真实 `TapXWorld/ChinaTextbook` 零冗余元数据同步与目录解析**：
   - 执行 `./scripts/sync-vendor-datasets.sh` 拉取 `--depth=1 --single-branch --filter=blob:none --no-checkout` 元数据并保留已有 `lilinji/English`、`Badestrand/russian-dictionary` 浅克隆。
   - 随后启动 `./bin/alcor` 连接临时库与真实 `data/vendor/` 查询 `GET /api/v1/textbooks/catalog?stage=大学`：
     - 用时：`56.1 ms`，`index_source: "git_metadata"`，`index_ready: true`；
     - 共收录 **2,061 本独立 PDF 教材**（由 1,905 单文件 + 182 分片组对 26 个重复条目去重合并，覆盖全部 7 个学段：`小学`、`小学（五•四学制）`、`初中`、`初中（五•四学制）`、`高中`、`大学`、`习题与教辅`）；
     - 整个 `data/vendor/TapXWorld/ChinaTextbook`（含 `.git` 与生成的 956 KB `.alcor-index.json`）总占用仅 **1.2 MB**（对比上游 43.42 GB），零多余 PDF 下载。
