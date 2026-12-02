package textbook

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Repository persists learner textbook shelf rows.
type Repository interface {
	List(ctx context.Context, userID uint64, filter ShelfFilter) ([]Textbook, int64, error)
	ListAllByUser(ctx context.Context, userID uint64) ([]Textbook, error)
	GetByID(ctx context.Context, userID, id uint64) (*Textbook, error)
	GetBySource(ctx context.Context, userID uint64, repo, sourcePath string) (*Textbook, error)
	Create(ctx context.Context, book *Textbook) error
	Save(ctx context.Context, book *Textbook) error
	Delete(ctx context.Context, userID, id uint64) error
	CountByLocalPath(ctx context.Context, localPath string) (int64, error)
}

type repository struct{ db *gorm.DB }

// NewRepository constructs a GORM repository for textbooks.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) List(ctx context.Context, userID uint64, filter ShelfFilter) ([]Textbook, int64, error) {
	q := r.db.WithContext(ctx).Model(&Textbook{}).Where("user_id = ?", userID)
	if v := strings.TrimSpace(filter.Stage); v != "" {
		q = q.Where("stage = ?", v)
	}
	if v := strings.TrimSpace(filter.Subject); v != "" {
		q = q.Where("subject = ?", v)
	}
	if v := strings.TrimSpace(filter.SourceType); v != "" {
		q = q.Where("source_type = ?", v)
	}
	if v := strings.TrimSpace(filter.Keyword); v != "" {
		like := "%" + v + "%"
		q = q.Where("(title LIKE ? OR edition LIKE ? OR grade LIKE ? OR tags LIKE ? OR subject LIKE ?)", like, like, like, like, like)
	}
	if filter.CachedOnly {
		q = q.Where("local_path <> ''")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	pq := httpx.PageQuery{Page: filter.Page, PageSize: filter.PageSize}
	var rows []Textbook
	if err := q.Order("COALESCE(last_read_at, updated_at) DESC, id DESC").
		Offset(pq.Offset()).Limit(pq.Limit()).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *repository) ListAllByUser(ctx context.Context, userID uint64) ([]Textbook, error) {
	var rows []Textbook
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *repository) GetByID(ctx context.Context, userID, id uint64) (*Textbook, error) {
	var row Textbook
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrBookNotFound
	}
	return &row, err
}

func (r *repository) GetBySource(ctx context.Context, userID uint64, repo, sourcePath string) (*Textbook, error) {
	var row Textbook
	err := r.db.WithContext(ctx).Where("user_id = ? AND source_repo = ? AND source_path = ?", userID, repo, sourcePath).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *repository) Create(ctx context.Context, book *Textbook) error {
	return r.db.WithContext(ctx).Create(book).Error
}

func (r *repository) Save(ctx context.Context, book *Textbook) error {
	return r.db.WithContext(ctx).Save(book).Error
}

func (r *repository) Delete(ctx context.Context, userID, id uint64) error {
	res := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&Textbook{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrNotFound.WithMessage("未找到指定教材")
	}
	return nil
}

func (r *repository) CountByLocalPath(ctx context.Context, localPath string) (int64, error) {
	if strings.TrimSpace(localPath) == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Model(&Textbook{}).Where("local_path = ?", localPath).Count(&count).Error
	return count, err
}
