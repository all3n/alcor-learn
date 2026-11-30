# 架构设计

## 模块定位

新增 `server/internal/modules/language/` 垂直业务模块。
- 通用 `knowledge` / `mastery` 模块负责跨学科的知识图谱和通用知识点遗忘曲线；
- `language` 模块专门封装语言学习的领域模型（语种档案、词汇量统计与词本间隔复习、语法结构树/专题掌握度、听说读写四维指标及语种预设包），避免把词性、音标、俄语变格/变位和词汇量基数硬塞进通用知识点表中。

## 数据模型（迁移 `m20261130_0004_language_learning.go`）

### 1. `language_profiles`（用户语种档案与宏观指标）

- `id` (`uint64`, PK)
- `user_id` (`uint64`, UniqueIndex `uk_lang_user_code`, priority 1)
- `language_code` (`string`, `size:16`, UniqueIndex `uk_lang_user_code`, priority 2)：如 `en`（英语）、`ru`（俄语）、`ja`（日语）等
- `language_name` (`string`, `size:64`)：如 `英语 (English)`、`俄语 (Русский)`
- `current_level` (`string`, `size:32`)：如 `A1`、`A2`、`B1`、`B2`、`C1`、`C2` 或少儿启蒙/进阶
- `target_level` (`string`, `size:32`)
- `base_vocab_size` (`int`)：用户自评/测评的基础词汇量基数（未被逐词录入词本的已知词）
- `target_vocab_size` (`int`)：目标词汇量（如 2000、5000、10000）
- `listening_score` (`float64`)：听力能力评分 (0-100)
- `speaking_score` (`float64`)：口语能力评分 (0-100)
- `reading_score` (`float64`)：阅读能力评分 (0-100)
- `writing_score` (`float64`)：写作能力评分 (0-100)
- `ImmersionMinutes` (`int`)：累计听说读写沉浸时长（分钟）
- `notes` (`string`, `size:512`)
- `created_at` / `updated_at`

### 2. `language_vocab_items`（词汇本与掌握度）

- `id` (`uint64`, PK)
- `user_id` (`uint64`, UniqueIndex `uk_vocab_user_lang_term`, priority 1)
- `language_code` (`string`, `size:16`, UniqueIndex `uk_vocab_user_lang_term`, priority 2)
- `term` (`string`, `size:128`, UniqueIndex `uk_vocab_user_lang_term`, priority 3)：单词或短语（如 `resilient`、`здравствуйте`）
- `phonetic` (`string`, `size:128`)：音标或俄语重音标注（如 `/rɪˈzɪliənt/`、`здра́вствуйте`）
- `part_of_speech` (`string`, `size:32`)：词性（`n.`, `v.`, `adj.`, `сущ.`, `гл.` 等）
- `meaning` (`string`, `size:512`)：核心释义
- `example` (`string`, `size:1024`)：双语例句
- `topic` (`string`, `size:64`)：场景/主题标签
- `status` (`string`, `size:16`, Index)：`new`（生词）、`learning`（学习中）、`familiar`（熟悉）、`mastered`（已掌握）
- `proficiency` (`float64`)：0–100 掌握分
- `review_count` (`int`)
- `last_reviewed_at` (`*time.Time`)
- `next_review_at` (`*time.Time`, Index)
- `created_at` / `updated_at`

### 3. `language_grammar_topics`（语法掌握度条目）

- `id` (`uint64`, PK)
- `user_id` (`uint64`, UniqueIndex `uk_grammar_user_lang_title`, priority 1)
- `language_code` (`string`, `size:16`, UniqueIndex `uk_grammar_user_lang_title`, priority 2)
- `category` (`string`, `size:64`)：语法分类（如英语：`时态体系`、`复合从句`；俄语：`名词六格 (Падежи)`、`动词变位与体 (Виды глагола)`）
- `title` (`string`, `size:128`, UniqueIndex `uk_grammar_user_lang_title`, priority 3)：语法点名称
- `summary` (`string`, `size:1024`)：语法规则与变形规律说明
- `example_note` (`string`, `size:1024`)：典型例句与易错点笔记
- `difficulty` (`int`)：1–5
- `mastery_score` (`float64`)：0–100 掌握度评分
- `review_count` (`int`)
- `last_practiced_at` (`*time.Time`)
- `created_at` / `updated_at`

## 衡量指标计算模型（`LanguageSummaryDTO`）

针对用户的每个语种，实时聚合计算以下衡量指标：

1. **词汇量指标**：
   - `tracked_vocab_total`：词本中录入的总词数
   - `mastered_vocab_count`：词本中 `status == mastered`（或 `proficiency >= 80`）的词数
   - `learning_vocab_count`：词本中 `learning / familiar` 的词数
   - `due_vocab_count`：已到 `next_review_at` 待复习的词数
   - `effective_vocab_size`：`base_vocab_size + mastered_vocab_count`（综合有效词汇量）
   - `vocab_progress_pct`：`min(100, effective_vocab_size / target_vocab_size * 100)`
2. **语法掌握指标**：
   - `grammar_total`：该语种下的语法专题总数
   - `grammar_mastered`：`mastery_score >= 80` 的语法专题数
   - `avg_grammar_score`：所有语法专题的平均掌握度（0–100%）
3. **六维语言能力画像（Radar）**：
   - 词汇达成率（`vocab_progress_pct`）
   - 语法掌握度（`avg_grammar_score`）
   - 听力能力（`listening_score`）
   - 口语能力（`speaking_score`）
   - 阅读能力（`reading_score`）
   - 写作能力（`writing_score`）
   - 综合语言指数（`overall_proficiency`，六维加权平均）

## HTTP 接口

所有接口挂载在 `/api/v1/language`（自动继承 `Authenticate` 与 `X-Act-As-User` 视角切换及 `viewer` 只读保护）：

- `GET /language/overview`：获取当前视角用户所有在学语种的档案与聚合衡量指标列表
- `POST /language/profiles`：新增或保存一个语种档案（支持一键附带预设模板 `en_kid`、`en_adult`、`ru_foundation`）
- `PUT /language/profiles/:code`：更新指定语种档案（目标词汇量、基线词汇量、CEFR 等级、听说读写评分、沉浸时长等）
- `DELETE /language/profiles/:code`：删除指定语种档案及其词本/语法项
- `POST /language/profiles/:code/apply-template`：为指定语种一键导入预设核心词汇与语法体系
- `GET /language/vocab`：分页/筛选查询词汇本（支持 `language_code`、`status`、`due_only`、`keyword`）
- `POST /language/vocab`：新增单词（或批量导入单词）
- `PUT /language/vocab/:id`：编辑单词
- `POST /language/vocab/:id/review`：单词复习打卡（`outcome: known | fuzzy | forgot`），自动推进掌握度与下次复习时间
- `DELETE /language/vocab/:id`：删除单词
- `GET /language/grammar`：查询指定语种的语法专题列表
- `POST /language/grammar`：新增语法专题
- `PUT /language/grammar/:id`：更新语法专题及掌握度评分
- `DELETE /language/grammar/:id`：删除语法专题
