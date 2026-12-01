package ai

import (
	"encoding/json"
	"time"
)

type PlanItem struct {
	Title           string `json:"title"`
	Day             int    `json:"day"`
	DurationMinutes int    `json:"duration_minutes"`
	Done            bool   `json:"done"`
	LearningLogID   uint64 `json:"learning_log_id,omitempty"`
	PointID         uint64 `json:"point_id,omitempty"`
	Action          string `json:"action,omitempty"`
}

type Artifact struct {
	ID                  uint64    `gorm:"primaryKey" json:"id"`
	UserID              uint64    `json:"-"`
	Kind                string    `json:"kind"`
	Title               string    `json:"title"`
	Provider            string    `json:"provider"`
	Model               string    `json:"model"`
	ModelFullName       string    `json:"model_full_name"`
	PromptFocus         string    `json:"prompt_focus"`
	ProfileSnapshotJSON string    `json:"-"`
	ContentMarkdown     string    `json:"content_markdown"`
	PlanItemsJSON       string    `json:"-"`
	PlanSettingsJSON    string    `json:"-"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (Artifact) TableName() string { return "ai_artifacts" }

func (a Artifact) MarshalJSON() ([]byte, error) {
	type plain Artifact
	items := []PlanItem{}
	if a.PlanItemsJSON != "" {
		if err := json.Unmarshal([]byte(a.PlanItemsJSON), &items); err != nil {
			return nil, err
		}
	}
	return json.Marshal(struct {
		plain
		PlanItems    []PlanItem    `json:"plan_items"`
		PlanSettings *PlanSettings `json:"plan_settings,omitempty"`
	}{plain(a), items, a.PlanSettings()})
}

type GenerateInput struct {
	Kind         string   `json:"kind" binding:"required,oneof=personal_report study_plan language_coach custom_analysis"`
	Model        string   `json:"model" binding:"max=192"`
	Focus        string   `json:"focus" binding:"max=512"`
	Days         int      `json:"days" binding:"omitempty,oneof=7 14 30"`
	Goal         string   `json:"goal" binding:"max=512"`
	PointIDs     []uint64 `json:"point_ids" binding:"max=12,dive,min=1"`
	DailyMinutes int      `json:"daily_minutes" binding:"omitempty,min=5,max=240"`
}
