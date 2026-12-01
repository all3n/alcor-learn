# 实施计划与确认

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-02
- 确认范围：新增 `scripts/sync-vendor-datasets.sh` 与 `make vendor-datasets` 管理 `data/vendor/<owner>/<repo>` 浅克隆；打通后端 `datasets.vendor_dir` 本地安全扫描、直接导入与远程导入本地优先命中；打通前端本地 `data/vendor` 词书分类浏览与搜索秒导，分三个本地提交检查点实施
- 依据：展示 0013 方案后用户明确回复“同意”
- 范围变化：无

---

## 分阶段实施与提交检查点

### 检查点 1：同步脚本、配置项与后端 `data/vendor` 安全扫描/直导 API

**变更文件范围：**

- 新增 `scripts/sync-vendor-datasets.sh`（可执行脚本，支持幂等 `git clone --depth=1 --single-branch` 与后续浅层同步），修改 `Makefile` 增加 `vendor-datasets` 目标。
- 修改 `server/internal/config/config.go`、`server/internal/config/config_test.go`、`config.example.yaml`：增加 `datasets.vendor_dir` 配置与开发目录相对路径自适应解析。
- 新增 `server/internal/modules/language/vendor_store.go`：实现受控仓库白名单扫描、非词表文件过滤、软链接/路径穿越防护及本地文件读取。
- 修改 `server/internal/modules/language/{model.go,remote_import.go,wordbooks.go,service.go,handler.go}` 与 `server/internal/app/app.go`：接入 `VendorStore`（新增 `GET /language/datasets/vendor` 与 `POST /language/vocab/import-vendor`，并让 `ImportVocabRemote` 优先命中本地 `data/vendor`）。
- 新增 `server/internal/modules/language/vendor_store_test.go`、扩展 `server/internal/app/vocab_books_test.go`：测试目录扫描、非词表过滤、`../` 穿越与外部软链接拦截、远程导入优先命中本地文件（断网/远端失败仍成功）及家庭只读视角 `403` 拦截。
- 修改 `api/openapi.yaml` 并执行 `make gen` 生成 `web/src/api/schema.d.ts`。

**完成条件与验证命令：**

```bash
make gen
cd server && go test -race ./internal/config/... ./internal/modules/language/... ./internal/app/...
```

**提交检查点 1：**
- 更新 `implementation.md`，审查暂存 diff，创建本地提交：`feat(language): support local data/vendor dataset discovery and priority import`

---

### 检查点 2：前端本地 `data/vendor` 词书目录浏览与搜索秒导界面

**变更文件范围：**

- 修改 `web/src/api/client.ts`：新增 `LanguageVendorCatalog`、`LanguageVendorFile` 类型及 `languageVendorDatasets`、`importLanguageVocabVendor` 客户端方法。
- 修改 `web/src/vocab-book.ts`、`web/src/vocab-shelf.tsx`、`web/src/language.tsx`：在开源词库导入页增加本地 `data/vendor` 词书目录分类过滤、关键词搜索与一键秒导面板，自动根据目录名推断默认标签（如 `3.四级 -> 四级`）。
- 修改 `web/scripts/test-vocab-books.mjs`：新增本地 vendor 目录分组过滤、搜索匹配与默认标签推断单测及弹窗渲染检查。

**完成条件与验证命令：**

```bash
pnpm -C web test:vocab-books
pnpm -C web typecheck
pnpm -C web build
```

**提交检查点 2：**
- 更新 `implementation.md`，审查暂存 diff，创建本地提交：`feat(web): add local data/vendor wordbook browser and instant import`

---

### 检查点 3：真实 `data/vendor` 端到端验证与文档交付

**变更文件范围：**

- 修改 `README.md`、`specs/README.md`、`specs/tasks/0013-local-vendor-datasets/{README.md,implementation.md,verification.md}`：补充 `make vendor-datasets` 与本地 `data/vendor` 离线词库浏览导入文档，记录针对真实浅克隆 `data/vendor/lilinji/English` 与 `data/vendor/Badestrand/russian-dictionary` 的扫描与导入验收数据。

**完成条件与验证命令：**

```bash
make test
make build VERSION=test-vendor-datasets
# 使用真实浅克隆的 data/vendor 目录 + 独立临时 SQLite 库启动 ./bin/alcor 执行真实词书扫描与秒级导入验收
```

**提交检查点 3：**
- 更新状态为 `verified`，审查暂存 diff，创建本地提交：`docs(language): document data/vendor shallow clone workflow and verification`
