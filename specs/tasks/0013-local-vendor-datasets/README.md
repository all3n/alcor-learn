# 0013 本地 data/vendor 外部开源词库浅克隆管理与离线直连浏览导入

| 字段 | 内容 |
| --- | --- |
| 状态 | `in_progress` |
| 创建日期 | 2026-12-02 |
| 最后更新 | 2026-12-02 |
| 负责人 | Antigravity |
| 类型 | 外部开源数据集管理 / 本地离线词库浏览 / 后端与前端集成 |

## 任务摘要

将外部开源词库 GitHub 项目通过 `git clone --depth=1 --single-branch`（shallow clone）统一存放在本地忽略目录 `data/vendor/<owner>/<repo>` 下，并打通前后端本地词库检索与零公网流量秒级导入能力：

1. **标准化 `data/vendor/` 浅克隆目录与一键同步脚本**：
   - 存放路径：`data/vendor/lilinji/English` 与 `data/vendor/Badestrand/russian-dictionary`（位于 `.gitignore` 已忽略的 `data/` 下，不污染主仓 Git 历史）。
   - 提供幂等同步脚本 `scripts/sync-vendor-datasets.sh` 与 `Makefile` 目标 `make vendor-datasets`（未克隆时执行 `git clone --depth=1 --single-branch`，已存在时可执行 `git pull --depth=1 --ff-only` 更新）。
2. **后端优先命中本地 `data/vendor/` + 安全目录扫描**：
   - 新增配置项 `datasets.vendor_dir`（默认 `data/vendor`，在 `make dev-server` 子目录启动时自动回退检测 `../data/vendor`，生产容器可配 `/data/vendor`）。
   - 在执行 GitHub 预设或链接导入（`/language/vocab/import-remote`）时，若本地 `data/vendor/<owner>/<repo>/...` 已存在对应文件，**直接从本地磁盘毫秒级读取解析**，零公网请求；本地不存在时才回退公网 HTTPS 拉取。
   - 新增本地词库目录检索与直接导入接口（`GET /language/datasets/vendor`、`POST /language/vocab/import-vendor`），安全扫描本地已克隆的 900+ 本 `.xlsx/.txt` 英语词书与 OpenRussian `.csv/.tsv` 词频表（严格防路径穿越与符号链接逃逸）。
3. **前端本地 `data/vendor` 词书浏览器**：
   - 在“词书库与开源词表导入中心”展示本地 `data/vendor` 就绪状态，支持按分类目录（如 `3.四级`、`4.六级`、`7.托福`、`7.雅思`、`8.商务英语`、`8.新概念英语`、OpenRussian 等）筛选与关键词搜索本地全部词书，一键设置词数上限与标签秒级导入。

## 文档索引

- [需求与验收](requirements.md)
- [模块与接口设计](design.md)
- [实施计划与确认](plan.md)
- [实现记录](implementation.md)
- [验证记录](verification.md)
