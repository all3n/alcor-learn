// Package learning records a user's study sessions (学习记录) and derives
// time-based statistics from them.
package learning

import (
	"context"
	"time"
)

// Log types.
const (
	TypeReading  = "reading"
	TypeVideo    = "video"
	TypeCourse   = "course"
	TypePractice = "practice"
	TypeProject  = "project"
	TypeOther    = "other"
)

// Log is one study session.
type Log struct {
	ID              uint64 `gorm:"primaryKey"`
	UserID          uint64
	Title           string
	Type            string
	DurationMinutes int
	StudiedAt       time.Time
	Content         string
	ResourceURL     string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TableName pins the table name.
func (Log) TableName() string { return "learning_logs" }

// LogPoint links a log to the knowledge points it covered.
type LogPoint struct {
	LogID   uint64 `gorm:"primaryKey;autoIncrement:false"`
	PointID uint64 `gorm:"primaryKey;autoIncrement:false"`
}

// TableName pins the table name.
func (LogPoint) TableName() string { return "learning_log_points" }

// LogDTO is the API view of a Log.
type LogDTO struct {
	ID              uint64    `json:"id"`
	UserID          uint64    `json:"user_id"`
	Title           string    `json:"title"`
	Type            string    `json:"type"`
	DurationMinutes int       `json:"duration_minutes"`
	StudiedAt       time.Time `json:"studied_at"`
	Content         string    `json:"content"`
	ResourceURL     string    `json:"resource_url"`
	PointIDs        []uint64  `json:"point_ids"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func toDTO(l Log, pointIDs []uint64) LogDTO {
	if pointIDs == nil {
		pointIDs = []uint64{}
	}
	return LogDTO{
		ID: l.ID, UserID: l.UserID, Title: l.Title, Type: l.Type, DurationMinutes: l.DurationMinutes,
		StudiedAt: l.StudiedAt, Content: l.Content, ResourceURL: l.ResourceURL, PointIDs: pointIDs,
		CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt,
	}
}

// PointValidator is the port used to validate point references.
// Implemented by knowledge.Service.
type PointValidator interface {
	EnsurePointsExist(ctx context.Context, ids []uint64) error
}

// DailyMinutes is one heatmap cell.
type DailyMinutes struct {
	Date    string `json:"date"` // YYYY-MM-DD in server local time
	Minutes int    `json:"minutes"`
	Count   int    `json:"count"`
}

// Summary aggregates a user's study history.
type Summary struct {
	TotalLogs     int64 `json:"total_logs"`
	TotalMinutes  int64 `json:"total_minutes"`
	StreakDays    int   `json:"streak_days"`
	ActiveDays30d int   `json:"active_days_30d"`
	Minutes7d     int   `json:"minutes_7d"`
}
