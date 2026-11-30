package language

import (
	"context"
	"errors"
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
	Status       string
	Topic        string
	Keyword      string
	DueBefore    *time.Time
}

// Repository persists language profiles, vocabulary items and grammar topics.
type Repository interface {
	// Profiles
	UpsertProfile(ctx context.Context, p *Profile) error
	FindProfile(ctx context.Context, userID uint64, code string) (*Profile, error)
	ListProfiles(ctx context.Context, userID uint64) ([]Profile, error)
	DeleteProfile(ctx context.Context, userID uint64, code string) error

	// Vocabulary
	CreateVocab(ctx context.Context, v *VocabItem) error
	SaveVocab(ctx context.Context, v *VocabItem) error
	FindVocab(ctx context.Context, userID, id uint64) (*VocabItem, error)
	FindVocabByTerm(ctx context.Context, userID uint64, code, term string) (*VocabItem, error)
	ListVocab(ctx context.Context, f VocabFilter, page httpx.PageQuery) ([]VocabItem, int64, error)
	AllVocabByLanguage(ctx context.Context, userID uint64, code string) ([]VocabItem, error)
	DeleteVocab(ctx context.Context, userID, id uint64) error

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
	ErrProfileNotFound = errs.ErrNotFound.WithMessage("语种学习档案不存在")
	ErrVocabNotFound   = errs.ErrNotFound.WithMessage("单词条目不存在")
	ErrGrammarNotFound = errs.ErrNotFound.WithMessage("语法专题不存在")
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

func (r *gormRepository) CreateVocab(ctx context.Context, v *VocabItem) error {
	return r.conn(ctx).Create(v).Error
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

func (r *gormRepository) FindVocabByTerm(ctx context.Context, userID uint64, code, term string) (*VocabItem, error) {
	var v VocabItem
	err := r.conn(ctx).Where("user_id = ? AND language_code = ? AND term = ?", userID, code, term).First(&v).Error
	if err != nil {
		return nil, mapNotFound(err, ErrVocabNotFound)
	}
	return &v, nil
}

func (r *gormRepository) vocabScope(ctx context.Context, f VocabFilter) *gorm.DB {
	q := r.conn(ctx).Model(&VocabItem{}).Where("user_id = ?", f.UserID)
	if f.LanguageCode != "" {
		q = q.Where("language_code = ?", f.LanguageCode)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Topic != "" {
		q = q.Where("topic = ?", f.Topic)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("term LIKE ? OR meaning LIKE ? OR example LIKE ?", kw, kw, kw)
	}
	if f.DueBefore != nil {
		q = q.Where("(status != ? AND next_review_at IS NULL) OR next_review_at <= ?", StatusMastered, *f.DueBefore)
	}
	return q
}

func (r *gormRepository) ListVocab(ctx context.Context, f VocabFilter, page httpx.PageQuery) ([]VocabItem, int64, error) {
	var total int64
	if err := r.vocabScope(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []VocabItem
	err := r.vocabScope(ctx, f).Order("id DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&items).Error
	return items, total, err
}

func (r *gormRepository) AllVocabByLanguage(ctx context.Context, userID uint64, code string) ([]VocabItem, error) {
	var items []VocabItem
	err := r.conn(ctx).Where("user_id = ? AND language_code = ?", userID, code).Order("id ASC").Find(&items).Error
	return items, err
}

func (r *gormRepository) DeleteVocab(ctx context.Context, userID, id uint64) error {
	res := r.conn(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&VocabItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVocabNotFound
	}
	return nil
}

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
