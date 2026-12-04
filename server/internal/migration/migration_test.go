package migration_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
)

func TestUpDownRoundTrip(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	m := migration.New(db)

	require.NoError(t, m.Up())
	for _, tbl := range []string{"users", "knowledge_points", "knowledge_relations", "learning_logs", "user_masteries", "plugin_installations", "plugin_versions", "content_channels", "content_items", "content_sync_runs", "user_relations", "user_share_links", "language_profiles", "language_vocab_items", "language_grammar_topics", "ai_artifacts"} {
		assert.True(t, db.Migrator().HasTable(tbl), tbl)
	}
	st, err := m.Status(context.Background())
	require.NoError(t, err)
	for _, s := range st {
		assert.True(t, s.Applied, s.ID)
	}

	require.NoError(t, m.Up(), "up must be idempotent")
	assert.True(t, db.Migrator().HasTable("study_lessons"))
	assert.True(t, db.Migrator().HasTable("study_practices"))
	assert.True(t, db.Migrator().HasTable("study_attempts"))
	assert.True(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
	assert.True(t, db.Migrator().HasColumn("ai_artifacts", "plan_settings_json"))
	assert.True(t, db.Migrator().HasTable("language_speech_preferences"))
	assert.True(t, db.Migrator().HasTable("language_vocab_books"))
	assert.True(t, db.Migrator().HasTable("language_vocab_book_items"))
	assert.True(t, db.Migrator().HasTable("language_vocab_item_tags"))
	assert.True(t, db.Migrator().HasTable("textbooks"))
	assert.True(t, db.Migrator().HasTable("english_1000h_lesson_progress"))
	assert.True(t, db.Migrator().HasTable("english_1000h_drills"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("english_1000h_lesson_progress"))
	assert.False(t, db.Migrator().HasTable("english_1000h_drills"))
	assert.True(t, db.Migrator().HasTable("textbooks"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("textbooks"))
	assert.True(t, db.Migrator().HasTable("language_vocab_books"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("language_vocab_books"))
	assert.False(t, db.Migrator().HasTable("language_vocab_book_items"))
	assert.False(t, db.Migrator().HasTable("language_vocab_item_tags"))
	assert.True(t, db.Migrator().HasTable("language_speech_preferences"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("language_speech_preferences"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasColumn("ai_artifacts", "plan_settings_json"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("study_lessons"))
	assert.False(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
	require.NoError(t, m.Up())
	require.NoError(t, m.DownTo("20261130_0005_ai_artifacts"))

	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("ai_artifacts"))
	assert.True(t, db.Migrator().HasTable("language_profiles"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("language_profiles"))
	assert.True(t, db.Migrator().HasTable("user_relations"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("user_relations"))
	assert.True(t, db.Migrator().HasTable("plugin_installations"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("plugin_installations"))
	assert.True(t, db.Migrator().HasTable("users"))
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("users"))
}

func TestStudyUpgradePreservesExistingKnowledge(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	m := migration.New(db)
	require.NoError(t, m.UpTo("20261130_0005_ai_artifacts"))
	now := time.Now()
	require.NoError(t, db.Exec("INSERT INTO knowledge_domains (id, name, description, color, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)", 99, "原有领域", "已有数据", "#123456", 0, now, now).Error)
	require.NoError(t, db.Exec("INSERT INTO knowledge_points (id, domain_id, name, summary, content, difficulty, tags, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", 99, 99, "原有知识", "摘要", "保留原有正文", 1, "基础", 1, now, now).Error)
	for range 2 {
		require.NoError(t, m.Up())
		var content string
		require.NoError(t, db.Table("knowledge_points").Where("id = ?", 99).Select("content").Scan(&content).Error)
		require.Equal(t, "保留原有正文", content)
		require.True(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
		require.NoError(t, m.DownTo("20261130_0005_ai_artifacts"))
		require.False(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
	}
	require.NoError(t, m.Up())
}

func TestPlanSettingsUpgradePreservesOldPlans(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	m := migration.New(db)
	require.NoError(t, m.UpTo("20261201_0006_knowledge_study"))
	now := time.Now()
	require.NoError(t, db.Table("ai_artifacts").Create(map[string]any{"id": 99, "user_id": 42, "kind": "study_plan", "title": "原有计划", "provider": "fixture", "model": "model", "model_full_name": "fixture/model", "profile_snapshot_json": "{}", "content_markdown": "保留正文", "plan_items_json": `[{"title":"旧任务","day":1,"duration_minutes":20,"done":true}]`, "created_at": now, "updated_at": now}).Error)
	for range 2 {
		require.NoError(t, m.Up())
		require.True(t, db.Migrator().HasColumn("ai_artifacts", "plan_settings_json"))
		require.NoError(t, db.Table("ai_artifacts").Where("id = ?", 99).Update("plan_settings_json", `{"goal":"测试"}`).Error)
		require.NoError(t, m.DownTo("20261201_0006_knowledge_study"))
		var row struct{ Title, ContentMarkdown, PlanItemsJSON string }
		require.NoError(t, db.Table("ai_artifacts").Where("id = ?", 99).Scan(&row).Error)
		require.Equal(t, "原有计划", row.Title)
		require.Equal(t, "保留正文", row.ContentMarkdown)
		require.Contains(t, row.PlanItemsJSON, `"done":true`)
	}
	require.NoError(t, m.Up())
}

func TestSpeechMigrationKeepsLanguageData(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	m := migration.New(db)
	require.NoError(t, m.UpTo("20261201_0007_targeted_ai_plans"))
	for range 2 {
		require.NoError(t, m.Up())
		require.True(t, db.Migrator().HasTable("language_speech_preferences"))
		require.NoError(t, m.DownTo("20261201_0007_targeted_ai_plans"))
		require.True(t, db.Migrator().HasTable("language_profiles"))
		require.True(t, db.Migrator().HasTable("language_vocab_items"))
		require.False(t, db.Migrator().HasTable("language_speech_preferences"))
	}
	require.NoError(t, m.Up())
}

func TestVocabBooksMigrationKeepsLanguageData(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	m := migration.New(db)
	require.NoError(t, m.UpTo("20261201_0008_language_speech"))
	now := time.Now()
	require.NoError(t, db.Table("language_vocab_items").Create(map[string]any{
		"id": 77, "user_id": 42, "language_code": "en", "term": "resilient", "meaning": "有韧性的",
		"topic": "架构", "status": "mastered", "proficiency": 90, "review_count": 3,
		"created_at": now, "updated_at": now,
	}).Error)
	for range 2 {
		require.NoError(t, m.Up())
		require.True(t, db.Migrator().HasTable("language_vocab_books"))
		require.True(t, db.Migrator().HasTable("language_vocab_book_items"))
		require.True(t, db.Migrator().HasTable("language_vocab_item_tags"))
		require.NoError(t, m.DownTo("20261201_0008_language_speech"))
		require.False(t, db.Migrator().HasTable("language_vocab_books"))
		require.False(t, db.Migrator().HasTable("language_vocab_book_items"))
		require.False(t, db.Migrator().HasTable("language_vocab_item_tags"))
		var term string
		require.NoError(t, db.Table("language_vocab_items").Where("id = ?", 77).Select("term").Scan(&term).Error)
		require.Equal(t, "resilient", term)
	}
	require.NoError(t, m.Up())
}

func TestChinaTextbooksMigration(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	m := migration.New(db)
	require.NoError(t, m.UpTo("20261201_0009_vocab_books_and_tags"))
	now := time.Now()
	for range 2 {
		require.NoError(t, m.Up())
		require.True(t, db.Migrator().HasTable("textbooks"))
		require.NoError(t, db.Table("textbooks").Create(map[string]any{
			"id": 1, "user_id": 7, "source_type": "chinatextbook", "source_repo": "TapXWorld/ChinaTextbook",
			"source_path": "小学/数学/人教版/一年级上册.pdf", "part_paths_json": `["小学/数学/人教版/一年级上册.pdf"]`,
			"title": "一年级上册", "stage": "小学", "subject": "数学", "edition": "人教版", "grade": "一年级上册",
			"local_path":      "TapXWorld/ChinaTextbook/pdfs/小学/数学/人教版/一年级上册.pdf",
			"file_size_bytes": 1024, "part_count": 1, "current_page": 1, "total_pages": 120,
			"notes": "", "tags": "小学,数学", "created_at": now, "updated_at": now,
		}).Error)
		require.NoError(t, m.DownTo("20261201_0009_vocab_books_and_tags"))
		require.False(t, db.Migrator().HasTable("textbooks"))
		require.True(t, db.Migrator().HasTable("language_vocab_books"))
	}
	require.NoError(t, m.Up())
	require.True(t, db.Migrator().HasTable("textbooks"))
}

func TestEnglish1000hMigration(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	m := migration.New(db)
	require.NoError(t, m.UpTo("20261202_0010_china_textbooks"))
	now := time.Now()
	for range 2 {
		require.NoError(t, m.Up())
		require.True(t, db.Migrator().HasTable("english_1000h_lesson_progress"))
		require.True(t, db.Migrator().HasTable("english_1000h_drills"))
		require.NoError(t, db.Table("english_1000h_lesson_progress").Create(map[string]any{
			"id": 1, "user_id": 9, "lesson_path": "1000-hours/sounds-of-american-english/0-intro.md",
			"section": "sounds", "title": "语音塑造", "completed": true, "read_minutes": 15,
			"notes": "重读 schwa", "last_read_at": now, "created_at": now, "updated_at": now,
		}).Error)
		require.NoError(t, db.Table("english_1000h_drills").Create(map[string]any{
			"id": 1, "user_id": 9, "title": "早间口语打卡", "chinese_draft": "我想练习工作汇报。",
			"written_english": "I want to practice project updates.", "spoken_english": "I'm working on my standup updates.",
			"active_text": "I'm working on my standup updates.", "key_phrases_json": "[]",
			"model_used": "stub/model", "practice_minutes": 20, "shadow_count": 3, "status": "practicing",
			"notes": "", "learning_log_id": 0, "practiced_at": now, "created_at": now, "updated_at": now,
		}).Error)
		require.NoError(t, m.Down())
		require.False(t, db.Migrator().HasTable("english_1000h_lesson_progress"))
		require.False(t, db.Migrator().HasTable("english_1000h_drills"))
		require.True(t, db.Migrator().HasTable("textbooks"))
	}
	require.NoError(t, m.Up())
	require.True(t, db.Migrator().HasTable("english_1000h_lesson_progress"))
	require.True(t, db.Migrator().HasTable("english_1000h_drills"))
}
