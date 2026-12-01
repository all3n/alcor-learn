package speech

import (
	"context"
	"errors"

	"github.com/all3n/alcor-learn/server/internal/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db} }
func (repo *Repository) Get(ctx context.Context, userID uint64, code string) (*Preference, error) {
	var preference Preference
	err := database.Conn(ctx, repo.db).Where("user_id = ? AND language_code = ?", userID, code).First(&preference).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &preference, err
}
func (repo *Repository) Save(ctx context.Context, preference *Preference) error {
	return database.Conn(ctx, repo.db).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "language_code"}}, DoUpdates: clause.AssignmentColumns([]string{"provider", "locale", "voice", "rate", "updated_at"})}).Create(preference).Error
}
