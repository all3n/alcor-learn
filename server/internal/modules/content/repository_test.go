package content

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

func TestRepositoryUpsertsAndFiltersItems(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	repository := NewRepository(db)
	ctx := context.Background()
	channel := &Channel{Name: "Papers", Slug: "papers", Topic: "algorithm", PluginID: BuiltinArxiv, CapabilityVersion: SourceV1, Enabled: true, ScheduleMinutes: 60, ConfigJSON: `{}`}
	require.NoError(t, repository.CreateChannel(ctx, channel))
	item := &Item{ChannelID: channel.ID, ExternalID: "paper-1", ContentHash: "a", Title: "First", URL: "https://example.com/1", ContentType: "paper", Language: "en", Authors: []string{"Alice"}, Tags: []string{"cs.LG"}, PublishedAt: time.Now().UTC(), FetchedAt: time.Now().UTC()}
	created, err := repository.UpsertItem(ctx, item)
	require.NoError(t, err)
	assert.True(t, created)
	item.Title, item.ContentHash = "Updated", "b"
	created, err = repository.UpsertItem(ctx, item)
	require.NoError(t, err)
	assert.False(t, created)
	items, total, err := repository.ListItems(ctx, ItemFilter{Topic: "algorithm", Keyword: "Updated"}, 0, 20)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, []string{"Alice"}, items[0].Authors)
}
