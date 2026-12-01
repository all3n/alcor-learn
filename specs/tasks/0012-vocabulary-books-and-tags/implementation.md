# 实现记录

- 当前状态：`in_progress`

## 阶段进度

- [x] 检查点 1：后端迁移、内置词书、`lilinji/English` 与 `Badestrand/russian-dictionary` 导入器及单词本/标签 API
- [ ] 检查点 2：前端词书书架、开源词库导入中心、自定义标签与沉浸式闪卡背词
- [ ] 检查点 3：全量验证、真实单二进制端到端回归与文档交付

## 检查点 1 明细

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

### 验证结果

- `make gen`：通过（生成 `web/src/api/schema.d.ts`）。
- `cd server && go test -race ./internal/migration/... ./internal/modules/language/...`：通过。
- `cd server && go test -race -run TestVocabularyBooksDatasetsTagsAndFamilyPermissionsHTTP ./internal/app/...`：通过（验证 `.xlsx` 上传、OpenRussian `nouns.csv` 导入、GitHub 白名单链接规范化、越权拒绝 `422` 与家庭 `viewer` 只读拦截 `403`）。
