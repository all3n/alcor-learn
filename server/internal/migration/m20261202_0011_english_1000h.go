package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type english1000hLessonProgressV11 struct {
	ID          uint64     `gorm:"primaryKey;autoIncrement"`
	UserID      uint64     `gorm:"not null;index;uniqueIndex:uk_e1000h_lesson_user_path,priority:1"`
	LessonPath  string     `gorm:"size:512;not null;uniqueIndex:uk_e1000h_lesson_user_path,priority:2"`
	Section     string     `gorm:"size:64;not null;default:''"`
	Title       string     `gorm:"size:255;not null;default:''"`
	Completed   bool       `gorm:"not null;default:false"`
	ReadMinutes int        `gorm:"not null;default:0"`
	Notes       string     `gorm:"type:text;not null"`
	LastReadAt  *time.Time `gorm:""`
	CreatedAt   time.Time  `gorm:"not null"`
	UpdatedAt   time.Time  `gorm:"not null"`
}

func (english1000hLessonProgressV11) TableName() string { return "english_1000h_lesson_progress" }

type english1000hDrillV11 struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement"`
	UserID          uint64     `gorm:"not null;index"`
	Title           string     `gorm:"size:160;not null"`
	ChineseDraft    string     `gorm:"type:text;not null"`
	WrittenEnglish  string     `gorm:"type:text;not null"`
	SpokenEnglish   string     `gorm:"type:text;not null"`
	ActiveText      string     `gorm:"type:text;not null"`
	KeyPhrasesJSON  string     `gorm:"type:text;not null"`
	ModelUsed       string     `gorm:"size:128;not null;default:''"`
	PracticeMinutes int        `gorm:"not null;default:0"`
	ShadowCount     int        `gorm:"not null;default:0"`
	Status          string     `gorm:"size:32;not null;default:'draft'"`
	Notes           string     `gorm:"type:text;not null"`
	LearningLogID   uint64     `gorm:"not null;default:0"`
	PracticedAt     *time.Time `gorm:""`
	CreatedAt       time.Time  `gorm:"not null"`
	UpdatedAt       time.Time  `gorm:"not null"`
}

func (english1000hDrillV11) TableName() string { return "english_1000h_drills" }

var english1000hTablesV11 = []any{
	&english1000hLessonProgressV11{},
	&english1000hDrillV11{},
}

func m20261202_0011English1000h() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261202_0011_english_1000h",
		Migrate: func(tx *gorm.DB) error {
			for _, tbl := range english1000hTablesV11 {
				if !tx.Migrator().HasTable(tbl) {
					if err := tx.Migrator().CreateTable(tbl); err != nil {
						return err
					}
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			for i := len(english1000hTablesV11) - 1; i >= 0; i-- {
				if tx.Migrator().HasTable(english1000hTablesV11[i]) {
					if err := tx.Migrator().DropTable(english1000hTablesV11[i]); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}
