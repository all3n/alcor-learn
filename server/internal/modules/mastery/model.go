package mastery

import (
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/proficiency"
)

// Assessment is one immutable evaluation event.
type Assessment struct {
	ID         uint64 `gorm:"primaryKey"`
	UserID     uint64
	PointID    uint64
	Source     string
	Score      float64
	Note       string
	AssessedAt time.Time
	CreatedAt  time.Time
}

// TableName pins the table name.
func (Assessment) TableName() string { return "mastery_assessments" }

// Mastery is the current state for a (user, point) pair; it is a
// projection of the assessment history and can be rebuilt from it.
type Mastery struct {
	ID             uint64 `gorm:"primaryKey"`
	UserID         uint64
	PointID        uint64
	Score          float64
	Stability      float64
	ReviewCount    int
	LastAssessedAt time.Time
	NextReviewAt   time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TableName pins the table name.
func (Mastery) TableName() string { return "user_masteries" }

func (m Mastery) state() State {
	return State{Score: m.Score, Stability: m.Stability, ReviewCount: m.ReviewCount, LastAssessedAt: m.LastAssessedAt}
}

// AssessmentDTO is the API view of an Assessment.
type AssessmentDTO struct {
	ID         uint64    `json:"id"`
	PointID    uint64    `json:"point_id"`
	Source     string    `json:"source"`
	Score      float64   `json:"score"`
	Note       string    `json:"note"`
	AssessedAt time.Time `json:"assessed_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func toAssessmentDTO(a Assessment) AssessmentDTO {
	return AssessmentDTO{ID: a.ID, PointID: a.PointID, Source: a.Source, Score: a.Score, Note: a.Note,
		AssessedAt: a.AssessedAt, CreatedAt: a.CreatedAt}
}

// DTO is the API view of a mastery state evaluated at a point in time.
type DTO struct {
	PointID        uint64            `json:"point_id"`
	Score          float64           `json:"score"`
	EffectiveScore float64           `json:"effective_score"`
	Retention      float64           `json:"retention"`
	Level          proficiency.Level `json:"level"`
	StabilityDays  float64           `json:"stability_days"`
	ReviewCount    int               `json:"review_count"`
	LastAssessedAt time.Time         `json:"last_assessed_at"`
	NextReviewAt   time.Time         `json:"next_review_at"`
	Due            bool              `json:"due"`
}

// View evaluates m at now.
func View(m Mastery, now time.Time) DTO {
	st := m.state()
	eff := Effective(st, now)
	return DTO{
		PointID: m.PointID, Score: m.Score, EffectiveScore: eff,
		Retention: round2(Retention(st, now)), Level: proficiency.Of(eff, true),
		StabilityDays: m.Stability, ReviewCount: m.ReviewCount,
		LastAssessedAt: m.LastAssessedAt, NextReviewAt: m.NextReviewAt,
		Due: !now.Before(m.NextReviewAt),
	}
}
