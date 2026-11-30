package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

type ChannelInput struct {
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	Topic           string          `json:"topic"`
	PluginID        string          `json:"plugin_id"`
	ScheduleMinutes int             `json:"schedule_minutes"`
	Config          json.RawMessage `json:"config"`
	Enabled         bool            `json:"enabled"`
}

type ItemQuery struct {
	ChannelID                             uint64
	Topic, ContentType, Language, Keyword string
	Offset, Limit                         int
}

type Service interface {
	CreateChannel(context.Context, ChannelInput) (Channel, error)
	UpdateChannel(context.Context, uint64, ChannelInput) (Channel, error)
	DeleteChannel(context.Context, uint64) error
	GetChannel(context.Context, uint64) (Channel, error)
	ListChannels(context.Context, bool) ([]Channel, error)
	GetItem(context.Context, uint64) (Item, error)
	ListItems(context.Context, ItemQuery) ([]Item, int64, error)
	Sync(context.Context, uint64, string) (SyncRun, error)
	Runs(context.Context, uint64, int) ([]SyncRun, error)
}

type service struct {
	repo    Repository
	tx      database.Transactor
	sources *Registry
	now     func() time.Time
	timeout time.Duration
	lease   time.Duration
}

func NewService(repo Repository, tx database.Transactor, sources *Registry, timeout, lease time.Duration) Service {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if lease <= timeout {
		lease = timeout + 30*time.Second
	}
	return &service{repo: repo, tx: tx, sources: sources, now: time.Now, timeout: timeout, lease: lease}
}

func (s *service) CreateChannel(ctx context.Context, input ChannelInput) (Channel, error) {
	if err := s.validateInput(ctx, input); err != nil {
		return Channel{}, err
	}
	now := s.now().UTC()
	channel := Channel{Name: strings.TrimSpace(input.Name), Slug: strings.TrimSpace(input.Slug), Topic: strings.TrimSpace(input.Topic), PluginID: input.PluginID, CapabilityVersion: SourceV1, Enabled: input.Enabled, ScheduleMinutes: input.ScheduleMinutes, ConfigJSON: string(input.Config), NextSyncAt: &now}
	if !input.Enabled {
		channel.NextSyncAt = nil
	}
	if err := s.repo.CreateChannel(ctx, &channel); err != nil {
		return Channel{}, err
	}
	return channel, nil
}

func (s *service) UpdateChannel(ctx context.Context, id uint64, input ChannelInput) (Channel, error) {
	if err := s.validateInput(ctx, input); err != nil {
		return Channel{}, err
	}
	channel, err := s.repo.GetChannel(ctx, id)
	if err != nil {
		return Channel{}, err
	}
	wasEnabled := channel.Enabled
	channel.Name, channel.Slug, channel.Topic, channel.PluginID = strings.TrimSpace(input.Name), strings.TrimSpace(input.Slug), strings.TrimSpace(input.Topic), input.PluginID
	channel.CapabilityVersion, channel.Enabled, channel.ScheduleMinutes, channel.ConfigJSON = SourceV1, input.Enabled, input.ScheduleMinutes, string(input.Config)
	if input.Enabled && !wasEnabled {
		now := s.now().UTC()
		channel.NextSyncAt = &now
	}
	if !input.Enabled {
		channel.NextSyncAt = nil
	}
	if err := s.repo.SaveChannel(ctx, &channel); err != nil {
		return Channel{}, err
	}
	return channel, nil
}

func (s *service) validateInput(ctx context.Context, input ChannelInput) error {
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Slug) == "" || strings.TrimSpace(input.Topic) == "" {
		return errs.ErrValidation.WithMessage("渠道名称、标识和主题不能为空")
	}
	if input.ScheduleMinutes < 15 || input.ScheduleMinutes > 1440 {
		return errs.ErrValidation.WithMessage("同步周期必须在 15 到 1440 分钟之间")
	}
	if len(input.Config) == 0 || !json.Valid(input.Config) {
		return errs.ErrValidation.WithMessage("渠道配置必须是有效 JSON")
	}
	source, err := s.sources.Source(input.PluginID)
	if err != nil {
		return errs.ErrValidation.WithMessage("来源插件不可用").Wrap(err)
	}
	if err := source.Validate(ctx, input.Config); err != nil {
		return errs.ErrValidation.WithMessage("来源配置无效").Wrap(err)
	}
	return nil
}

func (s *service) DeleteChannel(ctx context.Context, id uint64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error { return s.repo.DeleteChannel(ctx, id) })
}
func (s *service) GetChannel(ctx context.Context, id uint64) (Channel, error) {
	return s.repo.GetChannel(ctx, id)
}
func (s *service) ListChannels(ctx context.Context, enabledOnly bool) ([]Channel, error) {
	return s.repo.ListChannels(ctx, enabledOnly)
}
func (s *service) GetItem(ctx context.Context, id uint64) (Item, error) {
	return s.repo.GetItem(ctx, id)
}
func (s *service) ListItems(ctx context.Context, query ItemQuery) ([]Item, int64, error) {
	return s.repo.ListItems(ctx, ItemFilter{ChannelID: query.ChannelID, Topic: query.Topic, ContentType: query.ContentType, Language: query.Language, Keyword: strings.TrimSpace(query.Keyword)}, query.Offset, query.Limit)
}
func (s *service) Runs(ctx context.Context, channelID uint64, limit int) ([]SyncRun, error) {
	return s.repo.ListRuns(ctx, channelID, limit)
}

func (s *service) Sync(ctx context.Context, channelID uint64, trigger string) (run SyncRun, resultErr error) {
	channel, err := s.repo.GetChannel(ctx, channelID)
	if err != nil {
		return SyncRun{}, err
	}
	now := s.now().UTC()
	owner := fmt.Sprintf("sync-%d-%d", channelID, now.UnixNano())
	acquired, err := s.repo.AcquireLease(ctx, channelID, owner, now, now.Add(s.lease))
	if err != nil {
		return SyncRun{}, err
	}
	if !acquired {
		return SyncRun{}, errs.ErrConflict.WithMessage("渠道正在同步")
	}
	defer func() { _ = s.repo.ReleaseLease(context.Background(), channelID, owner) }()
	run = SyncRun{ChannelID: channelID, Trigger: trigger, Status: "running", StartedAt: now}
	if err := s.repo.CreateRun(ctx, &run); err != nil {
		return SyncRun{}, err
	}
	finishFailure := func(syncErr error) (SyncRun, error) {
		finished := s.now().UTC()
		run.Status, run.FinishedAt, run.ErrorCode, run.ErrorMessage = "failed", &finished, "source_error", truncate(syncErr.Error(), 1024)
		_ = s.repo.SaveRun(context.Background(), &run)
		channel.NextSyncAt = ptrTime(finished.Add(time.Duration(channel.ScheduleMinutes) * time.Minute))
		channel.LeaseOwner, channel.LeaseUntil = "", nil
		_ = s.repo.SaveChannel(context.Background(), &channel)
		return run, syncErr
	}
	source, err := s.sources.Source(channel.PluginID)
	if err != nil {
		return finishFailure(err)
	}
	syncCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	output, err := source.Fetch(syncCtx, FetchInput{Config: json.RawMessage(channel.ConfigJSON), Cursor: channel.Cursor, Limit: 200})
	if err != nil {
		return finishFailure(err)
	}
	run.FetchedCount = len(output.Items)
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		fetchedAt := s.now().UTC()
		for _, sourceItem := range output.Items {
			if sourceItem.Title == "" || sourceItem.URL == "" {
				continue
			}
			item := Item{ChannelID: channel.ID, ExternalID: StableExternalID(sourceItem), ContentHash: ContentHash(sourceItem), Title: sourceItem.Title, Summary: sourceItem.Summary, URL: sourceItem.URL, AudioURL: sourceItem.AudioURL, ImageURL: sourceItem.ImageURL, ContentType: sourceItem.ContentType, Language: sourceItem.Language, Authors: sourceItem.Authors, Tags: sourceItem.Tags, PublishedAt: sourceItem.PublishedAt, FetchedAt: fetchedAt}
			created, err := s.repo.UpsertItem(ctx, &item)
			if err != nil {
				return err
			}
			if created {
				run.CreatedCount++
			} else {
				run.UpdatedCount++
			}
		}
		finished := s.now().UTC()
		run.Status, run.FinishedAt = "succeeded", &finished
		channel.Cursor, channel.LastSyncedAt, channel.NextSyncAt, channel.LeaseOwner, channel.LeaseUntil = output.NextCursor, &finished, ptrTime(finished.Add(time.Duration(channel.ScheduleMinutes)*time.Minute)), "", nil
		if err := s.repo.SaveChannel(ctx, &channel); err != nil {
			return err
		}
		return s.repo.SaveRun(ctx, &run)
	})
	if err != nil {
		return finishFailure(err)
	}
	return run, nil
}

func ptrTime(value time.Time) *time.Time { return &value }
func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

type Runner struct {
	repo        Repository
	service     Service
	interval    time.Duration
	concurrency int
	logger      func(string, ...any)
	wg          sync.WaitGroup
}

func NewRunner(repo Repository, service Service, interval time.Duration, concurrency int, logger func(string, ...any)) *Runner {
	if interval <= 0 {
		interval = time.Minute
	}
	if concurrency <= 0 {
		concurrency = 2
	}
	if logger == nil {
		logger = func(string, ...any) {}
	}
	return &Runner{repo: repo, service: service, interval: interval, concurrency: concurrency, logger: logger}
}

func (r *Runner) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		if err := r.scan(ctx); err != nil && !errors.Is(err, context.Canceled) {
			r.logger("content scan failed", "error", err)
		}
		select {
		case <-ctx.Done():
			r.wg.Wait()
			return nil
		case <-ticker.C:
		}
	}
}

func (r *Runner) scan(ctx context.Context) error {
	channels, err := r.repo.DueChannels(ctx, time.Now().UTC(), r.concurrency*2)
	if err != nil {
		return err
	}
	semaphore := make(chan struct{}, r.concurrency)
	for _, channel := range channels {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case semaphore <- struct{}{}:
		}
		r.wg.Add(1)
		go func(id uint64) {
			defer r.wg.Done()
			defer func() { <-semaphore }()
			if _, err := r.service.Sync(ctx, id, "schedule"); err != nil {
				r.logger("content sync failed", "channel_id", id, "error", err)
			}
		}(channel.ID)
	}
	return nil
}
