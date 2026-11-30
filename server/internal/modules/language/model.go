// Package language manages multilingual learning profiles (e.g. English, Russian),
// vocabulary banks with spaced-repetition reviews, grammar topic mastery,
// and 6-dimension language proficiency metrics.
package language

import (
	"math"
	"time"
)

// Vocabulary mastery statuses.
const (
	StatusNew      = "new"
	StatusLearning = "learning"
	StatusFamiliar = "familiar"
	StatusMastered = "mastered"
)

// Review outcomes.
const (
	OutcomeKnown  = "known"
	OutcomeFuzzy  = "fuzzy"
	OutcomeForgot = "forgot"
)

// Profile represents a user's learning profile for one target language (e.g. "en", "ru").
type Profile struct {
	ID               uint64 `gorm:"primaryKey"`
	UserID           uint64
	LanguageCode     string
	LanguageName     string
	CurrentLevel     string
	TargetLevel      string
	BaseVocabSize    int
	TargetVocabSize  int
	ListeningScore   float64
	SpeakingScore    float64
	ReadingScore     float64
	WritingScore     float64
	ImmersionMinutes int
	Notes            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// TableName pins the table name.
func (Profile) TableName() string { return "language_profiles" }

// VocabItem is one word or phrase in a user's language vocabulary bank.
type VocabItem struct {
	ID             uint64 `gorm:"primaryKey"`
	UserID         uint64
	LanguageCode   string
	Term           string
	Phonetic       string
	PartOfSpeech   string
	Meaning        string
	Example        string
	Topic          string
	Status         string
	Proficiency    float64
	ReviewCount    int
	LastReviewedAt *time.Time
	NextReviewAt   *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TableName pins the table name.
func (VocabItem) TableName() string { return "language_vocab_items" }

// GrammarTopic is one grammar structure or rule tracked for a language.
type GrammarTopic struct {
	ID              uint64 `gorm:"primaryKey"`
	UserID          uint64
	LanguageCode    string
	Category        string
	Title           string
	Summary         string
	ExampleNote     string
	Difficulty      int
	MasteryScore    float64
	ReviewCount     int
	LastPracticedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TableName pins the table name.
func (GrammarTopic) TableName() string { return "language_grammar_topics" }

// ProfileDTO is the API representation of a language profile.
type ProfileDTO struct {
	ID               uint64    `json:"id"`
	UserID           uint64    `json:"user_id"`
	LanguageCode     string    `json:"language_code"`
	LanguageName     string    `json:"language_name"`
	CurrentLevel     string    `json:"current_level"`
	TargetLevel      string    `json:"target_level"`
	BaseVocabSize    int       `json:"base_vocab_size"`
	TargetVocabSize  int       `json:"target_vocab_size"`
	ListeningScore   float64   `json:"listening_score"`
	SpeakingScore    float64   `json:"speaking_score"`
	ReadingScore     float64   `json:"reading_score"`
	WritingScore     float64   `json:"writing_score"`
	ImmersionMinutes int       `json:"immersion_minutes"`
	Notes            string    `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// VocabItemDTO is the API representation of a vocabulary entry.
type VocabItemDTO struct {
	ID             uint64     `json:"id"`
	LanguageCode   string     `json:"language_code"`
	Term           string     `json:"term"`
	Phonetic       string     `json:"phonetic"`
	PartOfSpeech   string     `json:"part_of_speech"`
	Meaning        string     `json:"meaning"`
	Example        string     `json:"example"`
	Topic          string     `json:"topic"`
	Status         string     `json:"status"`
	Proficiency    float64    `json:"proficiency"`
	ReviewCount    int        `json:"review_count"`
	Due            bool       `json:"due"`
	LastReviewedAt *time.Time `json:"last_reviewed_at"`
	NextReviewAt   *time.Time `json:"next_review_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// GrammarTopicDTO is the API representation of a grammar topic.
type GrammarTopicDTO struct {
	ID              uint64     `json:"id"`
	LanguageCode    string     `json:"language_code"`
	Category        string     `json:"category"`
	Title           string     `json:"title"`
	Summary         string     `json:"summary"`
	ExampleNote     string     `json:"example_note"`
	Difficulty      int        `json:"difficulty"`
	MasteryScore    float64    `json:"mastery_score"`
	ReviewCount     int        `json:"review_count"`
	LastPracticedAt *time.Time `json:"last_practiced_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// MetricsDTO aggregates quantitative indicators for a language.
type MetricsDTO struct {
	TrackedVocabTotal  int     `json:"tracked_vocab_total"`
	NewVocabCount      int     `json:"new_vocab_count"`
	LearningVocabCount int     `json:"learning_vocab_count"`
	FamiliarVocabCount int     `json:"familiar_vocab_count"`
	MasteredVocabCount int     `json:"mastered_vocab_count"`
	DueVocabCount      int     `json:"due_vocab_count"`
	EffectiveVocabSize int     `json:"effective_vocab_size"` // BaseVocabSize + MasteredVocabCount
	VocabProgressPct   float64 `json:"vocab_progress_pct"`   // EffectiveVocabSize / TargetVocabSize * 100
	GrammarTotal       int     `json:"grammar_total"`
	GrammarMastered    int     `json:"grammar_mastered"` // MasteryScore >= 80
	AvgGrammarScore    float64 `json:"avg_grammar_score"`
	OverallProficiency float64 `json:"overall_proficiency"` // 6-dimension composite index (0-100)
}

// LanguageSummaryDTO combines a language profile with its calculated metrics.
type LanguageSummaryDTO struct {
	Profile ProfileDTO `json:"profile"`
	Metrics MetricsDTO `json:"metrics"`
}

// ToProfileDTO maps a Profile.
func ToProfileDTO(p Profile) ProfileDTO {
	return ProfileDTO{
		ID: p.ID, UserID: p.UserID, LanguageCode: p.LanguageCode, LanguageName: p.LanguageName,
		CurrentLevel: p.CurrentLevel, TargetLevel: p.TargetLevel,
		BaseVocabSize: p.BaseVocabSize, TargetVocabSize: p.TargetVocabSize,
		ListeningScore: p.ListeningScore, SpeakingScore: p.SpeakingScore,
		ReadingScore: p.ReadingScore, WritingScore: p.WritingScore,
		ImmersionMinutes: p.ImmersionMinutes, Notes: p.Notes,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

// ToVocabDTO maps a VocabItem.
func ToVocabDTO(v VocabItem, now time.Time) VocabItemDTO {
	due := v.Status != StatusMastered && (v.NextReviewAt == nil || !now.Before(*v.NextReviewAt))
	if v.NextReviewAt != nil && !now.Before(*v.NextReviewAt) {
		due = true
	}
	return VocabItemDTO{
		ID: v.ID, LanguageCode: v.LanguageCode, Term: v.Term, Phonetic: v.Phonetic,
		PartOfSpeech: v.PartOfSpeech, Meaning: v.Meaning, Example: v.Example, Topic: v.Topic,
		Status: v.Status, Proficiency: round1(v.Proficiency), ReviewCount: v.ReviewCount,
		Due: due, LastReviewedAt: v.LastReviewedAt, NextReviewAt: v.NextReviewAt,
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

// ToGrammarDTO maps a GrammarTopic.
func ToGrammarDTO(g GrammarTopic) GrammarTopicDTO {
	return GrammarTopicDTO{
		ID: g.ID, LanguageCode: g.LanguageCode, Category: g.Category, Title: g.Title,
		Summary: g.Summary, ExampleNote: g.ExampleNote, Difficulty: g.Difficulty,
		MasteryScore: round1(g.MasteryScore), ReviewCount: g.ReviewCount,
		LastPracticedAt: g.LastPracticedAt, CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt,
	}
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
