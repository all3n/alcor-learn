package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type aiArtifactV5 struct {
	ID                  uint64    `gorm:"primaryKey;autoIncrement"`
	UserID              uint64    `gorm:"not null;index:idx_ai_user_kind,priority:1"`
	Kind                string    `gorm:"size:32;not null;index:idx_ai_user_kind,priority:2"`
	Title               string    `gorm:"size:256;not null"`
	Provider            string    `gorm:"size:64;not null"`
	Model               string    `gorm:"size:128;not null"`
	ModelFullName       string    `gorm:"size:192;not null"`
	PromptFocus         string    `gorm:"size:512"`
	ProfileSnapshotJSON string    `gorm:"type:text;not null"`
	ContentMarkdown     string    `gorm:"type:text;not null"`
	PlanItemsJSON       string    `gorm:"type:text;not null"`
	CreatedAt           time.Time `gorm:"not null"`
	UpdatedAt           time.Time `gorm:"not null"`
}

func (aiArtifactV5) TableName() string { return "ai_artifacts" }

func m20261130_0005AIArtifacts() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261130_0005_ai_artifacts",
		Migrate: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&aiArtifactV5{}) {
				if err := tx.Migrator().CreateTable(&aiArtifactV5{}); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if tx.Migrator().HasTable(&aiArtifactV5{}) {
				if err := tx.Migrator().DropTable(&aiArtifactV5{}); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
