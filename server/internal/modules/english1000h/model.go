// Package english1000h integrates ZuodaoTech/everyone-can-use-english textbooks,
// American English phonetic lessons (with SVG articulators and MP3 audio),
// and the 1000-hour deliberate practice workflow cleanly inside Alcor Learn.
package english1000h

import (
	"encoding/json"
	"strings"
	"time"
)

const (
	VendorRepo    = "ZuodaoTech/everyone-can-use-english"
	VendorRepoURL = "https://github.com/ZuodaoTech/everyone-can-use-english"
	TargetHours   = 1000
)

// LessonProgress persists a learner's completion status, reading minutes, and personal notes per chapter.
type LessonProgress struct {
	ID          uint64     `gorm:"primaryKey"`
	UserID      uint64     `gorm:"index;uniqueIndex:uk_e1000h_lesson_user_path,priority:1"`
	LessonPath  string     `gorm:"uniqueIndex:uk_e1000h_lesson_user_path,priority:2"`
	Section     string     `gorm:""`
	Title       string     `gorm:""`
	Completed   bool       `gorm:""`
	ReadMinutes int        `gorm:""`
	Notes       string     `gorm:""`
	LastReadAt  *time.Time `gorm:""`
	CreatedAt   time.Time  `gorm:""`
	UpdatedAt   time.Time  `gorm:""`
}

// TableName pins the SQL table name.
func (LessonProgress) TableName() string { return "english_1000h_lesson_progress" }

// Drill persists one "say what you want to say" 1000-hour shadowing card.
type Drill struct {
	ID              uint64     `gorm:"primaryKey"`
	UserID          uint64     `gorm:"index"`
	Title           string     `gorm:""`
	ChineseDraft    string     `gorm:""`
	WrittenEnglish  string     `gorm:""`
	SpokenEnglish   string     `gorm:""`
	ActiveText      string     `gorm:""`
	KeyPhrasesJSON  string     `gorm:""`
	ModelUsed       string     `gorm:""`
	PracticeMinutes int        `gorm:""`
	ShadowCount     int        `gorm:""`
	Status          string     `gorm:""` // draft | practicing | completed
	Notes           string     `gorm:""`
	LearningLogID   uint64     `gorm:""`
	PracticedAt     *time.Time `gorm:""`
	CreatedAt       time.Time  `gorm:""`
	UpdatedAt       time.Time  `gorm:""`
}

// TableName pins the SQL table name.
func (Drill) TableName() string { return "english_1000h_drills" }

// KeyPhrase represents an extractable phrase/word inside an AI rewrite or drill card.
type KeyPhrase struct {
	Term     string `json:"term"`
	Phonetic string `json:"phonetic"`
	Meaning  string `json:"meaning"`
	Example  string `json:"example"`
}

// AudioClipDTO describes a playable local pronunciation clip referenced by a lesson.
type AudioClipDTO struct {
	Label     string `json:"label"`
	Accent    string `json:"accent"`
	AssetPath string `json:"asset_path"`
}

// LessonCatalogItemDTO represents a lesson entry in a section with user progress.
type LessonCatalogItemDTO struct {
	Path        string     `json:"path"`
	Section     string     `json:"section"`
	Group       string     `json:"group"`
	Title       string     `json:"title"`
	Order       int        `json:"order"`
	Completed   bool       `json:"completed"`
	ReadMinutes int        `json:"read_minutes"`
	LastReadAt  *time.Time `json:"last_read_at"`
}

// LessonSectionDTO groups ordered lessons under one book/series section.
type LessonSectionDTO struct {
	ID             string                 `json:"id"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description"`
	TotalCount     int                    `json:"total_count"`
	CompletedCount int                    `json:"completed_count"`
	Items          []LessonCatalogItemDTO `json:"items"`
}

// ProgressSummaryDTO summarizes overall 1000-hour progress across reading and shadowing drills.
type ProgressSummaryDTO struct {
	TotalMinutes       int     `json:"total_minutes"`
	TotalHours         float64 `json:"total_hours"`
	TargetHours        int     `json:"target_hours"`
	ProgressPercent    float64 `json:"progress_percent"`
	NextMilestoneHours int     `json:"next_milestone_hours"`
	CompletedLessons   int     `json:"completed_lessons"`
	TotalLessons       int     `json:"total_lessons"`
	CompletedDrills    int     `json:"completed_drills"`
	TotalDrills        int     `json:"total_drills"`
	StreakDays         int     `json:"streak_days"`
}

// OverviewDTO combines repository availability, progress metrics, and full lesson catalog.
type OverviewDTO struct {
	Repo       string             `json:"repo"`
	RepoURL    string             `json:"repo_url"`
	Installed  bool               `json:"installed"`
	VendorHint string             `json:"vendor_hint"`
	Summary    ProgressSummaryDTO `json:"summary"`
	Sections   []LessonSectionDTO `json:"sections"`
}

// LessonDetailDTO contains sanitized Markdown, extracted audio/image references, and saved notes.
type LessonDetailDTO struct {
	Path            string         `json:"path"`
	Section         string         `json:"section"`
	Group           string         `json:"group"`
	Title           string         `json:"title"`
	ContentMarkdown string         `json:"content_markdown"`
	Audios          []AudioClipDTO `json:"audios"`
	Images          []string       `json:"images"`
	Completed       bool           `json:"completed"`
	ReadMinutes     int            `json:"read_minutes"`
	Notes           string         `json:"notes"`
	LastReadAt      *time.Time     `json:"last_read_at"`
}

// LessonProgressInput updates lesson completion, reading time, and notes.
type LessonProgressInput struct {
	LessonPath    string  `json:"lesson_path" binding:"required,max=512"`
	Completed     *bool   `json:"completed"`
	AddMinutes    int     `json:"add_minutes" binding:"min=0,max=600"`
	Notes         *string `json:"notes" binding:"omitempty,max=16384"`
	LogToLearning bool    `json:"log_to_learning"`
}

// DrillDTO is the API representation of a 1000-hour practice card.
type DrillDTO struct {
	ID              uint64      `json:"id"`
	UserID          uint64      `json:"user_id"`
	Title           string      `json:"title"`
	ChineseDraft    string      `json:"chinese_draft"`
	WrittenEnglish  string      `json:"written_english"`
	SpokenEnglish   string      `json:"spoken_english"`
	ActiveText      string      `json:"active_text"`
	KeyPhrases      []KeyPhrase `json:"key_phrases"`
	ModelUsed       string      `json:"model_used"`
	PracticeMinutes int         `json:"practice_minutes"`
	ShadowCount     int         `json:"shadow_count"`
	Status          string      `json:"status"`
	Notes           string      `json:"notes"`
	LearningLogID   uint64      `json:"learning_log_id"`
	PracticedAt     *time.Time  `json:"practiced_at"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// DrillInput creates or updates a 1000-hour practice card.
type DrillInput struct {
	Title          string      `json:"title" binding:"max=160"`
	ChineseDraft   string      `json:"chinese_draft" binding:"max=4096"`
	WrittenEnglish string      `json:"written_english" binding:"max=8192"`
	SpokenEnglish  string      `json:"spoken_english" binding:"max=8192"`
	ActiveText     string      `json:"active_text" binding:"max=8192"`
	KeyPhrases     []KeyPhrase `json:"key_phrases" binding:"max=20"`
	ModelUsed      string      `json:"model_used" binding:"max=128"`
	Status         string      `json:"status" binding:"omitempty,oneof=draft practicing completed"`
	Notes          string      `json:"notes" binding:"max=8192"`
}

// RewriteInput requests AI conversion of Chinese thoughts into written and natural spoken English.
type RewriteInput struct {
	ChineseDraft string `json:"chinese_draft" binding:"required,min=4,max=2000"`
	Model        string `json:"model" binding:"max=192"`
	Topic        string `json:"topic" binding:"max=128"`
}

// RewriteResultDTO holds the AI-generated written/spoken variants and extractable phrases.
type RewriteResultDTO struct {
	Model          string      `json:"model"`
	WrittenEnglish string      `json:"written_english"`
	SpokenEnglish  string      `json:"spoken_english"`
	KeyPhrases     []KeyPhrase `json:"key_phrases"`
}

// CheckinInput records one practice/shadowing session on a drill card.
type CheckinInput struct {
	DurationMinutes int    `json:"duration_minutes" binding:"required,min=1,max=600"`
	ShadowCount     int    `json:"shadow_count" binding:"min=0,max=500"`
	MarkCompleted   bool   `json:"mark_completed"`
	Summary         string `json:"summary" binding:"max=2048"`
}

// QuickAddVocabInput saves an English word/phrase into the learner's English vocabulary bank.
type QuickAddVocabInput struct {
	Term     string   `json:"term" binding:"required,max=128"`
	Meaning  string   `json:"meaning" binding:"required,max=512"`
	Phonetic string   `json:"phonetic" binding:"max=128"`
	Example  string   `json:"example" binding:"max=1024"`
	BookID   *uint64  `json:"book_id"`
	Tags     []string `json:"tags" binding:"max=12"`
}

func parseKeyPhrases(raw string) []KeyPhrase {
	if strings.TrimSpace(raw) == "" {
		return []KeyPhrase{}
	}
	var out []KeyPhrase
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []KeyPhrase{}
	}
	return out
}

func encodeKeyPhrases(items []KeyPhrase) string {
	if len(items) == 0 {
		return "[]"
	}
	cleaned := make([]KeyPhrase, 0, len(items))
	for _, p := range items {
		t := strings.TrimSpace(p.Term)
		if t == "" {
			continue
		}
		cleaned = append(cleaned, KeyPhrase{
			Term:     t,
			Phonetic: strings.TrimSpace(p.Phonetic),
			Meaning:  strings.TrimSpace(p.Meaning),
			Example:  strings.TrimSpace(p.Example),
		})
	}
	b, err := json.Marshal(cleaned)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func toDrillDTO(d Drill) DrillDTO {
	status := d.Status
	if status == "" {
		status = "draft"
	}
	return DrillDTO{
		ID:              d.ID,
		UserID:          d.UserID,
		Title:           d.Title,
		ChineseDraft:    d.ChineseDraft,
		WrittenEnglish:  d.WrittenEnglish,
		SpokenEnglish:   d.SpokenEnglish,
		ActiveText:      d.ActiveText,
		KeyPhrases:      parseKeyPhrases(d.KeyPhrasesJSON),
		ModelUsed:       d.ModelUsed,
		PracticeMinutes: d.PracticeMinutes,
		ShadowCount:     d.ShadowCount,
		Status:          status,
		Notes:           d.Notes,
		LearningLogID:   d.LearningLogID,
		PracticedAt:     d.PracticedAt,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}
