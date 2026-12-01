# 实施计划与确认

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-01
- 确认范围：内置官方词书 + 原生支持导入 `lilinji/English`（`.xlsx`/`.txt`）与 `Badestrand/russian-dictionary`（OpenRussian 词频与变格变位 `.csv`/`.tsv`）（同时支持本地文件上传与白名单在线直导）+ 自定义单词本 + 自定义多标签 + 沉浸式闪卡背词与斩词，分三个本地提交检查点实施
- 依据：展示更新方案后用户明确回复“好的 继续”
- 范围变化：按用户补充要求，纳入 `lilinji/English` 与 `Badestrand/russian-dictionary` 开源词库本地文件上传及白名单在线直导支持

---

## 分阶段实施与提交检查点

### 检查点 1：后端迁移、内置词书、`lilinji/English` 与 `Badestrand/russian-dictionary` 导入器及单词本/标签 API

**变更文件范围：**

- 新增 `server/internal/migration/m20261201_0009_vocab_books_and_tags.go`：创建 `language_vocab_books`、`language_vocab_book_items`、`language_vocab_item_tags` 表与索引，支持完整回滚。
- 修改 `server/internal/migration/migration.go`、`server/internal/migration/migration_test.go`：注册 `20261201_0009_vocab_books_and_tags` 并验证 `up -> down -> up`。
- 新增 `server/internal/modules/language/wordbooks_catalog.go`：定义 8 本离线精选词书及 `lilinji/English`、`Badestrand/russian-dictionary` 快捷预设目录。
- 新增 `server/internal/modules/language/importers.go`：基于 Go 标准库实现 `lilinji/English` OOXML `.xlsx` 解析器（含 Zip Bomb 防护、单元格坐标映射、英美音标合成、词性提取、OLE2 `.xls` 识别提示）、`.txt` 词书解析器、`Badestrand/russian-dictionary` TSV/CSV 解析器（`'` 重音转 `\u0301`、名词变格/动词体配对与变位/形容词词形提取、空释义跳过、`offset/limit` 切片）及通用 CSV/TSV 解析器。
- 新增 `server/internal/modules/language/remote_import.go`：实现仅限 `lilinji/English` 与 `Badestrand/russian-dictionary` 的 HTTPS 白名单 URL 规范化（支持 `github.com/.../blob/...` 转 `raw.githubusercontent.com/...`）、公网 IP 校验与体积受限下载器（支持测试注入 Mock Fetcher）。
- 新增 `server/internal/modules/language/wordbooks.go`：实现单词本 CRUD、离线词书订阅、`CreateInBatches` 高性能批量词条合并入库、词书进度 SQL 分组聚合、标签管理与 `StudySession` 学习队列。
- 修改 `server/internal/modules/language/{model.go,repository.go,service.go,handler.go}`：扩展模型/DTO、`mastered` 斩词结果、词条多标签与多词书关联、Multipart 文件上传与远程导入路由。
- 新增 `server/internal/modules/language/importers_test.go`、修改 `server/internal/modules/language/service_test.go`、新增 `server/internal/app/vocab_books_test.go`：覆盖真实格式 `.xlsx` 字节流解析、`.txt` 解析、OpenRussian 四类词表（名词/动词/形容词/其他）解析与重音转换、数千词批量合并性能与幂等性、跨词书熟练度同步、非白名单 URL / 私网 IP 拒绝、以及家庭 `guardian/viewer` 权限测试。
- 修改 `api/openapi.yaml` 并执行 `make gen` 更新 `web/src/api/schema.d.ts`。

**完成条件与验证命令：**

```bash
make gen
cd server && go test -race ./internal/migration/... ./internal/modules/language/... ./internal/app/...
```

**提交检查点 1：**
- 更新 `implementation.md`，审查暂存 diff，创建本地提交：`feat(language): add wordbooks, tags and lilinji/openrussian importers`

---

### 检查点 2：前端词书书架、开源词库导入中心、自定义标签与沉浸式闪卡背词

**变更文件范围：**

- 修改 `web/src/api/client.ts`：新增单词本、官方词书、开源词库预设、Multipart 文件上传导入（附带鉴权头与 `X-Act-As-User` 视角头）、白名单远程导入、多标签管理与闪卡学习队列 API 客户端方法。
- 新增 `web/src/vocab-book.ts`：实现粘贴文本预解析器、闪卡学习队列状态机（翻面、`forgot` 单次队尾重现巩固、轮次统计）、标签去重规范化与键盘快捷键防误触守卫。
- 新增 `web/src/vocab-shelf.tsx`：实现“我的单词本”书架卡片网格、自定义单词本弹窗，以及三合一“词库与导入中心”弹窗（① 离线精选词书订阅、② `lilinji/English` 与 `Badestrand/russian-dictionary` 本地文件上传 + 在线预设/仓库链接直导 + Top-N 词数区间选择、③ 文本粘贴导入）。
- 新增 `web/src/vocab-flashcard.tsx`：实现沉浸式闪卡背词组件（模式切换、外语 `lang` 标记、单词与例句 `PronunciationButton` 朗读、俄语变格/变位折叠参考、`1-4` 与 `Space` 快捷键、`忘记/模糊/认识/标熟斩词` 及只读自测模式）。
- 修改 `web/src/language.tsx`、`web/src/styles.css`：在语言学习页集成词书书架、闪卡入口、按词书+标签筛选栏、多选批量加入单词本/批量打标签工具条及词条弹窗标签/词书编辑。
- 新增 `web/scripts/test-vocab-books.mjs`，修改 `web/package.json` 与 `Makefile`（新增 `test:vocab-books` 并纳入 `make test`）：验证粘贴解析、Multipart 请求头透传、闪卡队列状态机、快捷键守卫及组件 SSR 渲染安全性。

**完成条件与验证命令：**

```bash
pnpm -C web test:vocab-books
pnpm -C web typecheck
pnpm -C web build
```

**提交检查点 2：**
- 更新 `implementation.md`，审查暂存 diff，创建本地提交：`feat(web): add wordbook shelf, dataset import center and flashcard study`

---

### 检查点 3：全量验证、真实单二进制端到端回归与文档交付

**变更文件范围：**

- 修改 `README.md`：补充单词本、`lilinji/English` 与 `Badestrand/russian-dictionary` 词表文件上传及在线导入说明、自定义标签与闪卡背词指南（含数据源开源协议说明）。
- 修改 `specs/README.md` 与 `specs/tasks/0012-vocabulary-books-and-tags/{README.md,requirements.md,design.md,plan.md,implementation.md,verification.md}`：记录完整验证结果并更新状态为 `verified`。

**完成条件与验证命令：**

```bash
make test
make build VERSION=test-vocab-books
# 独立临时 SQLite 数据库 + ./bin/alcor 执行迁移往返、.xlsx/.txt/OpenRussian 上传与本地 fixture 远程导入、跨词书共享进度及权限 E2E 验证
```

**提交检查点 3：**
- 更新任务文档状态为 `verified`，审查暂存 diff，创建本地提交：`docs(language): document vocabulary books and dataset imports`
