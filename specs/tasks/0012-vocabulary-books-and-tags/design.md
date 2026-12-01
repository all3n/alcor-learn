# 模块与接口设计

## 1. 架构概览

本次能力内聚在后端 `server/internal/modules/language` 与前端 `web/src/` 语言学习工作台中，不引入重型外部第三方解析库（Go 标准库直接解析 OOXML `.xlsx`、UTF-8/GB18030 `.txt` 与 OpenRussian TSV/CSV），并复用项目既有的公网安全 HTTP 拉取模型与 `PronunciationButton` 多渠道发音能力。

```mermaid
flowchart LR
  subgraph Web["前端语言学习工作台 (web/src)"]
    Page["language.tsx\n语种总览 + 词表筛选 + 批量整理"]
    Shelf["vocab-shelf.tsx\n我的单词本 + 官方词书 + 开源词库导入弹窗"]
    Flashcard["vocab-flashcard.tsx\n沉浸式闪卡背词与斩词"]
    Logic["vocab-book.ts\n粘贴解析 + 闪卡队列状态机 + 快捷键守卫"]
  end

  subgraph Server["后端语言模块 (server/internal/modules/language)"]
    Handler["handler.go\nJSON / Multipart 路由处理"]
    Service["service.go + wordbooks.go\n单词本管理 / 批量入库 / 学习队列"]
    Importers["importers.go + remote_import.go\nlilinji (.xlsx/.txt) + OpenRussian (.csv/.tsv)\n+ 白名单 GitHub 安全拉取"]
    Catalog["wordbooks_catalog.go\n离线精选词书 + 开源仓库快捷预设索引"]
    Repo["repository.go\n批量写入 CreateInBatches 与分组进度聚合"]
  end

  Page --> Shelf
  Page --> Flashcard
  Shelf --> Logic
  Flashcard --> Logic
  Page --> Handler
  Shelf --> Handler
  Flashcard --> Handler
  Handler --> Service
  Service --> Importers
  Service --> Catalog
  Service --> Repo
```

## 2. 数据模型与迁移设计

新增迁移 `server/internal/migration/m20261201_0009_vocab_books_and_tags.go`（ID：`20261201_0009_vocab_books_and_tags`），新增三张关系表，零侵入兼容历史 `language_vocab_items`：

1. **`language_vocab_books`（用户单词本表）**：
   - `id` (PK), `user_id`, `language_code` (size 16), `name` (size 96, `uk_vocab_book_user_lang_name`), `description` (size 512), `source_type` (`builtin` | `github` | `file` | `custom`), `catalog_code` (size 128, 记录内置代码或仓库预设标识), `cover_color` (size 16), `daily_goal` (int, 默认 20), `tags_json` (size 1024), `created_at`, `updated_at`。
2. **`language_vocab_book_items`（单词本与词条多对多关联表）**：
   - `id` (PK), `user_id` (index), `book_id` (`uk_vocab_book_item(1)`, index), `vocab_id` (`uk_vocab_book_item(2)`, index), `sort_order` (int), `created_at`。
3. **`language_vocab_item_tags`（词条自定义多标签索引表）**：
   - `id` (PK), `user_id` (`idx_vocab_user_lang_tag(1)`), `language_code` (`idx_vocab_user_lang_tag(2)`), `vocab_id` (`uk_vocab_item_tag(1)`, index), `tag` (size 64, `uk_vocab_item_tag(2)`, `idx_vocab_user_lang_tag(3)`), `created_at`。

## 3. 两大开源词库解析与安全设计（`importers.go` & `remote_import.go`）

### 3.1 `lilinji/English` 解析器（`.xlsx` 与 `.txt`）

1. **OOXML `.xlsx` 标准库安全解析**：
   - 使用 `archive/zip` 打开内存字节流，校验 ZIP 条目数 `<= 64`、单 XML 解压上限 `<= 32 MiB`（防御 Zip Bomb）。
   - 解析 `xl/sharedStrings.xml`（拼接 `<si>` 下全部 `<t>` 节点）与第一个工作表 `xl/worksheets/sheet1.xml`（或由 `workbook.xml` 定位的首表）。
   - 严格按单元格坐标属性 `r="A2" / "B2" / "C2" / "D2"` 计算列号（而非子节点下标，避免空单元格导致列错位），同时支持 `t="s"`（共享字符串）与 `t="inlineStr"`（内联字符串）。
   - **表头自适应映射**：识别首行 `单词/Word/英文`、`英音/UK`、`美音/US`、`音标/Phonetic`、`词性/POS`、`释义/中文/Definition/Meaning`、`例句/Example/Sentence`、`标签/Tags`：
     - 当同时存在 `英音` 与 `美音` 时：若两者相同（如 `[əˈbændən]`）只保留一份；若不同（如 `[əˈfeə(r)]` 与 `[əˈfer]`）合成为 `美 [əˈfer] · 英 [əˈfeə(r)]`。
     - 从释义文本行首提取常见英文词性前缀（`n.`, `v.`, `vt.`, `vi.`, `adj.`, `adv.`, `prep.`, `conj.`, `pron.`, `phr.` 等）填入 `PartOfSpeech`，并将多行释义规范化为清晰的 `; ` / 换行分隔文本。
   - 若文件前 8 字节命中 OLE2 魔数 `D0 CF 11 E0 A1 B1 1A E1`（旧版二进制 `.xls`），立即返回 `400 validation_error` 并提示转换为 `.xlsx` 或 `.txt`。
2. **`.txt` 词书解析**：
   - 自动剥离 UTF-8 BOM；若非合法 UTF-8 则使用 `golang.org/x/text/encoding/simplifiedchinese`（若已在依赖树中）或安全回退提示 UTF-8。
   - 支持制表符分隔行，以及 `lilinji/English` 扇贝/考纲 `.txt` 标准行格式 `^([A-Za-z][A-Za-z0-9\s'’./-]*?)\s+((?:n|v|vt|vi|adj|adv|prep|conj|pron|num|art|int|aux|abbr|phr)\..*)$`（例如 `cart n.手推车, ...` → `Term="cart"`, `PartOfSpeech="n."`, `Meaning="n.手推车, ..."`）。

### 3.2 `Badestrand/russian-dictionary`（OpenRussian）解析器

1. **格式识别与分隔符自适应**：
   - 读取首行表头，若包含 `bare` 且包含 `translations_en`（或 `translations_de`），判定为 OpenRussian 数据表；自动根据首行 `\t` 与 `,` 出现次数选择 TSV（GitHub 仓库原文件 `nouns.csv` / `verbs.csv` / `adjectives.csv` / `others.csv` 实际为 `\t` 分隔）或标准 CSV（TogetherDB 导出文件）。
   - 使用延迟引号模式（`LazyQuotes = true`）容忍词典原始数据中的散落撇号或引号。
2. **重音转换与词法富化**：
   - **重音规范化**：将 `accented` 列中元音后的英文单引号 `'`（如 `челове'к`, `говори'ть`, `кото'рый`）替换为 Unicode 组合重音符 `\u0301`（`челове́к`, `говори́ть`, `кото́рый`）作为 `Phonetic`。
   - **释义提取**：优先取 `translations_en`（若为空回退 `translations_de`；若均为空则跳过该未翻译词条，不计入有效导入额度）。
   - **词性与变格/变位摘要生成**：
     - 名词表（含 `gender` 列）：映射 `m -> сущ. (м.р.)`、`f -> сущ. (ж.р.)`、`n -> сущ. (ср.р.)`（`animate=1` 附加 `одуш.`）；提取 `sg_gen, sg_acc, sg_prep, pl_nom, pl_gen` 拼装进 `Example`（如 `变格：二格 челове́ка · 四格 челове́ка · 六格 челове́ке | 复数 лю́ди (二格 люде́й)`）。
     - 动词表（含 `aspect` 列）：映射 `imperfective -> гл. (несов.)`、`perfective -> гл. (сов.)`；提取 `partner`（体配对动词）、`presfut_sg1, presfut_sg2, presfut_pl3`（变位）与 `past_m, past_f` 拼装进 `Example`。
     - 形容词表（含 `decl_m_nom` 或 `comparative` 列）：`PartOfSpeech = "прил."`；提取阳/阴/中/复一格词形及比较级 `comparative` 拼装进 `Example`。
     - 其他词表：`PartOfSpeech = "проч."`。
3. **词频切片控制（`offset` + `limit`）**：
   - OpenRussian 词表天然按语料词频从高到低排序（單表可达 1.5 万–2.7 万词）。解析器在跳过空释义行后，按有效词条序号执行 `offset`（默认 `0`）与 `limit`（默认 `1000`，单次上限 `10000`）截取，方便用户一键导入“俄语高频名词 Top 1000”或分批导入“1001–2000”。

### 3.3 在线 GitHub 仓库导入安全边界（`remote_import.go`）

- **严格源白名单**：仅允许以下两个公开开源仓库路径，拒绝任何其他域名、用户、分支跳转、用户信息或 `..` 路径穿越：
  1. `lilinji/English`（允许 `github.com/lilinji/English/blob/<ref>/<path>` 或 `raw.githubusercontent.com/lilinji/English/<ref>/<path>`，仅允许 `.xlsx` / `.txt` / `.csv` / `.tsv` 扩展名）
  2. `Badestrand/russian-dictionary`（允许 `github.com/Badestrand/russian-dictionary/blob/<ref>/<path>` 或 `raw.githubusercontent.com/Badestrand/russian-dictionary/<ref>/<path>`，仅允许 `.csv` / `.tsv` / `.txt` 扩展名）
- **网络与体积防护**：强制 HTTPS 端口 443、DNS 公网 IP 校验（阻断回环/内网/链路本地 IP，测试环境可通过接口注入本地 Mock Fetcher）、请求超时 `25s`、最大响应字节数 `15 MiB`。

### 3.4 高吞吐批量入库与字段安全截断

- 所有导入词条统一经过字段安全截断（按 UTF-8 rune 截断：`term <= 120`, `phonetic <= 120`, `part_of_speech <= 32`, `meaning <= 500`, `example <= 1000`），避免个别超长词典释义触发数据库列长错误。
- `BulkImportVocab` 在单事务内：
  1. 一次性查出当前用户该语种已有 `term -> VocabItem` 映射；
  2. 新词通过 `CreateInBatches(..., 200)` 批量插入（数千词仅需十余次批量写）；已有词保留原熟练度与用户自定义释义（若原词缺音标或词性则温和补齐）；
  3. 一次性查出目标单词本已有 `vocab_id` 集合及已有 `(vocab_id, tag)` 集合，内存去重后以 `CreateInBatches(..., 300)` 批量写入 `language_vocab_book_items` 与 `language_vocab_item_tags`，完全跨 SQLite / MySQL / PostgreSQL 兼容。
- 单词本列表进度统计采用 SQL 分组聚合查询（`SELECT bi.book_id, v.status, COUNT(*) ... GROUP BY bi.book_id, v.status`），即使单本词书有 6,000+ 词也能在数毫秒内返回书架卡片进度。

## 4. HTTP API 契约扩展（`/api/v1/language`）

1. **内置词书与开源词库预设**
   - `GET /language/wordbooks/catalog?language_code=en`：返回离线精选内置词书目录及订阅状态。
   - `POST /language/wordbooks/subscribe`：`{ "catalog_code": "en_cet4" }` -> 幂等订阅离线精选词书。
   - `GET /language/datasets/presets?language_code=en`：返回 `lilinji/English` 与 `Badestrand/russian-dictionary` 的推荐词书快捷源列表（含仓库名称、许可证说明、预设路径、推荐默认词数上限）。
2. **多源词库导入**
   - `POST /language/vocab/import`（JSON 粘贴/结构化导入）：`{ language_code, book_id?, book_name?, default_tags?, format?, raw_text?, items?, offset?, limit? }` -> 返回 `LanguageImportResult`（`created_count, merged_count, skipped_count, total_processed, book`）。
   - `POST /language/vocab/import-file`（`multipart/form-data` 本地文件上传）：表单字段 `file`（`.xlsx/.txt/.csv/.tsv`）、`language_code`、`book_id`（可选）、`book_name`（可选，未传 `book_id` 时按书名创建或复用单词本）、`default_tags`（逗号分隔或 JSON）、`offset`、`limit` -> 返回 `LanguageImportResult`。
   - `POST /language/vocab/import-remote`（白名单 GitHub 在线导入）：`{ language_code, source_url, book_id?, book_name?, default_tags?, offset?, limit? }` -> 返回 `LanguageImportResult`。
3. **用户单词本管理**
   - `GET /language/wordbooks?language_code=en`
   - `POST /language/wordbooks`
   - `PUT /language/wordbooks/{id}`
   - `DELETE /language/wordbooks/{id}`
   - `POST /language/wordbooks/{id}/items`（批量加入已有词条）
   - `DELETE /language/wordbooks/{id}/items/{vocab_id}`（移出单词本）
4. **词条多标签与批量整理**
   - `GET /language/vocab`（新增 `book_id`、`tag` 筛选；`LanguageVocabItem` 新增 `tags: string[]` 与 `books: LanguageVocabBookBrief[]`）
   - `POST /language/vocab` & `PUT /language/vocab/{id}`（新增可选 `tags?: string[]`、`book_ids?: number[]`）
   - `POST /language/vocab/{id}/review`（`outcome` 扩展为 `known | fuzzy | forgot | mastered`）
   - `GET /language/tags?language_code=en`
   - `POST /language/vocab/tags/batch`
5. **沉浸式闪卡学习队列**
   - `GET /language/study-session?language_code=en&book_id=&tag=&mode=due_and_new&limit=20`

## 5. 前端组件设计

- **`web/src/vocab-book.ts`**：粘贴文本预解析、闪卡队列状态机（含 `forgot` 本轮队尾重现一次与统计）、标签规范化、键盘快捷键安全守卫（输入框/弹窗打开时不拦截按键）。
- **`web/src/vocab-shelf.tsx`**：
  - **我的单词本书架**：展示全部词库总卡与各单词本进度卡片，支持一键“开始背词”、筛选该词书、编辑目标与移除词书。
  - **词库中心与导入弹窗**（三合一清晰标签页）：
    1. **内置精选词书**：离线一键订阅四级、六级、托福、雅思、工作英语、少儿英语、俄语基础/交际词本；
    2. **开源词库导入（`lilinji/English` & `Badestrand/russian-dictionary`）**：提供**上传本地词表文件（`.xlsx / .txt / .csv / .tsv`）**与**GitHub 在线快捷拉取（可点选预设词书或粘贴上述两仓库内任意文件链接，俄语/大词书可选导入前 500 / 1000 / 3000 / 5000 词及起始偏移）**；
    3. **文本粘贴导入**：快速粘贴自定义多行词表预览导入。
- **`web/src/vocab-flashcard.tsx`**：沉浸式正反面闪卡、外语 `lang` 标记、`PronunciationButton` 单词与例句发音、俄语变格/变位提示展示、`1-4` 与 `Space` 快捷键、`标熟斩词` 及只读自测模式。
