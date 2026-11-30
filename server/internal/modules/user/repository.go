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

// Repository persists users.
type Repository interface {
	Create(ctx context.Context, u *User) error
	Save(ctx context.Context, u *User) error
	Delete(ctx context.Context, id uint64) error
	FindByID(ctx context.Context, id uint64) (*User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, f ListFilter, page httpx.PageQuery) ([]User, int64, error)
	Count(ctx context.Context, f ListFilter) (int64, error)
}

// ErrUserNotFound is returned when a user does not exist.
var ErrUserNotFound = errs.ErrNotFound.WithMessage("用户不存在")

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
		return nil, notFound(err)
	}
	return &u, nil
}

func (r *gormRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	if err := database.Conn(ctx, r.db).Where("username = ?", username).First(&u).Error; err != nil {
		return nil, notFound(err)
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

func notFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	return err
}
