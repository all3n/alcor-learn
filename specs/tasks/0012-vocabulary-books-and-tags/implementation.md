# 实现记录

- 当前状态：`verified`

## 阶段进度

- [x] 检查点 1：后端迁移、内置词书、`lilinji/English` 与 `Badestrand/russian-dictionary` 导入器及单词本/标签 API（Commit: `f384bf1`）
- [x] 检查点 2：前端词书书架、开源词库导入中心、自定义标签与沉浸式闪卡背词（Commit: `9ad6f47`）
- [x] 检查点 3：全量验证、真实单二进制端到端回归与文档交付

## 检查点 1 明细（Commit: `f384bf1`）

### 变更文件

- 新增 `server/internal/migration/m20261201_0009_vocab_books_and_tags.go`
- 修改 `server/internal/migration/migration.go`、`server/internal/migration/migration_test.go`
- 新增 `server/internal/modules/language/wordbooks_catalog.go`（8 本内置精选词书：`en_cet4`、`en_cet6`、`en_toefl`、`en_ielts`、`en_work`、`en_kid`、`ru_foundation`、`ru_work`，以及 `lilinji/English` 与 `Badestrand/russian-dictionary` 推荐快捷预设源）
- 新增 `server/internal/modules/language/importers.go`（标准库 OOXML `.xlsx` 解析、`.txt` 解析、OpenRussian TSV/CSV 重音转换与变格变位合成、OLE2 `.xls` 检测与安全提示、JSON/CSV/TSV 通用解析）
- 新增 `server/internal/modules/language/remote_import.go`（严格限定 `lilinji/English` 与 `Badestrand/russian-dictionary` 的 HTTPS 白名单 URL 规范化与公网 IP 校验下载器）
- 新增 `server/internal/modules/language/wordbooks.go`（单词本 CRUD、目录订阅、`CreateInBatches` 批量词条合并与多标签同步、`BuildStudySession` 学习队列）
- 修改 `server/internal/modules/language/{model.go,repository.go,service.go,handler.go}`
- 修改 `server/internal/app/app.go`，新增 `server/internal/modules/language/importers_test.go`、`server/internal/app/vocab_books_test.go`，扩展 `server/internal/modules/language/service_test.go`
- 修改 `api/openapi.yaml`，生成 `web/src/api/schema.d.ts`

## 检查点 2 明细（Commit: `9ad6f47`）

### 变更文件

- 修改 `web/src/api/client.ts`（保留 `FormData` 自动 `multipart/form-data` boundary 与 `X-Act-As-User` 视角头，补充单词本、开源词库导入、标签与学习队列 API 方法）
- 新增 `web/src/vocab-book.ts`（粘贴词表预解析器、标签去重规范化、闪卡队列与 `forgot` 错词本轮重现一次状态机、键盘快捷键防误触守卫）
- 新增 `web/src/vocab-shelf.tsx`（单词本书架、自定义单词本编辑弹窗、三合一词书库与开源词表导入中心弹窗）
- 新增 `web/src/vocab-flashcard.tsx`（沉浸式闪卡背词与斩词组件，带外语 `lang` 属性、`PronunciationButton` 朗读、快捷键与陪伴只读自测降级）
- 修改 `web/src/language.tsx`、`web/src/styles.css`
- 新增 `web/scripts/test-vocab-books.mjs`，修改 `web/package.json` 与 `Makefile`

## 检查点 3 明细

### 变更文件

- 修改 `README.md`：补充单词本书架、`lilinji/English` 与 `Badestrand/russian-dictionary` 双通道导入说明、自定义多标签与沉浸式闪卡背词指南。
- 修改 `specs/README.md` 与 `specs/tasks/0012-vocabulary-books-and-tags/{README.md,implementation.md,verification.md}`：记录全量测试、嵌入式二进制构建与独立临时库 E2E 验收证据，状态更新为 `verified`。

## 偏差与后续建议

- 计划范围内无功能删减；针对 `lilinji/English` 仓库内极少数历史二进制 `.xls` 文件，实现了 OLE2 文件头自动检测与转换引导提示，仓库主流 `.xlsx`（900+ 本）与 `.txt` 均由 Go 标准库零外部重依赖原生解析。
- 后续如需进一步扩展，可在闪卡模式旁新增客观题测验（四选一释义、听音拼写）作为新规格任务。
