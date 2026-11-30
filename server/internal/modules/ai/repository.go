package ai

import (
	"context"
	"errors"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Save(ctx context.Context, artifact *Artifact) error {
	return database.Conn(ctx, r.db).Save(artifact).Error
}
func (r *Repository) Get(ctx context.Context, userID, id uint64) (*Artifact, error) {
	var artifact Artifact
	err := database.Conn(ctx, r.db).Where("user_id = ? AND id = ?", userID, id).First(&artifact).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrNotFound
	}
	return &artifact, err
}
func (r *Repository) List(ctx context.Context, userID uint64, kind string, page httpx.PageQuery) ([]Artifact, int64, error) {
	query := database.Conn(ctx, r.db).Model(&Artifact{}).Where("user_id = ?", userID)
	if kind != "" {
		query = query.Where("kind = ?", kind)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := []Artifact{}
	err := query.Order("id DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&items).Error
	return items, total, err
}
func (r *Repository) Delete(ctx context.Context, userID, id uint64) error {
	result := database.Conn(ctx, r.db).Where("user_id = ? AND id = ?", userID, id).Delete(&Artifact{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}
