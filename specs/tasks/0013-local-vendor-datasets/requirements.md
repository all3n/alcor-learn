# 需求与验收标准

## 背景

在任务 `0012` 中，系统已支持解析 `lilinji/English`（`.xlsx` / `.txt`）与 `Badestrand/russian-dictionary`（OpenRussian `.csv` / `.tsv`）格式，并提供在线 GitHub 拉取与本地单文件上传。但在实际开发与自托管部署中：

- 每次从 `raw.githubusercontent.com` 在线拉取大文件受网络波动影响，且无法直接浏览 `lilinji/English` 仓库中多达 960+ 本词书的完整目录树。
- 用户希望将外部 GitHub 词库项目通过浅克隆（`git clone --depth=1`）统一放在 `data/vendor/` 下，既方便离线长期复用与按需同步，又能让语言学习模块直接读取并浏览本地 `data/vendor/` 词书秒级导入。

## 用户确认结论

1. **目录层级与克隆方式**：按 `<owner>/<repo>` 命名空间浅克隆至 `data/vendor/lilinji/English` 与 `data/vendor/Badestrand/russian-dictionary`（`git clone --depth=1 --single-branch`），并提供可重复执行的同步脚本。
2. **前后端联动范围**：后端导入时优先读取本地 `data/vendor/`（零公网流量秒导），同时提供本地 `data/vendor/` 词书目录索引与搜索，前端导入中心可直接浏览/搜索本地全部词书一键导入。

## 功能需求

### 1. `data/vendor` 浅克隆规范与同步脚本

- 新增 `scripts/sync-vendor-datasets.sh` 与 `Makefile` `vendor-datasets` 命令：
  - 默认目标根目录为 `${VENDOR_DIR:-data/vendor}`。
  - 若目标仓库目录尚无 `.git`，执行 `git clone --depth=1 --single-branch <repo_url> <target_dir>`。
  - 若已存在 `.git`，执行 `git -C <target_dir> fetch --depth=1 origin` 并重置/快进到最新浅层提交，保证幂等可重入。
- `data/` 已在 `.gitignore` 中忽略，浅克隆产物不会进入主仓库提交。

### 2. 配置与运行目录自适应

- 在 `Config` 中新增 `datasets.vendor_dir`（默认值为 `"data/vendor"`，可通过 `config.yaml` 或环境变量 `ALCOR_DATASETS_VENDOR_DIR` 覆盖，在 `config.example.yaml` 示例中提供 `/data/vendor` 注释说明）。
- 兼容 `make dev-server`（在 `server/` 子目录执行）与根目录 `./bin/alcor serve`：当配置为默认相对路径 `"data/vendor"` 且当前工作目录下不存在 `data/vendor`、但父目录存在 `../data/vendor` 时，自动定位到 `../data/vendor`。

### 3. 本地 Vendor 词库索引、安全读取与离线优先回退

- **白名单仓库元数据注册**：内置受支持的 vendor 仓库清单（`lilinji/English` 对应 `en`，`Badestrand/russian-dictionary` 对应 `ru`）。
- **本地词库浏览接口 (`GET /language/datasets/vendor?language_code=en`)**：
  - 返回当前每个 vendor 仓库在本地是否已就绪（`installed: bool`）、已扫描到的可导入词表文件总数，以及文件条目列表（相对路径 `relative_path`、所属顶层分类目录 `group`、书名 `title`、扩展名 `format`、字节大小 `size_bytes`）。
  - 仅列出可导入词表文件（`lilinji/English` 仅收录 `.xlsx/.txt/.csv/.tsv`，自动忽略 `.git`、`assets`、`.pdf`、`.docx`、`.pptx`、`.png`、`.svg` 与旧版二进制 `.xls`；`Badestrand/russian-dictionary` 仅收录 `.csv/.tsv`）。
- **按本地相对路径直接导入 (`POST /language/vocab/import-vendor`)**：
  - 接收 `{ language_code, repo, relative_path, book_id?, book_name?, default_tags?, offset?, limit? }`，直接在本地读取文件并调用统一词库解析与批量入库管线。
  - **路径安全防护**：严格校验 `repo` 属于注册白名单，拒绝绝对路径、`..` 路径穿越、空字节及指向 `vendor_dir/<owner>/<repo>` 根目录之外的符号链接（`filepath.EvalSymlinks` 边界检查），并保持 `15 MiB` 单文件体积上限。
- **在线导入自动优先走本地 (`POST /language/vocab/import-remote`)**：
  - 当请求的 GitHub URL 对应文件在本地 `data/vendor/<owner>/<repo>/<file_path>` 已存在时，直接读取本地文件完成导入，无需发起任何外网 HTTP 请求；仅当本地文件不存在时回退至公网安全下载器。

### 4. 前端本地词库浏览器集成

- 在 `vocab-shelf.tsx` 的“开源权威词库导入”标签页中新增**本地 `data/vendor` 词库直导专区**（当检测到本地已安装词库时默认优先展示）：
  - 显示各仓库本地状态徽章（如 `lilinji/English 已就绪 · 900+ 本词书` / `未检测到本地克隆，可执行 make vendor-datasets`）。
  - 支持按目录分类下拉筛选（如 `3.四级`、`4.六级`、`5.考研`、`7.托福`、`7.雅思`、`8.商务英语`、`8.新概念英语` 等）与书名关键词即时搜索。
  - 点击任意词书自动带出推荐书名与默认标签，支持调整 `offset / limit` 与目标单词本后一键毫秒级本地导入。

## 非目标

- 不提供通过 Web API 远程触发服务端执行 `git clone` shell 命令的接口（避免远程进程执行面与长耗时阻塞，仓库克隆统一由运维/开发者在宿主机执行 `make vendor-datasets` 或挂载卷完成）。

## 验收标准

1. 本地 `/Users/wanghuacheng/work/alcor-learn/data/vendor/lilinji/English` 与 `/Users/wanghuacheng/work/alcor-learn/data/vendor/Badestrand/russian-dictionary` 完成浅克隆且 `.git` 历史深度为 1，主仓 `git status` 不产生未跟踪污染。
2. `GET /language/datasets/vendor?language_code=en` 与 `language_code=ru` 能准确扫描列出本地词表文件，过滤掉非词表文件（PDF/图片/`.xls`/`.git`）。
3. `POST /language/vocab/import-vendor` 可直接从本地 `data/vendor` 导入 `.xlsx`、`.txt` 与 OpenRussian `nouns.csv`；构造 `../` 路径穿越或外部软链时稳定拦截返回 `422`。
4. 当本地存在对应文件时，`POST /language/vocab/import-remote` 直接命中本地文件完成导入（即使断网或远端 Fetcher 报错仍能成功）。
5. 家庭 `viewer` 只读视角可浏览本地词书目录但禁止触发导入（返回 `403`），`make test` 与 `make build` 全量通过。
