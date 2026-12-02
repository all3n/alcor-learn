package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type textbookV10 struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement"`
	UserID         uint64     `gorm:"not null;index;uniqueIndex:uk_textbooks_user_source,priority:1"`
	SourceType     string     `gorm:"size:32;not null;default:'chinatextbook'"`
	SourceRepo     string     `gorm:"size:128;not null;default:'';uniqueIndex:uk_textbooks_user_source,priority:2"`
	SourcePath     string     `gorm:"size:512;not null;uniqueIndex:uk_textbooks_user_source,priority:3"`
	PartPathsJSON  string     `gorm:"type:text;not null"`
	Title          string     `gorm:"size:255;not null"`
	Stage          string     `gorm:"size:64;not null;index"`
	Subject        string     `gorm:"size:64;not null;index"`
	Edition        string     `gorm:"size:128;not null;default:''"`
	Grade          string     `gorm:"size:64;not null;default:''"`
	LocalPath      string     `gorm:"size:512;not null;default:''"`
	FileSizeBytes  int64      `gorm:"not null;default:0"`
	PartCount      int        `gorm:"not null;default:1"`
	CurrentPage    int        `gorm:"not null;default:1"`
	TotalPages     int        `gorm:"not null;default:0"`
	Notes          string     `gorm:"type:text;not null"`
	Tags           string     `gorm:"size:512;not null;default:''"`
	LinkedDomainID *uint64    `gorm:"index"`
	LastReadAt     *time.Time `gorm:""`
	CreatedAt      time.Time  `gorm:"not null"`
	UpdatedAt      time.Time  `gorm:"not null"`
}

func (textbookV10) TableName() string { return "textbooks" }

func m20261202_0010ChinaTextbooks() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261202_0010_china_textbooks",
		Migrate: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&textbookV10{}) {
				if err := tx.Migrator().CreateTable(&textbookV10{}); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if tx.Migrator().HasTable(&textbookV10{}) {
				if err := tx.Migrator().DropTable(&textbookV10{}); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
