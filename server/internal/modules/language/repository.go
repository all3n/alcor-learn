package language

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// VocabFilter filters vocabulary listings.
type VocabFilter struct {
	UserID       uint64
	LanguageCode string
	BookID       uint64
	Tag          string
	Status       string
	Topic        string
	Keyword      string
	DueBefore    *time.Time
}

// Repository persists language profiles, vocabulary items, wordbooks, tags and grammar topics.
type Repository interface {
	// Profiles
	UpsertProfile(ctx context.Context, p *Profile) error
	FindProfile(ctx context.Context, userID uint64, code string) (*Profile, error)
	ListProfiles(ctx context.Context, userID uint64) ([]Profile, error)
	DeleteProfile(ctx context.Context, userID uint64, code string) error

	// Vocabulary
	CreateVocab(ctx context.Context, v *VocabItem) error
	CreateVocabBatch(ctx context.Context, items []VocabItem) error
	SaveVocab(ctx context.Context, v *VocabItem) error
	FindVocab(ctx context.Context, userID, id uint64) (*VocabItem, error)
	FindVocabsByIDs(ctx context.Context, userID uint64, ids []uint64) ([]VocabItem, error)
	FindVocabByTerm(ctx context.Context, userID uint64, code, term string) (*VocabItem, error)
	ListVocab(ctx context.Context, f VocabFilter, page httpx.PageQuery) ([]VocabItem, int64, error)
	ListVocabScoped(ctx context.Context, f VocabFilter) ([]VocabItem, error)
	AllVocabByLanguage(ctx context.Context, userID uint64, code string) ([]VocabItem, error)
	DeleteVocab(ctx context.Context, userID, id uint64) error

	// Wordbooks
	CreateBook(ctx context.Context, b *VocabBook) error
	SaveBook(ctx context.Context, b *VocabBook) error
	FindBook(ctx context.Context, userID, id uint64) (*VocabBook, error)
	FindBookByName(ctx context.Context, userID uint64, code, name string) (*VocabBook, error)
	FindBookByCatalog(ctx context.Context, userID uint64, code, catalogCode string) (*VocabBook, error)
	FindBooksByIDs(ctx context.Context, userID uint64, ids []uint64) ([]VocabBook, error)
	ListBooks(ctx context.Context, userID uint64, code string) ([]VocabBook, error)
	DeleteBook(ctx context.Context, userID, id uint64) error
	CountBookStats(ctx context.Context, userID uint64, bookIDs []uint64, now time.Time) (map[uint64]VocabBookStats, error)

	// Wordbook <-> Vocab links
	ListBookVocabIDs(ctx context.Context, userID, bookID uint64) (map[uint64]int, error)
	CreateBookItemsBatch(ctx context.Context, items []VocabBookItem) error
	ReplaceVocabBooks(ctx context.Context, userID, vocabID uint64, bookIDs []uint64, now time.Time) error
	RemoveBookItem(ctx context.Context, userID, bookID, vocabID uint64) error
	MapBooksByVocabIDs(ctx context.Context, userID uint64, vocabIDs []uint64) (map[uint64][]VocabBookBriefDTO, error)

	// Custom Tags
	ReplaceVocabTags(ctx context.Context, userID uint64, code string, vocabID uint64, tags []string, now time.Time) error
	ListVocabTagPairs(ctx context.Context, userID uint64, code string) ([]VocabItemTag, error)
	CreateVocabTagsBatch(ctx context.Context, items []VocabItemTag) error
	DeleteVocabTags(ctx context.Context, userID uint64, vocabIDs []uint64, tags []string) error
	MapTagsByVocabIDs(ctx context.Context, userID uint64, vocabIDs []uint64) (map[uint64][]string, error)
	ListTagSummaries(ctx context.Context, userID uint64, code string) ([]TagSummaryDTO, error)

	// Grammar
	CreateGrammar(ctx context.Context, g *GrammarTopic) error
	SaveGrammar(ctx context.Context, g *GrammarTopic) error
	FindGrammar(ctx context.Context, userID, id uint64) (*GrammarTopic, error)
	FindGrammarByTitle(ctx context.Context, userID uint64, code, title string) (*GrammarTopic, error)
	ListGrammar(ctx context.Context, userID uint64, code, category string) ([]GrammarTopic, error)
	DeleteGrammar(ctx context.Context, userID, id uint64) error
}

// Not-found errors.
var (
	ErrProfileNotFound  = errs.ErrNotFound.WithMessage("语种学习档案不存在")
	ErrVocabNotFound    = errs.ErrNotFound.WithMessage("单词条目不存在")
	ErrWordbookNotFound = errs.ErrNotFound.WithMessage("单词本不存在")
	ErrGrammarNotFound  = errs.ErrNotFound.WithMessage("语法专题不存在")
)

type gormRepository struct{ db *gorm.DB }

// NewRepository returns a GORM-backed Repository.
func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

func mapNotFound(err, target error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return target
	}
	return err
}

func (r *gormRepository) UpsertProfile(ctx context.Context, p *Profile) error {
	existing, err := r.FindProfile(ctx, p.UserID, p.LanguageCode)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return r.conn(ctx).Create(p).Error
		}
		return err
	}
	p.ID = existing.ID
	p.CreatedAt = existing.CreatedAt
	return r.conn(ctx).Save(p).Error
}

func (r *gormRepository) FindProfile(ctx context.Context, userID uint64, code string) (*Profile, error) {
	var p Profile
	err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).First(&p).Error
	if err != nil {
		return nil, mapNotFound(err, ErrProfileNotFound)
	}
	return &p, nil
}

func (r *gormRepository) ListProfiles(ctx context.Context, userID uint64) ([]Profile, error) {
	var list []Profile
	err := r.conn(ctx).Where("user_id = ?", userID).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *gormRepository) DeleteProfile(ctx context.Context, userID uint64, code string) error {
	var bookIDs []uint64
	if err := r.conn(ctx).Model(&VocabBook{}).Where("user_id = ? AND language_code = ?", userID, code).Pluck("id", &bookIDs).Error; err != nil {
		return err
	}
	if len(bookIDs) > 0 {
		if err := r.conn(ctx).Where("user_id = ? AND book_id IN ?", userID, bookIDs).Delete(&VocabBookItem{}).Error; err != nil {
			return err
		}
	}
	if err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Delete(&VocabBook{}).Error; err != nil {
		return err
	}
	if err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Delete(&VocabItemTag{}).Error; err != nil {
		return err
	}
	if err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Delete(&VocabItem{}).Error; err != nil {
		return err
	}
	if err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Delete(&GrammarTopic{}).Error; err != nil {
		return err
	}
	res := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Delete(&Profile{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrProfileNotFound
	}
	return nil
}

// ---- Vocabulary ----

func (r *gormRepository) CreateVocab(ctx context.Context, v *VocabItem) error {
	return r.conn(ctx).Create(v).Error
}

func (r *gormRepository) CreateVocabBatch(ctx context.Context, items []VocabItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.conn(ctx).CreateInBatches(&items, 200).Error
}

func (r *gormRepository) SaveVocab(ctx context.Context, v *VocabItem) error {
	return r.conn(ctx).Save(v).Error
}

func (r *gormRepository) FindVocab(ctx context.Context, userID, id uint64) (*VocabItem, error) {
	var v VocabItem
	err := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).First(&v).Error
	if err != nil {
		return nil, mapNotFound(err, ErrVocabNotFound)
	}
	return &v, nil
}

func (r *gormRepository) FindVocabsByIDs(ctx context.Context, userID uint64, ids []uint64) ([]VocabItem, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var items []VocabItem
	err := r.conn(ctx).Where("user_id = ? AND id IN ?", userID, ids).Find(&items).Error
	return items, err
}

func (r *gormRepository) FindVocabByTerm(ctx context.Context, userID uint64, code, term string) (*VocabItem, error) {
	var v VocabItem
	err := r.conn(ctx).Where("user_id = ? AND language_code = ? AND term = ?", userID, code, term).First(&v).Error
	if err != nil {
		return nil, mapNotFound(err, ErrVocabNotFound)
	}
	return &v, nil
}

func (r *gormRepository) vocabScope(ctx context.Context, f VocabFilter) *gorm.DB {
	q := r.conn(ctx).Model(&VocabItem{}).Where("language_vocab_items.user_id = ?", f.UserID)
	if f.LanguageCode != "" {
		q = q.Where("language_vocab_items.language_code = ?", f.LanguageCode)
	}
	if f.BookID > 0 {
		q = q.Where(
			"EXISTS (SELECT 1 FROM language_vocab_book_items bi WHERE bi.vocab_id = language_vocab_items.id AND bi.user_id = ? AND bi.book_id = ?)",
			f.UserID, f.BookID,
		)
	}
	if f.Tag != "" {
		q = q.Where(
			"EXISTS (SELECT 1 FROM language_vocab_item_tags vt WHERE vt.vocab_id = language_vocab_items.id AND vt.user_id = ? AND LOWER(vt.tag) = ?)",
			f.UserID, strings.ToLower(strings.TrimSpace(f.Tag)),
		)
	}
	if f.Status != "" {
		q = q.Where("language_vocab_items.status = ?", f.Status)
	}
	if f.Topic != "" {
		q = q.Where("language_vocab_items.topic = ?", f.Topic)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("(language_vocab_items.term LIKE ? OR language_vocab_items.meaning LIKE ? OR language_vocab_items.example LIKE ?)", kw, kw, kw)
	}
	if f.DueBefore != nil {
		q = q.Where(
			"((language_vocab_items.status != ? AND language_vocab_items.next_review_at IS NULL) OR language_vocab_items.next_review_at <= ?)",
			StatusMastered, *f.DueBefore,
		)
	}
	return q
}

func (r *gormRepository) ListVocab(ctx context.Context, f VocabFilter, page httpx.PageQuery) ([]VocabItem, int64, error) {
	var total int64
	if err := r.vocabScope(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []VocabItem
	err := r.vocabScope(ctx, f).Order("language_vocab_items.id DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&items).Error
	return items, total, err
}

func (r *gormRepository) ListVocabScoped(ctx context.Context, f VocabFilter) ([]VocabItem, error) {
	var items []VocabItem
	err := r.vocabScope(ctx, f).Order("language_vocab_items.id ASC").Find(&items).Error
	return items, err
}

func (r *gormRepository) AllVocabByLanguage(ctx context.Context, userID uint64, code string) ([]VocabItem, error) {
	var items []VocabItem
	err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Order("id ASC").Find(&items).Error
	return items, err
}

func (r *gormRepository) DeleteVocab(ctx context.Context, userID, id uint64) error {
	if err := r.conn(ctx).Where("user_id = ? AND vocab_id = ?", userID, id).Delete(&VocabBookItem{}).Error; err != nil {
		return err
	}
	if err := r.conn(ctx).Where("user_id = ? AND vocab_id = ?", userID, id).Delete(&VocabItemTag{}).Error; err != nil {
		return err
	}
	res := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&VocabItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVocabNotFound
	}
	return nil
}

// ---- Wordbooks ----

func (r *gormRepository) CreateBook(ctx context.Context, b *VocabBook) error {
	return r.conn(ctx).Create(b).Error
}

func (r *gormRepository) SaveBook(ctx context.Context, b *VocabBook) error {
	return r.conn(ctx).Save(b).Error
}

func (r *gormRepository) FindBook(ctx context.Context, userID, id uint64) (*VocabBook, error) {
	var b VocabBook
	err := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).First(&b).Error
	if err != nil {
		return nil, mapNotFound(err, ErrWordbookNotFound)
	}
	return &b, nil
}

func (r *gormRepository) FindBookByName(ctx context.Context, userID uint64, code, name string) (*VocabBook, error) {
	var b VocabBook
	err := r.conn(ctx).Where("user_id = ? AND language_code = ? AND name = ?", userID, code, name).First(&b).Error
	if err != nil {
		return nil, mapNotFound(err, ErrWordbookNotFound)
	}
	return &b, nil
}

func (r *gormRepository) FindBookByCatalog(ctx context.Context, userID uint64, code, catalogCode string) (*VocabBook, error) {
	var b VocabBook
	err := r.conn(ctx).Where("user_id = ? AND language_code = ? AND catalog_code = ?", userID, code, catalogCode).First(&b).Error
	if err != nil {
		return nil, mapNotFound(err, ErrWordbookNotFound)
	}
	return &b, nil
}

func (r *gormRepository) FindBooksByIDs(ctx context.Context, userID uint64, ids []uint64) ([]VocabBook, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var books []VocabBook
	err := r.conn(ctx).Where("user_id = ? AND id IN ?", userID, ids).Find(&books).Error
	return books, err
}

func (r *gormRepository) ListBooks(ctx context.Context, userID uint64, code string) ([]VocabBook, error) {
	q := r.conn(ctx).Where("user_id = ?", userID)
	if code != "" {
		q = q.Where("language_code = ?", code)
	}
	var books []VocabBook
	err := q.Order("id ASC").Find(&books).Error
	return books, err
}

func (r *gormRepository) DeleteBook(ctx context.Context, userID, id uint64) error {
	if err := r.conn(ctx).Where("user_id = ? AND book_id = ?", userID, id).Delete(&VocabBookItem{}).Error; err != nil {
		return err
	}
	res := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&VocabBook{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrWordbookNotFound
	}
	return nil
}

func (r *gormRepository) CountBookStats(ctx context.Context, userID uint64, bookIDs []uint64, now time.Time) (map[uint64]VocabBookStats, error) {
	out := make(map[uint64]VocabBookStats, len(bookIDs))
	if len(bookIDs) == 0 {
		return out, nil
	}

	var statusRows []struct {
		BookID uint64
		Status string
		N      int
	}
	err := r.conn(ctx).
		Table("language_vocab_book_items AS bi").
		Select("bi.book_id AS book_id, v.status AS status, COUNT(*) AS n").
		Joins("JOIN language_vocab_items AS v ON v.id = bi.vocab_id AND v.user_id = bi.user_id").
		Where("bi.user_id = ? AND bi.book_id IN ?", userID, bookIDs).
		Group("bi.book_id, v.status").
		Scan(&statusRows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range statusRows {
		st := out[row.BookID]
		st.TotalCount += row.N
		switch row.Status {
		case StatusMastered:
			st.MasteredCount += row.N
		case StatusFamiliar:
			st.FamiliarCount += row.N
		case StatusLearning:
			st.LearningCount += row.N
		default:
			st.NewCount += row.N
		}
		out[row.BookID] = st
	}

	var dueRows []struct {
		BookID uint64
		N      int
	}
	err = r.conn(ctx).
		Table("language_vocab_book_items AS bi").
		Select("bi.book_id AS book_id, COUNT(*) AS n").
		Joins("JOIN language_vocab_items AS v ON v.id = bi.vocab_id AND v.user_id = bi.user_id").
		Where("bi.user_id = ? AND bi.book_id IN ? AND ((v.status != ? AND v.next_review_at IS NULL) OR v.next_review_at <= ?)", userID, bookIDs, StatusMastered, now).
		Group("bi.book_id").
		Scan(&dueRows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range dueRows {
		st := out[row.BookID]
		st.DueCount = row.N
		out[row.BookID] = st
	}
	return out, nil
}

// ---- Wordbook <-> Vocab links ----

func (r *gormRepository) ListBookVocabIDs(ctx context.Context, userID, bookID uint64) (map[uint64]int, error) {
	var links []VocabBookItem
	if err := r.conn(ctx).Where("user_id = ? AND book_id = ?", userID, bookID).Find(&links).Error; err != nil {
		return nil, err
	}
	out := make(map[uint64]int, len(links))
	for _, l := range links {
		out[l.VocabID] = l.SortOrder
	}
	return out, nil
}

func (r *gormRepository) CreateBookItemsBatch(ctx context.Context, items []VocabBookItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.conn(ctx).CreateInBatches(&items, 300).Error
}

func (r *gormRepository) ReplaceVocabBooks(ctx context.Context, userID, vocabID uint64, bookIDs []uint64, now time.Time) error {
	if err := r.conn(ctx).Where("user_id = ? AND vocab_id = ?", userID, vocabID).Delete(&VocabBookItem{}).Error; err != nil {
		return err
	}
	seen := make(map[uint64]bool, len(bookIDs))
	items := make([]VocabBookItem, 0, len(bookIDs))
	for _, bid := range bookIDs {
		if bid == 0 || seen[bid] {
			continue
		}
		seen[bid] = true
		items = append(items, VocabBookItem{
			UserID:    userID,
			BookID:    bid,
			VocabID:   vocabID,
			SortOrder: 0,
			CreatedAt: now,
		})
	}
	return r.CreateBookItemsBatch(ctx, items)
}

func (r *gormRepository) RemoveBookItem(ctx context.Context, userID, bookID, vocabID uint64) error {
	res := r.conn(ctx).Where("user_id = ? AND book_id = ? AND vocab_id = ?", userID, bookID, vocabID).Delete(&VocabBookItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVocabNotFound
	}
	return nil
}

func (r *gormRepository) MapBooksByVocabIDs(ctx context.Context, userID uint64, vocabIDs []uint64) (map[uint64][]VocabBookBriefDTO, error) {
	out := make(map[uint64][]VocabBookBriefDTO, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		VocabID    uint64
		BookID     uint64
		Name       string
		CoverColor string
	}
	err := r.conn(ctx).
		Table("language_vocab_book_items AS bi").
		Select("bi.vocab_id AS vocab_id, b.id AS book_id, b.name AS name, b.cover_color AS cover_color").
		Joins("JOIN language_vocab_books AS b ON b.id = bi.book_id AND b.user_id = bi.user_id").
		Where("bi.user_id = ? AND bi.vocab_id IN ?", userID, vocabIDs).
		Order("b.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		color := row.CoverColor
		if color == "" {
			color = "#0f766e"
		}
		out[row.VocabID] = append(out[row.VocabID], VocabBookBriefDTO{
			ID:         row.BookID,
			Name:       row.Name,
			CoverColor: color,
		})
	}
	return out, nil
}

// ---- Custom Tags ----

func (r *gormRepository) ReplaceVocabTags(ctx context.Context, userID uint64, code string, vocabID uint64, tags []string, now time.Time) error {
	if err := r.conn(ctx).Where("user_id = ? AND vocab_id = ?", userID, vocabID).Delete(&VocabItemTag{}).Error; err != nil {
		return err
	}
	norm := NormalizeTags(tags)
	items := make([]VocabItemTag, 0, len(norm))
	for _, t := range norm {
		items = append(items, VocabItemTag{
			UserID:       userID,
			LanguageCode: code,
			VocabID:      vocabID,
			Tag:          t,
			CreatedAt:    now,
		})
	}
	return r.CreateVocabTagsBatch(ctx, items)
}

func (r *gormRepository) ListVocabTagPairs(ctx context.Context, userID uint64, code string) ([]VocabItemTag, error) {
	var list []VocabItemTag
	err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Find(&list).Error
	return list, err
}

func (r *gormRepository) CreateVocabTagsBatch(ctx context.Context, items []VocabItemTag) error {
	if len(items) == 0 {
		return nil
	}
	return r.conn(ctx).CreateInBatches(&items, 300).Error
}

func (r *gormRepository) DeleteVocabTags(ctx context.Context, userID uint64, vocabIDs []uint64, tags []string) error {
	if len(vocabIDs) == 0 || len(tags) == 0 {
		return nil
	}
	lower := make([]string, 0, len(tags))
	for _, t := range tags {
		if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
			lower = append(lower, t)
		}
	}
	if len(lower) == 0 {
		return nil
	}
	return r.conn(ctx).
		Where("user_id = ? AND vocab_id IN ? AND LOWER(tag) IN ?", userID, vocabIDs, lower).
		Delete(&VocabItemTag{}).Error
}

func (r *gormRepository) MapTagsByVocabIDs(ctx context.Context, userID uint64, vocabIDs []uint64) (map[uint64][]string, error) {
	out := make(map[uint64][]string, len(vocabIDs))
	if len(vocabIDs) == 0 {
		return out, nil
	}
	var rows []VocabItemTag
	if err := r.conn(ctx).Where("user_id = ? AND vocab_id IN ?", userID, vocabIDs).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.VocabID] = append(out[row.VocabID], row.Tag)
	}
	return out, nil
}

func (r *gormRepository) ListTagSummaries(ctx context.Context, userID uint64, code string) ([]TagSummaryDTO, error) {
	q := r.conn(ctx).Model(&VocabItemTag{}).
		Select("tag, COUNT(*) AS count").
		Where("user_id = ?", userID)
	if code != "" {
		q = q.Where("language_code = ?", code)
	}
	var out []TagSummaryDTO
	err := q.Group("tag").Order("count DESC, tag ASC").Scan(&out).Error
	if out == nil {
		out = []TagSummaryDTO{}
	}
	return out, err
}

// ---- Grammar ----

func (r *gormRepository) CreateGrammar(ctx context.Context, g *GrammarTopic) error {
	return r.conn(ctx).Create(g).Error
}

func (r *gormRepository) SaveGrammar(ctx context.Context, g *GrammarTopic) error {
	return r.conn(ctx).Save(g).Error
}

func (r *gormRepository) FindGrammar(ctx context.Context, userID, id uint64) (*GrammarTopic, error) {
	var g GrammarTopic
	err := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).First(&g).Error
	if err != nil {
		return nil, mapNotFound(err, ErrGrammarNotFound)
	}
	return &g, nil
}

func (r *gormRepository) FindGrammarByTitle(ctx context.Context, userID uint64, code, title string) (*GrammarTopic, error) {
	var g GrammarTopic
	err := r.conn(ctx).Where("user_id = ? AND language_code = ? AND title = ?", userID, code, title).First(&g).Error
	if err != nil {
		return nil, mapNotFound(err, ErrGrammarNotFound)
	}
	return &g, nil
}

func (r *gormRepository) ListGrammar(ctx context.Context, userID uint64, code, category string) ([]GrammarTopic, error) {
	q := r.conn(ctx).Where("user_id = ?", userID)
	if code != "" {
		q = q.Where("language_code = ?", code)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}
	var items []GrammarTopic
	err := q.Order("category ASC, difficulty ASC, id ASC").Find(&items).Error
	return items, err
}

func (r *gormRepository) DeleteGrammar(ctx context.Context, userID, id uint64) error {
	res := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&GrammarTopic{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrGrammarNotFound
	}
	return nil
}
