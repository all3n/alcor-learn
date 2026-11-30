package content

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/all3n/alcor-learn/server/internal/database"
)

type Repository interface {
	CreateChannel(context.Context, *Channel) error
	SaveChannel(context.Context, *Channel) error
	GetChannel(context.Context, uint64) (Channel, error)
	ListChannels(context.Context, bool) ([]Channel, error)
	DeleteChannel(context.Context, uint64) error
	UpsertItem(context.Context, *Item) (bool, error)
	GetItem(context.Context, uint64) (Item, error)
	ListItems(context.Context, ItemFilter, int, int) ([]Item, int64, error)
	CreateRun(context.Context, *SyncRun) error
	SaveRun(context.Context, *SyncRun) error
	ListRuns(context.Context, uint64, int) ([]SyncRun, error)
}

type ItemFilter struct {
	ChannelID                             uint64
	Topic, ContentType, Language, Keyword string
}
type gormRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository                  { return &gormRepository{db: db} }
func (r *gormRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

func (r *gormRepository) CreateChannel(ctx context.Context, value *Channel) error {
	return r.conn(ctx).Create(value).Error
}
func (r *gormRepository) SaveChannel(ctx context.Context, value *Channel) error {
	return r.conn(ctx).Save(value).Error
}
func (r *gormRepository) GetChannel(ctx context.Context, id uint64) (Channel, error) {
	var value Channel
	err := r.conn(ctx).First(&value, id).Error
	return value, err
}
func (r *gormRepository) ListChannels(ctx context.Context, enabledOnly bool) ([]Channel, error) {
	var values []Channel
	query := r.conn(ctx)
	if enabledOnly {
		query = query.Where("enabled = ?", true)
	}
	err := query.Order("name ASC").Find(&values).Error
	return values, err
}
func (r *gormRepository) DeleteChannel(ctx context.Context, id uint64) error {
	return r.conn(ctx).Delete(&Channel{}, id).Error
}

func (r *gormRepository) UpsertItem(ctx context.Context, value *Item) (bool, error) {
	value.AuthorsJSON = marshalStrings(value.Authors)
	value.TagsJSON = marshalStrings(value.Tags)
	var existing Item
	err := r.conn(ctx).Where("channel_id = ? AND external_id = ?", value.ChannelID, value.ExternalID).First(&existing).Error
	if err == nil {
		value.ID, value.CreatedAt = existing.ID, existing.CreatedAt
		return false, r.conn(ctx).Save(value).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	return true, r.conn(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "channel_id"}, {Name: "external_id"}}, DoUpdates: clause.AssignmentColumns([]string{"content_hash", "title", "summary", "url", "audio_url", "image_url", "content_type", "language", "authors_json", "tags_json", "published_at", "fetched_at", "updated_at"})}).Create(value).Error
}
func (r *gormRepository) GetItem(ctx context.Context, id uint64) (Item, error) {
	var value Item
	err := r.conn(ctx).First(&value, id).Error
	hydrateItem(&value)
	return value, err
}
func (r *gormRepository) ListItems(ctx context.Context, filter ItemFilter, offset, limit int) ([]Item, int64, error) {
	query := r.conn(ctx).Model(&Item{}).Joins("JOIN content_channels ON content_channels.id = content_items.channel_id")
	if filter.ChannelID != 0 {
		query = query.Where("content_items.channel_id = ?", filter.ChannelID)
	}
	if filter.Topic != "" {
		query = query.Where("content_channels.topic = ?", filter.Topic)
	}
	if filter.ContentType != "" {
		query = query.Where("content_items.content_type = ?", filter.ContentType)
	}
	if filter.Language != "" {
		query = query.Where("content_items.language = ?", filter.Language)
	}
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		query = query.Where("content_items.title LIKE ? OR content_items.summary LIKE ?", like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	var values []Item
	err := query.Select("content_items.*").Order("content_items.published_at DESC, content_items.id DESC").Offset(offset).Limit(limit).Find(&values).Error
	for index := range values {
		hydrateItem(&values[index])
	}
	return values, total, err
}
func (r *gormRepository) CreateRun(ctx context.Context, value *SyncRun) error {
	return r.conn(ctx).Create(value).Error
}
func (r *gormRepository) SaveRun(ctx context.Context, value *SyncRun) error {
	return r.conn(ctx).Save(value).Error
}
func (r *gormRepository) ListRuns(ctx context.Context, channelID uint64, limit int) ([]SyncRun, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var values []SyncRun
	query := r.conn(ctx)
	if channelID != 0 {
		query = query.Where("channel_id = ?", channelID)
	}
	err := query.Order("started_at DESC, id DESC").Limit(limit).Find(&values).Error
	return values, err
}

func marshalStrings(values []string) string { raw, _ := json.Marshal(values); return string(raw) }
func hydrateItem(value *Item) {
	_ = json.Unmarshal([]byte(value.AuthorsJSON), &value.Authors)
	_ = json.Unmarshal([]byte(value.TagsJSON), &value.Tags)
}

type LeaseRepository interface {
	AcquireDue(context.Context, string, time.Time, time.Time, int) ([]Channel, error)
}
