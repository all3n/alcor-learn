# 模块与接口设计

## 1. 目录与配置结构

### 1.1 本地浅克隆目录约定

```text
data/
└── vendor/
    ├── lilinji/
    │   └── English/                  # git clone --depth=1 --single-branch https://github.com/lilinji/English.git
    └── Badestrand/
        └── russian-dictionary/       # git clone --depth=1 --single-branch https://github.com/Badestrand/russian-dictionary.git
```

### 1.2 配置项扩展 (`server/internal/config/config.go`)

在 `Config` 结构体中新增：

```go
type DatasetsConfig struct {
    VendorDir string `mapstructure:"vendor_dir"`
}
```

- 默认值：`datasets.vendor_dir = "data/vendor"`（支持 `ALCOR_DATASETS_VENDOR_DIR` 环境变量覆盖）。
- 运行目录回退解析函数 `ResolveVendorDir(configured string)`：
  - 若 `configured` 非空且非默认 `"data/vendor"`，直接使用 `filepath.Clean(configured)`；
  - 若为默认 `"data/vendor"`，优先检查当前目录 `data/vendor` 是否存在；若不存在且 `../data/vendor` 存在（典型场景：`make dev-server` 在 `server/` 子目录下运行），自动采用 `../data/vendor`。

## 2. 本地 Vendor 词库存储与安全边界 (`vendor_store.go`)

在 `server/internal/modules/language/vendor_store.go` 中封装只读文件系统访问器 `VendorStore`：

1. **受控仓库白名单**：
   - `lilinji/English`（语种 `en`，允许扩展名 `.xlsx`、`.txt`、`.csv`、`.tsv`）
   - `Badestrand/russian-dictionary`（语种 `ru`，允许扩展名 `.csv`、`.tsv`、`.txt`）
2. **目录扫描 (`ListVendorDatasets`)**：
   - 遍历 `<vendor_dir>/<owner>/<repo>`，跳过 `.git`、`assets` 及所有隐藏目录（`.` 开头）。
   - 提取一级子目录作为 `group`（如 `3.四级`、`7.托福`；根目录文件记为 `根目录`），文件名去扩展名作为 `title`，返回文件大小 `size_bytes`。
   - 对扫描结果按 `group ASC, relative_path ASC` 排序，保证跨平台稳定输出。
3. **安全文件读取 (`ReadVendorFile`)**：
   - 拒绝空路径、绝对路径、反斜杠路径及包含 `.` / `..` 片段的 `relative_path`。
   - 校验文件扩展名符合对应仓库允许列表，且文件大小 `<= 15 MiB`。
   - 使用 `filepath.EvalSymlinks` 解析仓库根目录与目标文件的真实物理路径，强制校验目标真实路径严格位于仓库真实根目录之内（防止软链接逃逸读取宿主机任意文件）。
4. **与远程导入联动 (`ImportVocabRemote`)**：
   - `NormalizeAllowedDatasetURL` 同时解析出 `(canonicalURL, repoKey, repoRelPath, filename)`；
   - `ImportVocabRemote` 先尝试 `s.vendor.ReadVendorFile(repoKey, repoRelPath)`：若本地命中且无错误，直接进入 `ParseDatasetBytes` 零网络导入（`source_type = "vendor"`）；若本地未安装该文件，再回退调用 `s.fetcher.Fetch`。

## 3. HTTP API 扩展

1. **`GET /api/v1/language/datasets/vendor`**
   - 查询参数：`language_code`（可选，如 `en`、`ru`）
   - 响应 `LanguageVendorCatalog[]`（每个注册仓库一项）：
     - `repo`: `"lilinji/English"` | `"Badestrand/russian-dictionary"`
     - `language_code`: `"en"` | `"ru"`
     - `repo_url`: GitHub 仓库主页
     - `license`: 协议说明
     - `installed`: `boolean`（本地 `data/vendor/<repo>` 是否已存在有效词表文件）
     - `file_count`: `integer`
     - `files`: `LanguageVendorFile[]`（`{ relative_path, group, title, format, size_bytes }`）
2. **`POST /api/v1/language/vocab/import-vendor`**
   - 请求体：`{ language_code, repo, relative_path, book_id?, book_name?, default_tags?, offset?, limit? }`
   - 响应：`LanguageImportResult`（复用 `0012` 返回结构）

## 4. 前端交互设计 (`web/src/vocab-shelf.tsx`)

- 在“词书库与开源词表导入中心 -> 开源权威词库导入”页签顶部增加**本地 `data/vendor` 词库直导卡片**：
  - 若 `installed === true`：显示绿色 `本地已就绪（共 N 本词书 · 离线秒导）` 标签，提供**目录分类筛选下拉框**（自动聚合 `group`，如 `3.四级 (30)`、`4.六级 (46)`、`7.托福 (21)`、`7.雅思 (28)` 等）+ **词书关键词搜索框** + **词书下拉选择器**，选中后自动填充新单词本名称与推荐标签，点击“从本地 Vendor 秒速导入”直接调用 `POST /language/vocab/import-vendor`。
  - 若 `installed === false`：提示可在项目根目录运行 `make vendor-datasets` 将外部 GitHub 词库浅克隆至 `data/vendor/`，同时仍可使用下方的本地文件上传或在线直导。
