package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type vocabBookV9 struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement"`
	UserID       uint64    `gorm:"not null;uniqueIndex:uk_vocab_book_user_lang_name,priority:1;index:idx_vocab_book_user_lang,priority:1"`
	LanguageCode string    `gorm:"size:16;not null;uniqueIndex:uk_vocab_book_user_lang_name,priority:2;index:idx_vocab_book_user_lang,priority:2"`
	Name         string    `gorm:"size:96;not null;uniqueIndex:uk_vocab_book_user_lang_name,priority:3"`
	Description  string    `gorm:"size:512;not null;default:''"`
	SourceType   string    `gorm:"size:16;not null;default:'custom'"`
	CatalogCode  string    `gorm:"size:128;not null;default:'';index:idx_vocab_book_catalog"`
	CoverColor   string    `gorm:"size:16;not null;default:'#0f766e'"`
	DailyGoal    int       `gorm:"not null;default:20"`
	TagsJSON     string    `gorm:"size:1024;not null;default:'[]'"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

func (vocabBookV9) TableName() string { return "language_vocab_books" }

type vocabBookItemV9 struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	UserID    uint64    `gorm:"not null;index"`
	BookID    uint64    `gorm:"not null;uniqueIndex:uk_vocab_book_item,priority:1;index"`
	VocabID   uint64    `gorm:"not null;uniqueIndex:uk_vocab_book_item,priority:2;index"`
	SortOrder int       `gorm:"not null;default:0"`
	CreatedAt time.Time `gorm:"not null"`
}

func (vocabBookItemV9) TableName() string { return "language_vocab_book_items" }

type vocabItemTagV9 struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement"`
	UserID       uint64    `gorm:"not null;index:idx_vocab_user_lang_tag,priority:1"`
	LanguageCode string    `gorm:"size:16;not null;index:idx_vocab_user_lang_tag,priority:2"`
	VocabID      uint64    `gorm:"not null;uniqueIndex:uk_vocab_item_tag,priority:1;index"`
	Tag          string    `gorm:"size:64;not null;uniqueIndex:uk_vocab_item_tag,priority:2;index:idx_vocab_user_lang_tag,priority:3"`
	CreatedAt    time.Time `gorm:"not null"`
}

func (vocabItemTagV9) TableName() string { return "language_vocab_item_tags" }

var vocabBookTablesV9 = []any{
	&vocabBookV9{},
	&vocabBookItemV9{},
	&vocabItemTagV9{},
}

func m20261201_0009VocabBooksAndTags() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261201_0009_vocab_books_and_tags",
		Migrate: func(tx *gorm.DB) error {
			for _, tbl := range vocabBookTablesV9 {
				if !tx.Migrator().HasTable(tbl) {
					if err := tx.Migrator().CreateTable(tbl); err != nil {
						return err
					}
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			for i := len(vocabBookTablesV9) - 1; i >= 0; i-- {
				if tx.Migrator().HasTable(vocabBookTablesV9[i]) {
					if err := tx.Migrator().DropTable(vocabBookTablesV9[i]); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}
