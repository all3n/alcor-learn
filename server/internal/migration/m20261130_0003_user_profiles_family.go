package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type userV3 struct {
	ID                 uint64  `gorm:"primaryKey"`
	BirthDate          string  `gorm:"size:16"`
	Age                *int    `gorm:""`
	LearnerStage       string  `gorm:"size:32;default:adult"`
	GradeOrTitle       string  `gorm:"size:64"`
	LearningGoal       string  `gorm:"size:512"`
	FocusDomainIDsJSON string  `gorm:"type:text"`
	FocusTopicsJSON    string  `gorm:"type:text"`
	ManagedByUserID    *uint64 `gorm:"index"`
}

func (userV3) TableName() string { return "users" }

type domainV3 struct {
	ID          uint64  `gorm:"primaryKey"`
	OwnerUserID *uint64 `gorm:"index"`
}

func (domainV3) TableName() string { return "knowledge_domains" }

type userRelationV3 struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`
	ChildUserID    uint64    `gorm:"not null;uniqueIndex:uk_rel_child_guardian,priority:1;index"`
	GuardianUserID uint64    `gorm:"not null;uniqueIndex:uk_rel_child_guardian,priority:2;index"`
	RelationLabel  string    `gorm:"size:32;not null"`
	Permission     string    `gorm:"size:16;not null;default:viewer"`
	CreatedBy      uint64    `gorm:"not null;default:0"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

func (userRelationV3) TableName() string { return "user_relations" }

type userShareLinkV3 struct {
	ID                   uint64     `gorm:"primaryKey;autoIncrement"`
	Token                string     `gorm:"size:64;not null;uniqueIndex"`
	TargetUserID         uint64     `gorm:"not null;index"`
	CreatedByUserID      uint64     `gorm:"not null;index"`
	Permission           string     `gorm:"size:16;not null;default:viewer"`
	DefaultRelationLabel string     `gorm:"size:32"`
	MaxUses              int        `gorm:"not null;default:5"`
	UsedCount            int        `gorm:"not null;default:0"`
	ExpiresAt            time.Time  `gorm:"not null;index"`
	RevokedAt            *time.Time `gorm:"index"`
	CreatedAt            time.Time  `gorm:"not null"`
}

func (userShareLinkV3) TableName() string { return "user_share_links" }

var userColumnsV3 = []struct {
	field string
	sql   string
}{
	{"BirthDate", "birth_date"},
	{"Age", "age"},
	{"LearnerStage", "learner_stage"},
	{"GradeOrTitle", "grade_or_title"},
	{"LearningGoal", "learning_goal"},
	{"FocusDomainIDsJSON", "focus_domain_ids_json"},
	{"FocusTopicsJSON", "focus_topics_json"},
	{"ManagedByUserID", "managed_by_user_id"},
}

func dropColumnSafe(tx *gorm.DB, model any, table, field, col string) error {
	m := tx.Migrator()
	if !m.HasColumn(model, field) {
		return nil
	}
	if tx.Dialector.Name() == "sqlite" {
		for _, idx := range []string{"idx_" + table + "_" + col, "uni_" + table + "_" + col} {
			if m.HasIndex(table, idx) {
				_ = m.DropIndex(table, idx)
			}
		}
		return tx.Exec("ALTER TABLE `" + table + "` DROP COLUMN `" + col + "`").Error
	}
	return m.DropColumn(model, field)
}

func m20261130_0003UserProfilesFamily() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261130_0003_user_profiles_family",
		Migrate: func(tx *gorm.DB) error {
			m := tx.Migrator()
			for _, col := range userColumnsV3 {
				if !m.HasColumn(&userV3{}, col.field) {
					if err := m.AddColumn(&userV3{}, col.field); err != nil {
						return err
					}
				}
			}
			if !m.HasColumn(&domainV3{}, "OwnerUserID") {
				if err := m.AddColumn(&domainV3{}, "OwnerUserID"); err != nil {
					return err
				}
			}
			// Drop global unique index on knowledge_domains.name so different users can create same-named subjects.
			for _, idx := range []string{"idx_knowledge_domains_name", "uni_knowledge_domains_name"} {
				if m.HasIndex("knowledge_domains", idx) {
					_ = m.DropIndex("knowledge_domains", idx)
				}
			}
			if !m.HasTable(&userRelationV3{}) {
				if err := m.CreateTable(&userRelationV3{}); err != nil {
					return err
				}
			}
			if !m.HasTable(&userShareLinkV3{}) {
				if err := m.CreateTable(&userShareLinkV3{}); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			m := tx.Migrator()
			if m.HasTable(&userShareLinkV3{}) {
				if err := m.DropTable(&userShareLinkV3{}); err != nil {
					return err
				}
			}
			if m.HasTable(&userRelationV3{}) {
				if err := m.DropTable(&userRelationV3{}); err != nil {
					return err
				}
			}
			if err := dropColumnSafe(tx, &domainV3{}, "knowledge_domains", "OwnerUserID", "owner_user_id"); err != nil {
				return err
			}
			for i := len(userColumnsV3) - 1; i >= 0; i-- {
				col := userColumnsV3[i]
				if err := dropColumnSafe(tx, &userV3{}, "users", col.field, col.sql); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
