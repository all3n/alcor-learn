package user

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// ListFilter narrows user listings.
type ListFilter struct {
	Keyword string
	Role    string
	Status  string
}

// Repository persists users, family relations and share links.
type Repository interface {
	Create(ctx context.Context, u *User) error
	Save(ctx context.Context, u *User) error
	Delete(ctx context.Context, id uint64) error
	FindByID(ctx context.Context, id uint64) (*User, error)
	FindByIDs(ctx context.Context, ids []uint64) ([]User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, f ListFilter, page httpx.PageQuery) ([]User, int64, error)
	Count(ctx context.Context, f ListFilter) (int64, error)

	// Family relations
	UpsertRelation(ctx context.Context, rel *Relation) error
	FindRelation(ctx context.Context, childUserID, guardianUserID uint64) (*Relation, error)
	FindRelationByID(ctx context.Context, id uint64) (*Relation, error)
	ListRelationsByGuardian(ctx context.Context, guardianUserID uint64) ([]Relation, error)
	ListRelationsByChild(ctx context.Context, childUserID uint64) ([]Relation, error)
	DeleteRelation(ctx context.Context, id uint64) error

	// Share links
	CreateShareLink(ctx context.Context, link *ShareLink) error
	SaveShareLink(ctx context.Context, link *ShareLink) error
	FindShareLinkByID(ctx context.Context, id uint64) (*ShareLink, error)
	FindShareLinkByToken(ctx context.Context, token string) (*ShareLink, error)
	ListShareLinks(ctx context.Context, targetUserIDs []uint64) ([]ShareLink, error)
}

// Not-found errors.
var (
	ErrUserNotFound      = errs.ErrNotFound.WithMessage("用户不存在")
	ErrRelationNotFound  = errs.ErrNotFound.WithMessage("关联关系不存在")
	ErrShareLinkNotFound = errs.ErrNotFound.WithMessage("分享链接不存在")
)

type gormRepository struct{ db *gorm.DB }

// NewRepository returns a GORM-backed Repository.
func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) Create(ctx context.Context, u *User) error {
	return database.Conn(ctx, r.db).Create(u).Error
}

func (r *gormRepository) Save(ctx context.Context, u *User) error {
	return database.Conn(ctx, r.db).Save(u).Error
}

func (r *gormRepository) Delete(ctx context.Context, id uint64) error {
	res := database.Conn(ctx, r.db).Delete(&User{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *gormRepository) FindByID(ctx context.Context, id uint64) (*User, error) {
	var u User
	if err := database.Conn(ctx, r.db).First(&u, id).Error; err != nil {
		return nil, notFound(err, ErrUserNotFound)
	}
	return &u, nil
}

func (r *gormRepository) FindByIDs(ctx context.Context, ids []uint64) ([]User, error) {
	if len(ids) == 0 {
		return []User{}, nil
	}
	var users []User
	err := database.Conn(ctx, r.db).Where("id IN ?", ids).Order("id ASC").Find(&users).Error
	return users, err
}

func (r *gormRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	if err := database.Conn(ctx, r.db).Where("username = ?", username).First(&u).Error; err != nil {
		return nil, notFound(err, ErrUserNotFound)
	}
	return &u, nil
}

func (r *gormRepository) scope(ctx context.Context, f ListFilter) *gorm.DB {
	q := database.Conn(ctx, r.db).Model(&User{})
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("username LIKE ? OR display_name LIKE ? OR email LIKE ?", kw, kw, kw)
	}
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	return q
}

func (r *gormRepository) List(ctx context.Context, f ListFilter, page httpx.PageQuery) ([]User, int64, error) {
	var total int64
	if err := r.scope(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []User
	err := r.scope(ctx, f).Order("id ASC").Offset(page.Offset()).Limit(page.Limit()).Find(&users).Error
	return users, total, err
}

func (r *gormRepository) Count(ctx context.Context, f ListFilter) (int64, error) {
	var n int64
	err := r.scope(ctx, f).Count(&n).Error
	return n, err
}

func (r *gormRepository) UpsertRelation(ctx context.Context, rel *Relation) error {
	existing, err := r.FindRelation(ctx, rel.ChildUserID, rel.GuardianUserID)
	if err != nil {
		if errors.Is(err, ErrRelationNotFound) {
			return database.Conn(ctx, r.db).Create(rel).Error
		}
		return err
	}
	existing.RelationLabel = rel.RelationLabel
	existing.Permission = rel.Permission
	if err := database.Conn(ctx, r.db).Save(existing).Error; err != nil {
		return err
	}
	*rel = *existing
	return nil
}

func (r *gormRepository) FindRelation(ctx context.Context, childUserID, guardianUserID uint64) (*Relation, error) {
	var rel Relation
	err := database.Conn(ctx, r.db).Where("child_user_id = ? AND guardian_user_id = ?", childUserID, guardianUserID).First(&rel).Error
	if err != nil {
		return nil, notFound(err, ErrRelationNotFound)
	}
	return &rel, nil
}

func (r *gormRepository) FindRelationByID(ctx context.Context, id uint64) (*Relation, error) {
	var rel Relation
	if err := database.Conn(ctx, r.db).First(&rel, id).Error; err != nil {
		return nil, notFound(err, ErrRelationNotFound)
	}
	return &rel, nil
}

func (r *gormRepository) ListRelationsByGuardian(ctx context.Context, guardianUserID uint64) ([]Relation, error) {
	var rels []Relation
	err := database.Conn(ctx, r.db).Where("guardian_user_id = ?", guardianUserID).Order("id ASC").Find(&rels).Error
	return rels, err
}

func (r *gormRepository) ListRelationsByChild(ctx context.Context, childUserID uint64) ([]Relation, error) {
	var rels []Relation
	err := database.Conn(ctx, r.db).Where("child_user_id = ?", childUserID).Order("id ASC").Find(&rels).Error
	return rels, err
}

func (r *gormRepository) DeleteRelation(ctx context.Context, id uint64) error {
	res := database.Conn(ctx, r.db).Delete(&Relation{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRelationNotFound
	}
	return nil
}

func (r *gormRepository) CreateShareLink(ctx context.Context, link *ShareLink) error {
	return database.Conn(ctx, r.db).Create(link).Error
}

func (r *gormRepository) SaveShareLink(ctx context.Context, link *ShareLink) error {
	return database.Conn(ctx, r.db).Save(link).Error
}

func (r *gormRepository) FindShareLinkByID(ctx context.Context, id uint64) (*ShareLink, error) {
	var link ShareLink
	if err := database.Conn(ctx, r.db).First(&link, id).Error; err != nil {
		return nil, notFound(err, ErrShareLinkNotFound)
	}
	return &link, nil
}

func (r *gormRepository) FindShareLinkByToken(ctx context.Context, token string) (*ShareLink, error) {
	var link ShareLink
	if err := database.Conn(ctx, r.db).Where("token = ?", token).First(&link).Error; err != nil {
		return nil, notFound(err, ErrShareLinkNotFound)
	}
	return &link, nil
}

func (r *gormRepository) ListShareLinks(ctx context.Context, targetUserIDs []uint64) ([]ShareLink, error) {
	if len(targetUserIDs) == 0 {
		return []ShareLink{}, nil
	}
	var links []ShareLink
	err := database.Conn(ctx, r.db).Where("target_user_id IN ?", targetUserIDs).Order("id DESC").Find(&links).Error
	return links, err
}

func notFound(err, target error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return target
	}
	return err
}
