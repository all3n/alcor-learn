# 0014 需求与验收标准

## 背景与已确认产品决策

`TapXWorld/ChinaTextbook` 仓库总体积约 **43.42 GB**，包含 **2,087 本教材 PDF**，其中 **182 本**因单文件超过 50 MB 而在仓库内以 `*.pdf_merge_folder/<书名>.pdf.1`、`.pdf.2` ... 形式切分为 35 MB 分片。

用户已确认核心方向：

1. **产品定位**：独立「教材库」模块（侧边栏 `/textbooks` 专属入口），包含个人/孩子书架、内置 PDF 阅读器、页码进度书签与读书笔记，支持一键关联知识图谱领域与记入学习记录，并沿用 `X-Act-As-User` 家庭视角与 `viewer` 只读权限隔离。
2. **本地化与按需策略**：采用「轻量目录索引（约 145 KB JSON 或 `--filter=blob:none --no-checkout` 零体积 Git 元数据）+ 单本按需下载缓存到 `data/vendor/TapXWorld/ChinaTextbook/pdfs/` + 自动按序合并 `.pdf.1/.pdf.2` 分片 + 释放本地缓存 + 本地 PDF 上传」。
3. **本期范围**：完整覆盖多维目录筛选（学段/学科/版本/关键词）、按需导入与缓存管理、内置 PDF 阅读器（支持 HTTP Range 流式传输与认证 Blob 加载）、页码书签与读书笔记、一键记入学习记录及知识图谱领域联动。

## 功能需求

1. **零冗余目录索引与多维筛选**：
   - 支持从 GitHub Trees API 同步目录索引，或直接读取本地 `data/vendor/TapXWorld/ChinaTextbook/.alcor-index.json` / blobless `.git` 的 `git ls-tree`；
   - 自动忽略 `.cache/`、`.exe`、`.png`、`.md`、`.djvu` 等非 PDF 文件，仅保留 `.pdf` 与 `.pdf.<N>`；
   - 自动将 `*.pdf_merge_folder/<书名>.pdf.<N>` 归并为逻辑单本教材，按数字序号（1, 2, ..., 10）排列并累加大小；
   - 支持按学段（`小学`、`小学（五•四学制）`、`初中`、`初中（五•四学制）`、`高中`、`大学`、`习题与教辅`）、学科、出版社/版本、关键词、是否已缓存进行级联筛选与分页。
2. **按需下载、分片合并与共享缓存复用**：
   - 导入教材时可选择「立即按需下载并加入书架」或「仅加入书架暂不下载」；
   - 若本地缓存 `data/vendor/TapXWorld/ChinaTextbook/pdfs/<source_path>` 已存在且为有效 PDF（`%PDF-`），直接复用，零重复下载；
   - 若存在多个 `.pdf.<N>` 分片，按顺序流式拉取并拼接写入临时文件，校验 `%PDF-` 文件头后原子落盘；
   - 家庭成员导入同一本教材时复用本地共享缓存；清理本地缓存（`DELETE /textbooks/:id/cache`）仅移除本地磁盘 PDF（`upload` 类型不可清理），保留书架条目、页码和笔记。
3. **本地 PDF 上传**：
   - 支持用户手动上传本地 PDF（最大 100 MiB，校验扩展名与 `%PDF-` 魔数），隔离存储于 `data/vendor/uploads/textbooks/u<userID>/`。
4. **阅读工作台、知识领域关联与学习记录联动**：
   - 提供 `GET /textbooks/:id/file` 接口（`http.ServeContent` 支持 HTTP `Range` 请求与 `inline`/`attachment`），前端通过携带 `Authorization` 与 `X-Act-As-User` 的 Blob URL 在内置 `<iframe title={...}>` 阅读器中展示；
   - 支持更新当前页码、总页数、读书笔记、标签与关联知识领域，并支持一键生成 `reading` 类型学习记录；
   - 支持 `./scripts/sync-vendor-datasets.sh` 为 `TapXWorld/ChinaTextbook` 初始化 `--depth=1 --single-branch --filter=blob:none --no-checkout` 零 PDF 体积元数据仓并生成 `.alcor-index.json`。

## 安全与非功能要求

- 严禁全量 `git clone TapXWorld/ChinaTextbook`；
- 外网同步与分片下载仅允许 HTTPS:443 白名单地址（`api.github.com/repos/TapXWorld/ChinaTextbook/...` 与 `raw.githubusercontent.com/TapXWorld/ChinaTextbook/...`），校验公网 DNS 解析防 SSRF；
- 所有本地路径均执行 `filepath.EvalSymlinks` 边界 containment 检查，彻底阻断路径穿越与符号链接逃逸；
- 兼容 SQLite / MySQL / PostgreSQL，数据库迁移支持 `up -> down -> up` 可逆回滚。
