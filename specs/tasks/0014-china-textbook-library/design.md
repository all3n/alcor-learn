# 0014 模块与接口设计

## 数据库 Schema（Migration `20261202_0010_china_textbooks`）

新增 `textbooks` 表（`server/internal/migration/m20261202_0010_china_textbooks.go`）：

- `id` (PK)
- `user_id` (NOT NULL, index, 联合唯一索引 `(user_id, source_repo, source_path)`)
- `source_type` (`chinatextbook` | `upload`)
- `source_repo` (`TapXWorld/ChinaTextbook` | `local-upload`)
- `source_path` (逻辑教材路径，如 `小学/数学/人教版/一年级上册.pdf` 或 `upload-<uuid>-name.pdf`)
- `part_paths_json` (JSON 数组，保存原始仓库单文件或分片路径列表)
- `title`, `stage`, `subject`, `edition`, `grade`
- `local_path` (相对于 `data/vendor` 的安全路径；未缓存时为空)
- `file_size_bytes`, `part_count`, `current_page`, `total_pages`
- `notes`, `tags`
- `linked_domain_id` (`*uint64`, index)
- `last_read_at`, `created_at`, `updated_at`

## 后端模块边界（`server/internal/modules/textbook/`）

- `catalog.go`：
  - 解析 GitHub Trees API JSON（`ParseGitHubTree`）和 `git ls-tree -r -l HEAD`（`ParseGitLsTree`）；
  - 将 `*.pdf_merge_folder/<name>.pdf.<N>` 归一化为逻辑路径 `<dir>/<name>.pdf`，保留按序号排序的 `PartPaths`；
  - 从路径与文件名抽取 `Stage` / `Subject` / `Edition` / `Grade` / `Title`；
  - 将索引持久化至 `<vendorDir>/TapXWorld/ChinaTextbook/.alcor-index.json`（原子替换写入）。
- `fetcher.go`：
  - `TextbookFetcher` 接口与默认 `SafeTextbookFetcher` 实现；
  - 公网 IP DNS 校验与 HTTPS:443 重定向限制；
  - `DownloadAndMergePDF` 顺序拉取各分片（或单 PDF），写入 `.tmp` 并校验 `%PDF-` 文件头后原子重命名。
- `repository.go` / `service.go` / `handler.go`：
  - `KnowledgePort` 与 `LearningPort` 接口解耦知识领域校验与学习日志写入；
  - `GET /textbooks/catalog`, `POST /textbooks/catalog/sync`, `GET /textbooks`, `POST /textbooks/import`, `POST /textbooks/upload`, `GET /textbooks/:id`, `PUT /textbooks/:id`, `POST /textbooks/:id/download`, `DELETE /textbooks/:id/cache`, `DELETE /textbooks/:id`, `GET /textbooks/:id/file`, `POST /textbooks/:id/study-logs`。

## 前端架构（`web/src/textbooksModel.ts` + `web/src/textbooks.tsx`）

- 路由 `/textbooks` 挂载在受保护应用内（支持 `X-Act-As-User` 子账号视角与 `viewer` 只读保护）；
- 目录库 Tab 与书架 Tab 双视图切换，支持本地上传、单本按需下载、释放缓存；
- 阅读器 Drawer 使用 `api.textbookFileBlob` 拉取带鉴权头的 `Blob` 并创建临时 `ObjectURL`（关闭/切换时及时 `revokeObjectURL`），内嵌 `<iframe title={book.title} src={buildPdfViewerSrc(blobUrl, page)} />` 并配合右侧书签/笔记/领域/学习记录联动面板。
