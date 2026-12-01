package migration

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
	"time"
)

type studyLessonV6 struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement"`
	UserID          uint64    `gorm:"not null;index:idx_study_lesson_owner,priority:1"`
	PointID         uint64    `gorm:"not null;index:idx_study_lesson_owner,priority:2"`
	Title           string    `gorm:"size:256;not null"`
	Mode            string    `gorm:"size:32;not null"`
	Model           string    `gorm:"size:192;not null"`
	ContentMarkdown string    `gorm:"type:text;not null"`
	DiagramJSON     string    `gorm:"type:text;not null"`
	SnapshotJSON    string    `gorm:"type:text;not null"`
	CreatedAt       time.Time `gorm:"not null"`
}

func (studyLessonV6) TableName() string { return "study_lessons" }

type studyPracticeV6 struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement"`
	UserID        uint64    `gorm:"not null;index:idx_study_practice_owner,priority:1"`
	PointID       uint64    `gorm:"not null;index:idx_study_practice_owner,priority:2"`
	Title         string    `gorm:"size:256;not null"`
	Difficulty    string    `gorm:"size:32;not null"`
	Model         string    `gorm:"size:192;not null"`
	QuestionsJSON string    `gorm:"type:text;not null"`
	SnapshotJSON  string    `gorm:"type:text;not null"`
	CreatedAt     time.Time `gorm:"not null"`
}

func (studyPracticeV6) TableName() string { return "study_practices" }

type studyAttemptV6 struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`
	UserID         uint64    `gorm:"not null;uniqueIndex:idx_study_submission,priority:1"`
	PracticeID     uint64    `gorm:"not null;uniqueIndex:idx_study_submission,priority:2"`
	IdempotencyKey string    `gorm:"size:64;not null;uniqueIndex:idx_study_submission,priority:3"`
	AnswersJSON    string    `gorm:"type:text;not null"`
	ResultsJSON    string    `gorm:"type:text;not null"`
	Correct        int       `gorm:"not null"`
	ObjectiveCount int       `gorm:"not null"`
	LearningLogID  uint64    `gorm:"not null"`
	CreatedAt      time.Time `gorm:"not null"`
}

func (studyAttemptV6) TableName() string { return "study_attempts" }

type knowledgePointImagesV6 struct {
	ImagesJSON string `gorm:"type:text"`
}

func (knowledgePointImagesV6) TableName() string { return "knowledge_points" }
func m20261201_0006KnowledgeStudy() *gormigrate.Migration {
	return &gormigrate.Migration{ID: "20261201_0006_knowledge_study", Migrate: func(tx *gorm.DB) error {
		for _, model := range []any{&studyLessonV6{}, &studyPracticeV6{}, &studyAttemptV6{}} {
			if err := tx.Migrator().CreateTable(model); err != nil {
				return err
			}
		}
		return tx.Migrator().AddColumn(&knowledgePointImagesV6{}, "ImagesJSON")
	}, Rollback: func(tx *gorm.DB) error {
		if err := tx.Migrator().DropColumn(&knowledgePointImagesV6{}, "ImagesJSON"); err != nil {
			return err
		}
		return tx.Migrator().DropTable(&studyAttemptV6{}, &studyPracticeV6{}, &studyLessonV6{})
	}}
}
