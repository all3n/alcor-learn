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
	require.NoError(t, m.Down())
	assert.False(t, db.Migrator().HasTable("study_lessons"))
	assert.False(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
	require.NoError(t, m.Up())
	require.NoError(t, m.Down())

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
	require.NoError(t, m.Up())
	require.NoError(t, m.Down())
	now := time.Now()
	require.NoError(t, db.Exec("INSERT INTO knowledge_domains (id, name, description, color, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)", 99, "原有领域", "已有数据", "#123456", 0, now, now).Error)
	require.NoError(t, db.Exec("INSERT INTO knowledge_points (id, domain_id, name, summary, content, difficulty, tags, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", 99, 99, "原有知识", "摘要", "保留原有正文", 1, "基础", 1, now, now).Error)
	for range 2 {
		require.NoError(t, m.Up())
		var content string
		require.NoError(t, db.Table("knowledge_points").Where("id = ?", 99).Select("content").Scan(&content).Error)
		require.Equal(t, "保留原有正文", content)
		require.True(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
		require.NoError(t, m.Down())
		require.False(t, db.Migrator().HasColumn("knowledge_points", "images_json"))
	}
	require.NoError(t, m.Up())
}
