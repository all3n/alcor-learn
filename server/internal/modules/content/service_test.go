package content

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
)

type sourceFixture struct {
	output FetchOutput
	err    error
	calls  atomic.Int32
}

func (s *sourceFixture) Validate(context.Context, json.RawMessage) error { return nil }
func (s *sourceFixture) Fetch(context.Context, FetchInput) (FetchOutput, error) {
	s.calls.Add(1)
	return s.output, s.err
}

func TestSyncDeduplicatesAndRecordsFailure(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	repository := NewRepository(db)
	source := &sourceFixture{output: FetchOutput{NextCursor: "cursor-1", Items: []SourceItem{{ExternalID: "one", Title: "One", URL: "https://example.com/one", ContentType: "article", PublishedAt: time.Now().UTC()}}}}
	service := NewService(repository, database.NewTransactor(db), NewRegistry(nil, map[string]Source{"fixture": source}), time.Second, 2*time.Second)
	channel, err := service.CreateChannel(context.Background(), ChannelInput{Name: "Fixture", Slug: "fixture", Topic: "test", PluginID: "fixture", ScheduleMinutes: 60, Config: json.RawMessage(`{}`), Enabled: true})
	require.NoError(t, err)

	run, err := service.Sync(context.Background(), channel.ID, "manual")
	require.NoError(t, err)
	assert.Equal(t, "succeeded", run.Status)
	assert.Equal(t, 1, run.CreatedCount)
	run, err = service.Sync(context.Background(), channel.ID, "manual")
	require.NoError(t, err)
	assert.Equal(t, 0, run.CreatedCount)
	assert.Equal(t, 1, run.UpdatedCount)
	items, total, err := service.ListItems(context.Background(), ItemQuery{Limit: 20})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, "One", items[0].Title)

	source.err = errors.New("upstream unavailable token=redacted")
	run, err = service.Sync(context.Background(), channel.ID, "manual")
	require.Error(t, err)
	assert.Equal(t, "failed", run.Status)
	runs, err := service.Runs(context.Background(), channel.ID, 10)
	require.NoError(t, err)
	assert.Len(t, runs, 3)
}

func TestSyncLeaseAndRunnerCancellation(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	repository := NewRepository(db)
	source := &sourceFixture{output: FetchOutput{}}
	service := NewService(repository, database.NewTransactor(db), NewRegistry(nil, map[string]Source{"fixture": source}), time.Second, 2*time.Second)
	channel, err := service.CreateChannel(context.Background(), ChannelInput{Name: "Fixture", Slug: "runner", Topic: "test", PluginID: "fixture", ScheduleMinutes: 60, Config: json.RawMessage(`{}`), Enabled: true})
	require.NoError(t, err)
	now := time.Now().UTC()
	acquired, err := repository.AcquireLease(context.Background(), channel.ID, "other", now, now.Add(time.Minute))
	require.NoError(t, err)
	assert.True(t, acquired)
	_, err = service.Sync(context.Background(), channel.ID, "manual")
	assert.Error(t, err)
	require.NoError(t, repository.ReleaseLease(context.Background(), channel.ID, "other"))

	ctx, cancel := context.WithCancel(context.Background())
	runner := NewRunner(repository, service, 5*time.Millisecond, 1, nil)
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	require.Eventually(t, func() bool { return source.calls.Load() > 0 }, time.Second, 10*time.Millisecond)
	cancel()
	require.NoError(t, <-done)
}
