package migration_test

import (
	"context"
	"testing"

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
