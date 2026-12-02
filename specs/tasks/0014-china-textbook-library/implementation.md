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
- 2026-12-02（Checkpoint 2）：
  - 运行 `make gen` 生成最新 `web/src/api/schema.d.ts`，并在 `web/src/api/client.ts` 新增 `/textbooks*` 全套客户端方法（含支持鉴权头与 `X-Act-As-User` 的 `textbookFileBlob` 与 `uploadTextbook`）。
  - 创建纯辅助逻辑 `web/src/textbooksModel.ts` 与单元测试 `web/scripts/test-textbooks.mjs`，同步接入 `web/package.json` 与 `Makefile`。
  - 实现 `web/src/textbooks.tsx`（「我的教材书架」与「ChinaTextbook 目录库」双视图、级联筛选、单本按需下载/释放缓存、本地 PDF 上传、全宽内置 PDF 阅读器抽屉、页码书签、读书笔记、知识领域关联与一键记入学习记录）并在 `web/src/App.tsx` 挂载 `/textbooks` 路由。
- 2026-12-02（Checkpoint 3）：
  - 在真实 `--filter=blob:none` 仓验证中发现并修复了 `git ls-tree -l` 触发远端 promisor blob 懒拉取导致超时的问题：改为无 `-l` 的 `git -c core.quotePath=false ls-tree -r HEAD` 离线读取树对象（56 ms 完成全部 2,061 本独立教材索引）。
  - 补充 `catalog_test.go` 对无体积 3 字段 `git ls-tree` 输出的测试覆盖与前端“按需获取”体积占位显示。
  - 完成 `make test` 全量测试、`make build VERSION=test-china-textbooks` 单二进制构建、孤立目录 E2E 验证、真实 `data/vendor/TapXWorld/ChinaTextbook`（1.2 MB）2,061 本目录实测与 `README.md` 文档更新。


