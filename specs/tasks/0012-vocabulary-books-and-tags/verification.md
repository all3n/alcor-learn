# 验证记录

- 当前状态：`verified`
- 验证日期：2026-12-01
- 验证环境：macOS (`darwin`)，Go 1.22+，Node.js 24，pnpm 10，SQLite

## 执行的验证命令与结果

### 1. OpenAPI 契约与后端并发竞态测试

```bash
make gen
cd server && go test -race ./internal/migration/... ./internal/modules/language/... ./internal/app/...
```

- **结果**：全部 `PASS`（退出码 `0`）。
- **覆盖证据**：
  - `TestUpDownRoundTrip` & `TestVocabBooksMigrationKeepsLanguageData`：验证 `20261201_0009_vocab_books_and_tags` 在 SQLite 下 `up -> down -> up` 往返无损，不破坏既有 `language_vocab_items` 数据。
  - `TestParseLilinjiXLSXAndRejectLegacyXLS` & `TestParseLilinjiTXTWithBOM`：验证 `lilinji/English` 共享字符串与内联字符串 `.xlsx`（含稀疏空列定位、英美音标去重/合并、多行释义词性提取）、UTF-8 BOM `.txt` 解析及旧版 `.xls` 安全拦截。
  - `TestParseOpenRussianNounsVerbsAdjectivesAndSlicing`：验证 `Badestrand/russian-dictionary` 的 `nouns.csv`、`verbs.csv` 解析，确认 `'` 撇号重音转为 `\u0301` 组合重音、空释义行跳过、变格/体配对/人称变位摘要生成及 `offset + limit` 词频截取准确。
  - `TestNormalizeAllowedRemoteDatasetURL` & `TestVocabularyBooksDatasetsTagsAndFamilyPermissionsHTTP`：验证 `github.com/.../blob/...` 自动规范化为 `raw.githubusercontent.com/...`、非白名单域名与路径穿越拦截（HTTP `422`）、跨用户越权关联词书拒绝（HTTP `422`）、以及家庭 `guardian` 协同写入与 `viewer` 只读拦截（HTTP `403`）。
  - `TestWordbooksSharedMasteryTagsBulkImportAndStudySession`：验证跨多本词书（`en_cet6`、`en_toefl`、自定义词书）共享熟练度与 `mastered` 标熟斩词实时同步、总有效词汇量不重复虚增、自定义标签筛选与批量打标、以及学习队列优先推送到期复习词。

### 2. 前端逻辑、SSR 与生产构建检查

```bash
pnpm -C web test:vocab-books
pnpm -C web typecheck
pnpm -C web build
```

- **结果**：6/6 前端测试通过，`tsc --noEmit` 零报错，Vite 生产构建成功（退出码 `0`）。
- **覆盖证据**：验证 TSV/竖线/`lilinji` TXT 粘贴预解析、标签规范化去重、闪卡 `forgot` 错词本轮重现一次（防死循环）与计数、输入框/弹窗聚焦下键盘快捷键防误触守卫、`FormData` 上传保留浏览器自动 boundary 与 `X-Act-As-User` 头，以及 `VocabFlashcardPanel`（含只读模式与 `lang` 属性）和 `VocabBooksShelf` 的 SSR 渲染安全性。

### 3. 全量回归测试与单二进制嵌入式生产构建

```bash
make test
make build VERSION=test-vocab-books
```

- **结果**：全仓 Go 测试 + 全部 5 组前端测试脚本（`ai-report`、`knowledge`、`study-plan`、`pronunciation`、`vocab-books`）+ 前后端嵌入式单二进制 `./bin/alcor` 构建全部通过（退出码 `0`）。

### 4. 独立临时数据库单二进制真实服务 E2E 验证

使用独立临时目录启动真实 `./bin/alcor` 进程：

- 执行 `./bin/alcor migrate up -> down -> up -> status`，确认 `20261201_0009_vocab_books_and_tags` 迁移往返正常。
- 启动 `./bin/alcor serve`，验证 `/healthz` 与内嵌前端路由 `/language` 返回 `200`。
- 通过真实 HTTP 与 `curl -F` 验证：订阅 `en_cet6` 与 `en_work`、上传 `lilinji/English` 格式 `雅思核心词.xlsx`（自动合并已有词 `mitigate` 并新增 `curriculum`）、上传 OpenRussian `nouns.csv`（验证俄语重音 `\u0301` 转换与学习队列返回）、对重合词 `mitigate` 执行 `mastered` 斩词后确认三本英语词书 `mastered_count` 同步更新为 `1`。

## 已知限制与残余风险

1. 自动化验证使用本地离线 fixture 验证 GitHub 远程拉取协议与白名单校验，实际生产环境中执行“GitHub 在线快捷直导”取决于服务器访问 `raw.githubusercontent.com` 的公网连通性；网络受限环境可直接使用“本地词表文件上传”通道导入完全相同的 `.xlsx / .txt / .csv` 文件。
2. `lilinji/English` 中极少数历史二进制 `.xls` 文件需先用 Excel/WPS/LibreOffice 另存为 `.xlsx` 或 `.txt` 后导入，界面与接口均已提供明确提示。
