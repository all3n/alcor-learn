# 验证记录

- 当前状态：`verified`
- 验证日期：2026-12-02
- 验证环境：macOS (`darwin`)，Go 1.22+，Node.js 24，pnpm 10，SQLite，真实本地 `data/vendor/` 浅克隆

## 验证项与证据

### 1. `data/vendor/` 浅克隆产物检查

- `data/vendor/lilinji/English`：`git rev-list --count HEAD == 1`（浅克隆深度为 1），包含 `964` 个可导入词表文件（949 个 `.xlsx` + 15 个 `.txt`）。
- `data/vendor/Badestrand/russian-dictionary`：`git rev-list --count HEAD == 1`（浅克隆深度为 1），包含 `4` 个 OpenRussian 词频 CSV 文件（`nouns.csv`、`verbs.csv`、`adjectives.csv`、`others.csv`）。
- `sh -n scripts/sync-vendor-datasets.sh`：脚本语法检查通过（退出码 `0`）。
- `git status --short`：无 `data/` 下任何未忽略文件污染主仓。

### 2. 后端并发竞态与安全性测试

```bash
make gen
cd server && go test -race ./internal/config/... ./internal/modules/language/... ./internal/app/...
```

- **结果**：全部 `PASS`（退出码 `0`）。
- **覆盖重点**：
  - `TestDatasetsVendorDirConfigAndResolution`：`datasets.vendor_dir` 默认值、`ALCOR_DATASETS_VENDOR_DIR` 覆盖、`server/` 子目录自动回退 `../data/vendor`。
  - `TestVendorStoreScanningAndSecurityBoundaries`：目录过滤（跳过 `.git`、`assets`、`.pdf`、`.xls`）、越权仓库与 `../` 路径穿越拦截、`EvalSymlinks` 跨目录软链逃逸拦截（`errs.ErrValidation`）。
  - `TestImportVocabRemotePrefersLocalVendorZeroNetwork`：注入必然报错的 `failingDatasetFetcher`，验证 `ImportVocabRemote` 命中本地 `data/vendor` 零外网调用成功导入并标记 `source_type = "vendor"`。
  - `TestLocalVendorDatasetsHTTPAndFamilyPermissions`：验证家庭 `viewer` 可浏览 `GET /language/datasets/vendor` 但 `POST /language/vocab/import-vendor` 返回 `403`，路径穿越返回 `422`。

### 3. 全量回归测试与嵌入式生产构建

```bash
make test
make build VERSION=test-vendor-datasets
```

- **结果**：全仓 Go 测试、5 组前端测试（含 8/8 `test:vocab-books`）、`tsc --noEmit` 与嵌入式单二进制 `./bin/alcor` 构建全部通过（退出码 `0`）。

### 4. 真实 `data/vendor/` 单二进制端到端验收

基于真实已克隆的 `data/vendor/` 启动 `./bin/alcor`（独立临时 SQLite 库）：

- `GET /api/v1/language/datasets/vendor?language_code=en`：扫描全部 `964` 本英语词书耗时 **`36.8 ms`**（自动排除 406 份 PDF、108 份 DOCX、3 份旧 `.xls` 及海报素材）。
- `GET /api/v1/language/datasets/vendor?language_code=ru`：返回 `4` 份 OpenRussian 词频文件。
- `POST /api/v1/language/vocab/import-vendor` 导入 `lilinji/English` `3.四级/四级新大纲词汇表.xlsx`：新增 **`4,082` 词**，总耗时 **`291.3 ms`**（`source_type: "vendor"`）。
- `POST /api/v1/language/vocab/import-vendor` 导入 `Badestrand/russian-dictionary` `nouns.csv`（`limit: 500`）：新增 **`500` 词**（含重音转换与变格提示），总耗时 **`56.1 ms`**。
- `POST /api/v1/language/vocab/import-remote` 传入 `https://github.com/lilinji/English/blob/main/7.雅思/王陆807雅思词汇写作第2版.xlsx`：直接命中本地 `data/vendor/` 完成解析（共处理 **`1,116` 词**，其中新增 `648` 词、自动合并四级重合词 `468` 词，`source_type: "vendor"`），耗时 **`163.5 ms`**。

## 已知限制

- 若运行环境未执行 `make vendor-datasets` 且未挂载本地词库目录，本地 Vendor 卡片会提示未克隆并保留文件上传与白名单在线拉取入口。
