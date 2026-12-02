# 0015 模块与接口设计

## 数据库 Schema（Migration `20261202_0011_english_1000h`）

1. `english_1000h_lesson_progress`：
   - `id`, `user_id`, `lesson_path`（联合唯一索引 `(user_id, lesson_path)`）, `section`, `title`, `completed`, `read_minutes`, `notes`, `last_read_at`, `created_at`, `updated_at`。
2. `english_1000h_drills`：
   - `id`, `user_id`（索引）, `title`, `chinese_draft`, `written_english`, `spoken_english`, `active_text`, `key_phrases_json`, `model_used`, `practice_minutes`, `shadow_count`, `status` (`draft|practicing|completed`), `notes`, `learning_log_id`, `practiced_at`, `created_at`, `updated_at`。

## 后端模块 `server/internal/modules/english1000h/`

- `parser.go`：纯函数 Markdown/HTML 安全转换器（`TransformLessonMarkdown` + HTML 表格转 GFM 表格 + 音标/行内音频/本地图解重写）。
- `store.go`：只读本地仓库扫描与静态资源路径安全校验（`ListCatalog`, `ReadLesson`, `ResolveAsset`）。
- `repository.go`：按 `user_id` 隔离的数据库读写仓储。
- `service.go`：聚合总览指标与里程碑计算、章节阅读打卡、训练卡片 CRUD、AI 改写（`LLMCompleter` 端口）、训练打卡记账（`LearningPort` 端口）及快速收词（`VocabPort` 端口）。
- `handler.go`：挂载 `/api/v1/language/1000h/*` 全套接口，支持 `Range` 流式 MP3/SVG 读取。

## 前端整合 `web/src/english1000hModel.ts` + `web/src/english1000h.tsx`

- 挂载在 [language.tsx](file:///Users/wanghuacheng/work/alcor-learn/web/src/language.tsx) 英语语种 Tab 内，外层由 `<PronunciationProvider code="en">` 包裹，无缝复用 `<PronunciationButton>`。
- 阅读器与工作台分离组件，图音资源通过 `api.english1000hAssetBlob` + `URL.createObjectURL` 安全加载并在组件卸载时回收，录音使用浏览器原生 `MediaRecorder` 本地闭环回放。
