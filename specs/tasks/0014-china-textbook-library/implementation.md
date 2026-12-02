# 0014 实现记录

## 进度流水

- 2026-12-02：完成 `TapXWorld/ChinaTextbook` 树结构调研（共 2,087 本 PDF，其中 182 本含 466 个 `.pdf.N` 分片，仓库树压缩后约 145 KB）并获得用户对规划的确认。
- 2026-12-02（Checkpoint 1）：
  - 新增数据库迁移 `server/internal/migration/m20261202_0010_china_textbooks.go` 并注册到 `migration.go`，补充 `TestChinaTextbooksMigration` 往返测试。
  - 实现 `server/internal/modules/textbook/`：
    - `catalog.go`：支持 GitHub Trees API 与 blobless Git `ls-tree` 解析，过滤无关文件、自动合并 `*.pdf_merge_folder/*.pdf.<N>` 分片条目并抽取学段/学科/版本/年级，支持 `.alcor-index.json` 原子读写及 `EvalSymlinks` 越权阻断；
    - `fetcher.go`：白名单 HTTPS:443 + 公网 DNS 校验（防 SSRF），支持按顺序流式拉取分片合并为本地 PDF 并校验 PDF 魔数；
    - `model.go` / `repository.go` / `service.go` / `handler.go`：提供 `/api/v1/textbooks/*` 全套接口（目录检索、刷新索引、按需导入、本地上传、进度书签与笔记更新、缓存清理与重下、`Range` 文件流、关联知识领域与一键记入学习记录）。
  - 在 `server/internal/app/app.go` 装配 `textbook` 模块，补充 `server/internal/app/textbook_test.go` 集成测试与 `api/openapi.yaml` 契约定义；
  - 扩展 `scripts/sync-vendor-datasets.sh`，通过 `--depth=1 --single-branch --filter=blob:none --no-checkout` 为 `TapXWorld/ChinaTextbook` 同步零 PDF 体积的目录元数据。
