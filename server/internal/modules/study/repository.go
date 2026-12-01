package study

import (
	"context"
	"errors"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func visibleHistory(query *gorm.DB, table string, domains []uint64) *gorm.DB {
	if domains == nil {
		return query
	}
	return query.Where("("+table+".point_id NOT IN (SELECT id FROM knowledge_points) OR "+table+".point_id IN (SELECT id FROM knowledge_points WHERE domain_id IN ?))", domains)
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (repo *Repository) SaveLesson(ctx context.Context, lesson *Lesson) error {
	return database.Conn(ctx, repo.db).Create(lesson).Error
}
func (repo *Repository) Lesson(ctx context.Context, userID, id uint64, domains []uint64) (*Lesson, error) {
	var lesson Lesson
	err := visibleHistory(database.Conn(ctx, repo.db), "study_lessons", domains).Where("user_id = ? AND id = ?", userID, id).First(&lesson).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrNotFound
	}
	return &lesson, err
}
func (repo *Repository) Lessons(ctx context.Context, userID, pointID uint64, page httpx.PageQuery, domains []uint64) ([]Lesson, int64, error) {
	query := visibleHistory(database.Conn(ctx, repo.db).Model(&Lesson{}), "study_lessons", domains).Where("user_id = ?", userID)
	if pointID > 0 {
		query = query.Where("point_id = ?", pointID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := []Lesson{}
	err := query.Order("id DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&items).Error
	return items, total, err
}
