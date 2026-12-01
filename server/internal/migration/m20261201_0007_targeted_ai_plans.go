package migration

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type aiPlanV7 struct {
	PlanSettingsJSON string `gorm:"type:text"`
}

func (aiPlanV7) TableName() string { return "ai_artifacts" }

func m20261201_0007TargetedAIPlans() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261201_0007_targeted_ai_plans",
		Migrate: func(tx *gorm.DB) error {
			return tx.Migrator().AddColumn(&aiPlanV7{}, "PlanSettingsJSON")
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropColumn(&aiPlanV7{}, "PlanSettingsJSON")
		},
	}
}
