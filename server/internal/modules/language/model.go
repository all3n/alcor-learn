// Package language manages multilingual learning profiles (e.g. English, Russian),
// vocabulary banks with spaced-repetition reviews, wordbooks, custom tags,
// grammar topic mastery, and 6-dimension language proficiency metrics.
package language

import (
	"encoding/json"
	"math"
	"strings"
	"time"
	"unicode/utf8"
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
	OutcomeKnown    = "known"
	OutcomeFuzzy    = "fuzzy"
	OutcomeForgot   = "forgot"
	OutcomeMastered = "mastered"
)

// Wordbook source types.
const (
	BookSourceBuiltin = "builtin"
	BookSourceGitHub  = "github"
	BookSourceVendor  = "vendor"
	BookSourceFile    = "file"
	BookSourceCustom  = "custom"
)

// Study session modes.
const (
	StudyModeDueAndNew = "due_and_new"
	StudyModeDueOnly   = "due_only"
	StudyModeNewOnly   = "new_only"
	StudyModeAll       = "all"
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

// VocabBook is a user-owned or catalog-subscribed wordbook for a target language.
type VocabBook struct {
	ID           uint64 `gorm:"primaryKey"`
	UserID       uint64
	LanguageCode string
	Name         string
	Description  string
	SourceType   string
	CatalogCode  string
	CoverColor   string
	DailyGoal    int
	TagsJSON     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TableName pins the table name.
func (VocabBook) TableName() string { return "language_vocab_books" }

// VocabBookItem links a VocabBook and a VocabItem (many-to-many).
type VocabBookItem struct {
	ID        uint64 `gorm:"primaryKey"`
	UserID    uint64
	BookID    uint64
	VocabID   uint64
	SortOrder int
	CreatedAt time.Time
}

// TableName pins the table name.
func (VocabBookItem) TableName() string { return "language_vocab_book_items" }

// VocabItemTag attaches a normalized custom tag to a VocabItem.
type VocabItemTag struct {
	ID           uint64 `gorm:"primaryKey"`
	UserID       uint64
	LanguageCode string
	VocabID      uint64
	Tag          string
	CreatedAt    time.Time
}

// TableName pins the table name.
func (VocabItemTag) TableName() string { return "language_vocab_item_tags" }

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

// VocabBookBriefDTO is a compact wordbook badge attached to a vocabulary item.
type VocabBookBriefDTO struct {
	ID         uint64 `json:"id"`
	Name       string `json:"name"`
	CoverColor string `json:"cover_color"`
}

// VocabItemDTO is the API representation of a vocabulary entry.
type VocabItemDTO struct {
	ID             uint64              `json:"id"`
	LanguageCode   string              `json:"language_code"`
	Term           string              `json:"term"`
	Phonetic       string              `json:"phonetic"`
	PartOfSpeech   string              `json:"part_of_speech"`
	Meaning        string              `json:"meaning"`
	Example        string              `json:"example"`
	Topic          string              `json:"topic"`
	Tags           []string            `json:"tags"`
	Books          []VocabBookBriefDTO `json:"books"`
	Status         string              `json:"status"`
	Proficiency    float64             `json:"proficiency"`
	ReviewCount    int                 `json:"review_count"`
	Due            bool                `json:"due"`
	LastReviewedAt *time.Time          `json:"last_reviewed_at"`
	NextReviewAt   *time.Time          `json:"next_review_at"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

// VocabBookStats holds live mastery statistics for one wordbook.
type VocabBookStats struct {
	TotalCount    int `json:"total_count"`
	NewCount      int `json:"new_count"`
	LearningCount int `json:"learning_count"`
	FamiliarCount int `json:"familiar_count"`
	MasteredCount int `json:"mastered_count"`
	DueCount      int `json:"due_count"`
}

// VocabBookDTO is the API representation of a user's wordbook with live progress.
type VocabBookDTO struct {
	ID            uint64    `json:"id"`
	LanguageCode  string    `json:"language_code"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	SourceType    string    `json:"source_type"`
	CatalogCode   string    `json:"catalog_code"`
	CoverColor    string    `json:"cover_color"`
	DailyGoal     int       `json:"daily_goal"`
	Tags          []string  `json:"tags"`
	TotalCount    int       `json:"total_count"`
	NewCount      int       `json:"new_count"`
	LearningCount int       `json:"learning_count"`
	FamiliarCount int       `json:"familiar_count"`
	MasteredCount int       `json:"mastered_count"`
	DueCount      int       `json:"due_count"`
	ProgressPct   float64   `json:"progress_pct"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CatalogBookDTO describes an offline built-in wordbook in the official catalog.
type CatalogBookDTO struct {
	Code         string   `json:"code"`
	LanguageCode string   `json:"language_code"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Level        string   `json:"level"`
	Description  string   `json:"description"`
	CoverColor   string   `json:"cover_color"`
	WordCount    int      `json:"word_count"`
	DefaultTags  []string `json:"default_tags"`
	SampleTerms  []string `json:"sample_terms"`
	Subscribed   bool     `json:"subscribed"`
	UserBookID   *uint64  `json:"user_book_id"`
}

// DatasetPresetDTO describes a recommended open-source remote dataset file from
// lilinji/English or Badestrand/russian-dictionary.
type DatasetPresetDTO struct {
	Code         string   `json:"code"`
	LanguageCode string   `json:"language_code"`
	RepoName     string   `json:"repo_name"`
	RepoURL      string   `json:"repo_url"`
	License      string   `json:"license"`
	BookName     string   `json:"book_name"`
	Category     string   `json:"category"`
	Description  string   `json:"description"`
	SourceURL    string   `json:"source_url"`
	Format       string   `json:"format"`
	DefaultLimit int      `json:"default_limit"`
	DefaultTags  []string `json:"default_tags"`
}

// VendorFileDTO describes one locally cloned dataset file inside data/vendor.
type VendorFileDTO struct {
	RelativePath string `json:"relative_path"`
	Group        string `json:"group"`
	Title        string `json:"title"`
	Format       string `json:"format"`
	SizeBytes    int64  `json:"size_bytes"`
}

// VendorCatalogDTO describes a registered local vendor repository and its discovered files.
type VendorCatalogDTO struct {
	Repo         string          `json:"repo"`
	LanguageCode string          `json:"language_code"`
	RepoURL      string          `json:"repo_url"`
	License      string          `json:"license"`
	Installed    bool            `json:"installed"`
	FileCount    int             `json:"file_count"`
	Files        []VendorFileDTO `json:"files"`
}

// TagSummaryDTO summarizes a custom tag and how many words carry it.
type TagSummaryDTO struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// ImportResultDTO reports the result of a batch/file/remote vocabulary import.
type ImportResultDTO struct {
	CreatedCount   int           `json:"created_count"`
	MergedCount    int           `json:"merged_count"`
	SkippedCount   int           `json:"skipped_count"`
	TotalProcessed int           `json:"total_processed"`
	Book           *VocabBookDTO `json:"book"`
}

// BatchTagResultDTO reports how many vocabulary items were updated in a batch tag operation.
type BatchTagResultDTO struct {
	UpdatedCount int `json:"updated_count"`
}

// StudySessionDTO contains the ordered queue of flashcards for a focused study session.
type StudySessionDTO struct {
	Mode         string         `json:"mode"`
	Limit        int            `json:"limit"`
	DueTotal     int            `json:"due_total"`
	NewTotal     int            `json:"new_total"`
	TotalInScope int            `json:"total_in_scope"`
	Book         *VocabBookDTO  `json:"book"`
	Items        []VocabItemDTO `json:"items"`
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

// IsVocabDue returns whether a vocabulary item is currently due for review.
func IsVocabDue(v VocabItem, now time.Time) bool {
	due := v.Status != StatusMastered && (v.NextReviewAt == nil || !now.Before(*v.NextReviewAt))
	if v.NextReviewAt != nil && !now.Before(*v.NextReviewAt) {
		due = true
	}
	return due
}

// ToVocabDTO maps a VocabItem without extra relation lookups.
func ToVocabDTO(v VocabItem, now time.Time) VocabItemDTO {
	return ToVocabDTOWithMeta(v, now, nil, nil)
}

// ToVocabDTOWithMeta maps a VocabItem with its custom tags and wordbook badges.
func ToVocabDTOWithMeta(v VocabItem, now time.Time, tags []string, books []VocabBookBriefDTO) VocabItemDTO {
	if tags == nil {
		tags = []string{}
	}
	if books == nil {
		books = []VocabBookBriefDTO{}
	}
	return VocabItemDTO{
		ID: v.ID, LanguageCode: v.LanguageCode, Term: v.Term, Phonetic: v.Phonetic,
		PartOfSpeech: v.PartOfSpeech, Meaning: v.Meaning, Example: v.Example, Topic: v.Topic,
		Tags: tags, Books: books,
		Status: v.Status, Proficiency: round1(v.Proficiency), ReviewCount: v.ReviewCount,
		Due: IsVocabDue(v, now), LastReviewedAt: v.LastReviewedAt, NextReviewAt: v.NextReviewAt,
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

// ToVocabBookDTO maps a VocabBook and its aggregated statistics.
func ToVocabBookDTO(b VocabBook, st VocabBookStats) VocabBookDTO {
	tags := []string{}
	if b.TagsJSON != "" {
		_ = json.Unmarshal([]byte(b.TagsJSON), &tags)
	}
	if tags == nil {
		tags = []string{}
	}
	var pct float64
	if st.TotalCount > 0 {
		pct = round1(math.Min(100, float64(st.MasteredCount)/float64(st.TotalCount)*100))
	}
	goal := b.DailyGoal
	if goal <= 0 {
		goal = 20
	}
	color := b.CoverColor
	if color == "" {
		color = "#0f766e"
	}
	return VocabBookDTO{
		ID: b.ID, LanguageCode: b.LanguageCode, Name: b.Name, Description: b.Description,
		SourceType: b.SourceType, CatalogCode: b.CatalogCode, CoverColor: color, DailyGoal: goal,
		Tags: tags, TotalCount: st.TotalCount, NewCount: st.NewCount, LearningCount: st.LearningCount,
		FamiliarCount: st.FamiliarCount, MasteredCount: st.MasteredCount, DueCount: st.DueCount,
		ProgressPct: pct, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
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

// NormalizeTags cleans, truncates (<=32 runes), deduplicates, and caps tags at 12 per item/book.
func NormalizeTags(raw []string) []string {
	out := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, item := range raw {
		for _, part := range strings.FieldsFunc(item, func(r rune) bool { return r == ',' || r == '，' }) {
			t := strings.TrimSpace(part)
			if t == "" {
				continue
			}
			t = truncateRunes(t, 32)
			key := strings.ToLower(t)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, t)
			if len(out) >= 12 {
				return out
			}
		}
	}
	return out
}

func encodeTagsJSON(tags []string) string {
	norm := NormalizeTags(tags)
	raw, err := json.Marshal(norm)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return strings.TrimSpace(string(runes[:maxRunes]))
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
