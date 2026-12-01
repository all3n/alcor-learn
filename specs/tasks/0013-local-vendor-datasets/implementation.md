# 实现记录

- 当前状态：`in_progress`

## 阶段进度

- [x] 检查点 1：同步脚本、配置项与后端 `data/vendor` 安全扫描/直导 API
- [ ] 检查点 2：前端本地 `data/vendor` 词书分类浏览与搜索秒导界面
- [ ] 检查点 3：真实 `data/vendor` 全量端到端验收与文档交付

## 检查点 1 明细

### 变更文件

- 新增 `scripts/sync-vendor-datasets.sh`（幂等 `--depth=1 --single-branch` 浅克隆与更新脚本），修改 `Makefile`（新增 `vendor-datasets` 目标）、`config.example.yaml`
- 修改 `server/internal/config/config.go`、`server/internal/config/config_test.go`（新增 `datasets.vendor_dir` 与 `ResolveVendorDir` 子目录启动回退）
- 新增 `server/internal/modules/language/vendor_store.go`、`server/internal/modules/language/vendor_store_test.go`（注册白名单扫描、隐藏与非词表文件过滤、`EvalSymlinks` 软链与路径穿越拦截）
- 修改 `server/internal/modules/language/{model.go,remote_import.go,service.go,wordbooks.go,handler.go}` 与 `server/internal/app/app.go`（新增 `GET /language/datasets/vendor` 与 `POST /language/vocab/import-vendor`，`ImportVocabRemote` 本地 `data/vendor` 优先零流量读取）
- 修改 `server/internal/app/vocab_books_test.go`、`api/openapi.yaml`，生成 `web/src/api/schema.d.ts`

### 验证结果

- `make gen`：通过。
- `cd server && go test -race ./internal/config/... ./internal/modules/language/... ./internal/app/...`：全部通过（0 失败）。
