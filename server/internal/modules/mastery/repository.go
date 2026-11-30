package mastery

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Repository persists assessments and mastery projections.
type Repository interface {
	CreateAssessment(ctx context.Context, a *Assessment) error
	ListAssessments(ctx context.Context, userID, pointID uint64, page httpx.PageQuery) ([]Assessment, int64, error)
	CountAssessments(ctx context.Context) (int64, error)
	FindMastery(ctx context.Context, userID, pointID uint64) (*Mastery, error)
	SaveMastery(ctx context.Context, m *Mastery) error
	ListMasteries(ctx context.Context, userID uint64) ([]Mastery, error)
}

// ErrMasteryNotFound means the user never assessed the point.
var ErrMasteryNotFound = errs.ErrNotFound.WithMessage("尚未评估该知识点")

type gormRepository struct{ db *gorm.DB }

// NewRepository returns a GORM-backed Repository.
func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

func (r *gormRepository) CreateAssessment(ctx context.Context, a *Assessment) error {
	return r.conn(ctx).Create(a).Error
}

func (r *gormRepository) ListAssessments(ctx context.Context, userID, pointID uint64, page httpx.PageQuery) ([]Assessment, int64, error) {
	scope := func() *gorm.DB {
		q := r.conn(ctx).Model(&Assessment{}).Where("user_id = ?", userID)
		if pointID != 0 {
			q = q.Where("point_id = ?", pointID)
		}
		return q
	}
	var total int64
	if err := scope().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var out []Assessment
	err := scope().Order("assessed_at DESC, id DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&out).Error
	return out, total, err
}

func (r *gormRepository) CountAssessments(ctx context.Context) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&Assessment{}).Count(&n).Error
	return n, err
}

func (r *gormRepository) FindMastery(ctx context.Context, userID, pointID uint64) (*Mastery, error) {
	var m Mastery
	err := r.conn(ctx).Where("user_id = ? AND point_id = ?", userID, pointID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMasteryNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *gormRepository) SaveMastery(ctx context.Context, m *Mastery) error {
	return r.conn(ctx).Save(m).Error
}

func (r *gormRepository) ListMasteries(ctx context.Context, userID uint64) ([]Mastery, error) {
	var out []Mastery
	err := r.conn(ctx).Where("user_id = ?", userID).Order("point_id ASC").Find(&out).Error
	return out, err
}
