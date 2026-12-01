package migration

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
	"time"
)

type speechPreferenceV8 struct {
	ID           uint64  `gorm:"primaryKey"`
	UserID       uint64  `gorm:"not null;uniqueIndex:idx_speech_user_language,priority:1"`
	LanguageCode string  `gorm:"size:16;not null;uniqueIndex:idx_speech_user_language,priority:2"`
	Provider     string  `gorm:"size:64;not null"`
	Locale       string  `gorm:"size:32;not null"`
	Voice        string  `gorm:"size:192;not null"`
	Rate         float64 `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (speechPreferenceV8) TableName() string { return "language_speech_preferences" }
func m20261201_0008LanguageSpeech() *gormigrate.Migration {
	return &gormigrate.Migration{ID: "20261201_0008_language_speech", Migrate: func(tx *gorm.DB) error { return tx.Migrator().CreateTable(&speechPreferenceV8{}) }, Rollback: func(tx *gorm.DB) error { return tx.Migrator().DropTable(&speechPreferenceV8{}) }}
}
