package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Snapshot structs for the initial schema. Do NOT import module models here.

type initUser struct {
	ID           uint64 `gorm:"primaryKey;autoIncrement"`
	Username     string `gorm:"size:64;not null;uniqueIndex"`
	Email        string `gorm:"size:128;index"`
	DisplayName  string `gorm:"size:64"`
	PasswordHash string `gorm:"size:255;not null"`
	Role         string `gorm:"size:16;not null;default:learner;index"`
	Status       string `gorm:"size:16;not null;default:active"`
	Bio          string `gorm:"size:512"`
	AvatarURL    string `gorm:"size:255"`
	LastLoginAt  *time.Time
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

func (initUser) TableName() string { return "users" }

type initDomain struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	Name        string    `gorm:"size:64;not null;uniqueIndex"`
	Description string    `gorm:"size:512"`
	Color       string    `gorm:"size:16"`
	SortOrder   int       `gorm:"not null;default:0"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

func (initDomain) TableName() string { return "knowledge_domains" }

type initPoint struct {
	ID         uint64     `gorm:"primaryKey;autoIncrement"`
	DomainID   uint64     `gorm:"not null;uniqueIndex:uk_point_domain_name,priority:1"`
	Domain     initDomain `gorm:"foreignKey:DomainID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	ParentID   *uint64    `gorm:"index"`
	Parent     *initPoint `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	Name       string     `gorm:"size:128;not null;uniqueIndex:uk_point_domain_name,priority:2"`
	Summary    string     `gorm:"size:512"`
	Content    string     `gorm:"type:text"`
	Difficulty int        `gorm:"not null;default:1"`
	Tags       string     `gorm:"size:255"`
	CreatedBy  uint64     `gorm:"not null;default:0"`
	CreatedAt  time.Time  `gorm:"not null"`
	UpdatedAt  time.Time  `gorm:"not null"`
}

func (initPoint) TableName() string { return "knowledge_points" }

type initRelation struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	SourceID  uint64    `gorm:"not null;uniqueIndex:uk_relation,priority:1"`
	Source    initPoint `gorm:"foreignKey:SourceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	TargetID  uint64    `gorm:"not null;index;uniqueIndex:uk_relation,priority:2"`
	Target    initPoint `gorm:"foreignKey:TargetID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Type      string    `gorm:"size:16;not null;uniqueIndex:uk_relation,priority:3"`
	CreatedAt time.Time `gorm:"not null"`
}

func (initRelation) TableName() string { return "knowledge_relations" }

type initLearningLog struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement"`
	UserID          uint64    `gorm:"not null;index:idx_log_user_time,priority:1"`
	User            initUser  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Title           string    `gorm:"size:128;not null"`
	Type            string    `gorm:"size:16;not null"`
	DurationMinutes int       `gorm:"not null;default:0"`
	StudiedAt       time.Time `gorm:"not null;index:idx_log_user_time,priority:2"`
	Content         string    `gorm:"type:text"`
	ResourceURL     string    `gorm:"size:512"`
	CreatedAt       time.Time `gorm:"not null"`
	UpdatedAt       time.Time `gorm:"not null"`
}

func (initLearningLog) TableName() string { return "learning_logs" }

type initLearningLogPoint struct {
	LogID   uint64          `gorm:"primaryKey;autoIncrement:false"`
	Log     initLearningLog `gorm:"foreignKey:LogID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	PointID uint64          `gorm:"primaryKey;autoIncrement:false;index"`
	Point   initPoint       `gorm:"foreignKey:PointID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (initLearningLogPoint) TableName() string { return "learning_log_points" }

type initAssessment struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement"`
	UserID     uint64    `gorm:"not null;index:idx_assess_user_point,priority:1"`
	User       initUser  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	PointID    uint64    `gorm:"not null;index:idx_assess_user_point,priority:2"`
	Point      initPoint `gorm:"foreignKey:PointID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Source     string    `gorm:"size:16;not null"`
	Score      float64   `gorm:"not null"`
	Note       string    `gorm:"size:512"`
	AssessedAt time.Time `gorm:"not null"`
	CreatedAt  time.Time `gorm:"not null"`
}

func (initAssessment) TableName() string { return "mastery_assessments" }

type initMastery struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`
	UserID         uint64    `gorm:"not null;uniqueIndex:uk_mastery_user_point,priority:1"`
	User           initUser  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	PointID        uint64    `gorm:"not null;index;uniqueIndex:uk_mastery_user_point,priority:2"`
	Point          initPoint `gorm:"foreignKey:PointID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Score          float64   `gorm:"not null;default:0"`
	Stability      float64   `gorm:"not null;default:0"`
	ReviewCount    int       `gorm:"not null;default:0"`
	LastAssessedAt time.Time `gorm:"not null"`
	NextReviewAt   time.Time `gorm:"not null;index"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

func (initMastery) TableName() string { return "user_masteries" }

// initTables is ordered so that referenced tables come first.
var initTables = []any{
	&initUser{}, &initDomain{}, &initPoint{}, &initRelation{},
	&initLearningLog{}, &initLearningLogPoint{}, &initAssessment{}, &initMastery{},
}

func m20261130_0001Init() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261130_0001_init",
		Migrate: func(tx *gorm.DB) error {
			for _, t := range initTables {
				if err := tx.Migrator().CreateTable(t); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			for i := len(initTables) - 1; i >= 0; i-- {
				if err := tx.Migrator().DropTable(initTables[i]); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
