package learning

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// ListFilter narrows log listings. UserID 0 means all users (admin).
type ListFilter struct {
	UserID  uint64
	Type    string
	PointID uint64
	From    *time.Time
	To      *time.Time
	Keyword string
}

// TimeEntry is the minimal projection used for statistics.
type TimeEntry struct {
	StudiedAt       time.Time
	DurationMinutes int
}

// Repository persists learning logs.
type Repository interface {
	Create(ctx context.Context, l *Log) error
	Save(ctx context.Context, l *Log) error
	Delete(ctx context.Context, id uint64) error
	Find(ctx context.Context, id uint64) (*Log, error)
	List(ctx context.Context, f ListFilter, page httpx.PageQuery) ([]Log, int64, error)
	ReplacePoints(ctx context.Context, logID uint64, pointIDs []uint64) error
	PointIDs(ctx context.Context, logIDs []uint64) (map[uint64][]uint64, error)
	TimeEntries(ctx context.Context, userID uint64, from time.Time) ([]TimeEntry, error)
	Totals(ctx context.Context, userID uint64) (logs int64, minutes int64, err error)
}

// ErrLogNotFound is returned for unknown or foreign logs.
var ErrLogNotFound = errs.ErrNotFound.WithMessage("学习记录不存在")

type gormRepository struct{ db *gorm.DB }

// NewRepository returns a GORM-backed Repository.
func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

func (r *gormRepository) Create(ctx context.Context, l *Log) error {
	return r.conn(ctx).Create(l).Error
}

func (r *gormRepository) Save(ctx context.Context, l *Log) error { return r.conn(ctx).Save(l).Error }

func (r *gormRepository) Delete(ctx context.Context, id uint64) error {
	res := r.conn(ctx).Delete(&Log{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrLogNotFound
	}
	return nil
}

func (r *gormRepository) Find(ctx context.Context, id uint64) (*Log, error) {
	var l Log
	if err := r.conn(ctx).First(&l, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLogNotFound
		}
		return nil, err
	}
	return &l, nil
}

func (r *gormRepository) scope(ctx context.Context, f ListFilter) *gorm.DB {
	q := r.conn(ctx).Model(&Log{})
	if f.UserID != 0 {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.PointID != 0 {
		q = q.Where("id IN (?)", r.conn(ctx).Model(&LogPoint{}).Select("log_id").Where("point_id = ?", f.PointID))
	}
	if f.From != nil {
		q = q.Where("studied_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("studied_at < ?", *f.To)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("title LIKE ? OR content LIKE ?", kw, kw)
	}
	return q
}

func (r *gormRepository) List(ctx context.Context, f ListFilter, page httpx.PageQuery) ([]Log, int64, error) {
	var total int64
	if err := r.scope(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []Log
	err := r.scope(ctx, f).Order("studied_at DESC, id DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&logs).Error
	return logs, total, err
}

func (r *gormRepository) ReplacePoints(ctx context.Context, logID uint64, pointIDs []uint64) error {
	db := r.conn(ctx)
	if err := db.Where("log_id = ?", logID).Delete(&LogPoint{}).Error; err != nil {
		return err
	}
	if len(pointIDs) == 0 {
		return nil
	}
	rows := make([]LogPoint, 0, len(pointIDs))
	for _, pid := range pointIDs {
		rows = append(rows, LogPoint{LogID: logID, PointID: pid})
	}
	return db.Create(&rows).Error
}

func (r *gormRepository) PointIDs(ctx context.Context, logIDs []uint64) (map[uint64][]uint64, error) {
	out := map[uint64][]uint64{}
	if len(logIDs) == 0 {
		return out, nil
	}
	var rows []LogPoint
	if err := r.conn(ctx).Where("log_id IN ?", logIDs).Order("point_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.LogID] = append(out[row.LogID], row.PointID)
	}
	return out, nil
}

func (r *gormRepository) TimeEntries(ctx context.Context, userID uint64, from time.Time) ([]TimeEntry, error) {
	var rows []TimeEntry
	err := r.conn(ctx).Model(&Log{}).Select("studied_at, duration_minutes").
		Where("user_id = ? AND studied_at >= ?", userID, from).Order("studied_at ASC").Scan(&rows).Error
	return rows, err
}

func (r *gormRepository) Totals(ctx context.Context, userID uint64) (int64, int64, error) {
	var row struct {
		N       int64
		Minutes int64
	}
	q := r.conn(ctx).Model(&Log{}).Select("COUNT(*) AS n, COALESCE(SUM(duration_minutes), 0) AS minutes")
	if userID != 0 {
		q = q.Where("user_id = ?", userID)
	}
	err := q.Scan(&row).Error
	return row.N, row.Minutes, err
}
