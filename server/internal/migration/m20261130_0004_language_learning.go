package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type languageProfileV4 struct {
	ID               uint64    `gorm:"primaryKey;autoIncrement"`
	UserID           uint64    `gorm:"not null;uniqueIndex:uk_lang_user_code,priority:1;index"`
	LanguageCode     string    `gorm:"size:16;not null;uniqueIndex:uk_lang_user_code,priority:2"`
	LanguageName     string    `gorm:"size:64;not null"`
	CurrentLevel     string    `gorm:"size:32;not null;default:A1"`
	TargetLevel      string    `gorm:"size:32;not null;default:B2"`
	BaseVocabSize    int       `gorm:"not null;default:0"`
	TargetVocabSize  int       `gorm:"not null;default:3000"`
	ListeningScore   float64   `gorm:"not null;default:0"`
	SpeakingScore    float64   `gorm:"not null;default:0"`
	ReadingScore     float64   `gorm:"not null;default:0"`
	WritingScore     float64   `gorm:"not null;default:0"`
	ImmersionMinutes int       `gorm:"not null;default:0"`
	Notes            string    `gorm:"size:512"`
	CreatedAt        time.Time `gorm:"not null"`
	UpdatedAt        time.Time `gorm:"not null"`
}

func (languageProfileV4) TableName() string { return "language_profiles" }

type languageVocabItemV4 struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement"`
	UserID         uint64     `gorm:"not null;uniqueIndex:uk_vocab_user_lang_term,priority:1;index"`
	LanguageCode   string     `gorm:"size:16;not null;uniqueIndex:uk_vocab_user_lang_term,priority:2;index"`
	Term           string     `gorm:"size:128;not null;uniqueIndex:uk_vocab_user_lang_term,priority:3"`
	Phonetic       string     `gorm:"size:128"`
	PartOfSpeech   string     `gorm:"size:32"`
	Meaning        string     `gorm:"size:512;not null"`
	Example        string     `gorm:"size:1024"`
	Topic          string     `gorm:"size:64"`
	Status         string     `gorm:"size:16;not null;default:new;index"`
	Proficiency    float64    `gorm:"not null;default:0"`
	ReviewCount    int        `gorm:"not null;default:0"`
	LastReviewedAt *time.Time `gorm:""`
	NextReviewAt   *time.Time `gorm:"index"`
	CreatedAt      time.Time  `gorm:"not null"`
	UpdatedAt      time.Time  `gorm:"not null"`
}

func (languageVocabItemV4) TableName() string { return "language_vocab_items" }

type languageGrammarTopicV4 struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement"`
	UserID          uint64     `gorm:"not null;uniqueIndex:uk_grammar_user_lang_title,priority:1;index"`
	LanguageCode    string     `gorm:"size:16;not null;uniqueIndex:uk_grammar_user_lang_title,priority:2;index"`
	Category        string     `gorm:"size:64;not null"`
	Title           string     `gorm:"size:128;not null;uniqueIndex:uk_grammar_user_lang_title,priority:3"`
	Summary         string     `gorm:"size:1024"`
	ExampleNote     string     `gorm:"size:1024"`
	Difficulty      int        `gorm:"not null;default:1"`
	MasteryScore    float64    `gorm:"not null;default:0"`
	ReviewCount     int        `gorm:"not null;default:0"`
	LastPracticedAt *time.Time `gorm:""`
	CreatedAt       time.Time  `gorm:"not null"`
	UpdatedAt       time.Time  `gorm:"not null"`
}

func (languageGrammarTopicV4) TableName() string { return "language_grammar_topics" }

var languageTablesV4 = []any{
	&languageProfileV4{},
	&languageVocabItemV4{},
	&languageGrammarTopicV4{},
}

func m20261130_0004LanguageLearning() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261130_0004_language_learning",
		Migrate: func(tx *gorm.DB) error {
			for _, tbl := range languageTablesV4 {
				if !tx.Migrator().HasTable(tbl) {
					if err := tx.Migrator().CreateTable(tbl); err != nil {
						return err
					}
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			for i := len(languageTablesV4) - 1; i >= 0; i-- {
				if tx.Migrator().HasTable(languageTablesV4[i]) {
					if err := tx.Migrator().DropTable(languageTablesV4[i]); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}
