package english1000h

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

var (
	ErrDrillNotFound = errs.ErrNotFound.WithMessage("未找到指定 1000 小时训练卡")
)

// Repository persists lesson progress and 1000-hour drills scoped by user_id.
type Repository interface {
	ListProgress(ctx context.Context, userID uint64) ([]LessonProgress, error)
	GetProgress(ctx context.Context, userID uint64, lessonPath string) (*LessonProgress, error)
	SaveProgress(ctx context.Context, row *LessonProgress) error

	ListDrills(ctx context.Context, userID uint64) ([]Drill, error)
	GetDrill(ctx context.Context, userID, id uint64) (*Drill, error)
	CreateDrill(ctx context.Context, row *Drill) error
	SaveDrill(ctx context.Context, row *Drill) error
	DeleteDrill(ctx context.Context, userID, id uint64) error
}

type repository struct{ db *gorm.DB }

// NewRepository constructs a GORM repository for english1000h.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) ListProgress(ctx context.Context, userID uint64) ([]LessonProgress, error) {
	var rows []LessonProgress
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetProgress(ctx context.Context, userID uint64, lessonPath string) (*LessonProgress, error) {
	var row LessonProgress
	err := r.db.WithContext(ctx).Where("user_id = ? AND lesson_path = ?", userID, lessonPath).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *repository) SaveProgress(ctx context.Context, row *LessonProgress) error {
	if row.ID == 0 {
		return r.db.WithContext(ctx).Create(row).Error
	}
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *repository) ListDrills(ctx context.Context, userID uint64) ([]Drill, error) {
	var rows []Drill
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("COALESCE(practiced_at, updated_at) DESC, id DESC").Find(&rows).Error
	return rows, err
}

func (r *repository) GetDrill(ctx context.Context, userID, id uint64) (*Drill, error) {
	var row Drill
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDrillNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *repository) CreateDrill(ctx context.Context, row *Drill) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *repository) SaveDrill(ctx context.Context, row *Drill) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *repository) DeleteDrill(ctx context.Context, userID, id uint64) error {
	res := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&Drill{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrDrillNotFound
	}
	return nil
}
