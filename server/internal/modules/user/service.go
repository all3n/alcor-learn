package user

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Input types — validation tags are enforced at the HTTP boundary.

// CreateInput creates a user (admin or self-registration).
type CreateInput struct {
	Username    string `json:"username" binding:"required,min=3,max=64,alphanumunicode"`
	Password    string `json:"password" binding:"required,min=8,max=72"`
	Email       string `json:"email" binding:"omitempty,email,max=128"`
	DisplayName string `json:"display_name" binding:"omitempty,max=64"`
	Role        string `json:"role" binding:"omitempty,oneof=admin learner"`
}

// UpdateInput is an admin partial update. Nil fields are left untouched.
type UpdateInput struct {
	Email       *string `json:"email" binding:"omitempty,email,max=128"`
	DisplayName *string `json:"display_name" binding:"omitempty,max=64"`
	Role        *string `json:"role" binding:"omitempty,oneof=admin learner"`
	Status      *string `json:"status" binding:"omitempty,oneof=active disabled"`
	Password    *string `json:"password" binding:"omitempty,min=8,max=72"`
}

// ProfileInput is a self-service profile update.
type ProfileInput struct {
	Email       *string `json:"email" binding:"omitempty,email,max=128"`
	DisplayName *string `json:"display_name" binding:"omitempty,max=64"`
	Bio         *string `json:"bio" binding:"omitempty,max=512"`
	AvatarURL   *string `json:"avatar_url" binding:"omitempty,url,max=255"`
}

// ListQuery is the admin user list query.
type ListQuery struct {
	httpx.PageQuery
	Keyword string `form:"keyword" binding:"omitempty,max=64"`
	Role    string `form:"role" binding:"omitempty,oneof=admin learner"`
	Status  string `form:"status" binding:"omitempty,oneof=active disabled"`
}

// Service is the user use-case API.
type Service interface {
	Create(ctx context.Context, in CreateInput) (*User, error)
	Update(ctx context.Context, actorID, id uint64, in UpdateInput) (*User, error)
	Delete(ctx context.Context, actorID, id uint64) error
	Get(ctx context.Context, id uint64) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, q ListQuery) ([]User, int64, error)
	Count(ctx context.Context) (int64, error)
	Authenticate(ctx context.Context, username, password string) (*User, error)
	UpdateProfile(ctx context.Context, id uint64, in ProfileInput) (*User, error)
	ChangePassword(ctx context.Context, id uint64, oldPassword, newPassword string) error
	EnsureAdmin(ctx context.Context, username, password, email string) (created bool, err error)
	LoadPrincipal(ctx context.Context, userID uint64) (authn.Principal, error)
}

// Errors.
var (
	ErrUsernameTaken   = errs.ErrConflict.WithMessage("用户名已存在")
	ErrBadCredentials  = errs.ErrUnauthorized.WithMessage("用户名或密码错误")
	ErrAccountDisabled = errs.ErrForbidden.WithMessage("账号已被禁用")
	ErrLastAdmin       = errs.ErrConflict.WithMessage("至少需要保留一个启用的管理员")
	ErrSelfOperation   = errs.ErrConflict.WithMessage("不能对自己执行该操作")
	ErrWrongPassword   = errs.ErrValidation.WithMessage("原密码错误")
)

// dummyHash is a valid bcrypt hash used to equalise login timing for
// unknown usernames.
var dummyHash = sync.OnceValue(func() string {
	h, _ := authn.HashPassword("alcor-timing-equaliser")
	return h
})

type service struct {
	repo Repository
	tx   database.Transactor
	now  func() time.Time
}

// NewService returns the user Service.
func NewService(repo Repository, tx database.Transactor) Service {
	return &service{repo: repo, tx: tx, now: time.Now}
}

func (s *service) Create(ctx context.Context, in CreateInput) (*User, error) {
	username := strings.TrimSpace(in.Username)
	if _, err := s.repo.FindByUsername(ctx, username); err == nil {
		return nil, ErrUsernameTaken
	} else if !errors.Is(err, errs.ErrNotFound) {
		return nil, err
	}
	hash, err := authn.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	role := in.Role
	if role == "" {
		role = authn.RoleLearner
	}
	display := strings.TrimSpace(in.DisplayName)
	if display == "" {
		display = username
	}
	u := &User{
		Username: username, Email: strings.TrimSpace(in.Email), DisplayName: display,
		PasswordHash: hash, Role: role, Status: StatusActive,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) Update(ctx context.Context, actorID, id uint64, in UpdateInput) (*User, error) {
	var out *User
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.repo.FindByID(ctx, id)
		if err != nil {
			return err
		}
		demoting := in.Role != nil && *in.Role != authn.RoleAdmin && u.Role == authn.RoleAdmin
		disabling := in.Status != nil && *in.Status == StatusDisabled && u.Status == StatusActive
		if actorID == id && (demoting || disabling) {
			return ErrSelfOperation
		}
		if u.Role == authn.RoleAdmin && (demoting || disabling) {
			if err := s.ensureOtherActiveAdmin(ctx); err != nil {
				return err
			}
		}
		if in.Email != nil {
			u.Email = strings.TrimSpace(*in.Email)
		}
		if in.DisplayName != nil {
			u.DisplayName = strings.TrimSpace(*in.DisplayName)
		}
		if in.Role != nil {
			u.Role = *in.Role
		}
		if in.Status != nil {
			u.Status = *in.Status
		}
		if in.Password != nil {
			hash, err := authn.HashPassword(*in.Password)
			if err != nil {
				return err
			}
			u.PasswordHash = hash
		}
		out = u
		return s.repo.Save(ctx, u)
	})
	return out, err
}

func (s *service) Delete(ctx context.Context, actorID, id uint64) error {
	if actorID == id {
		return ErrSelfOperation
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.repo.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if u.Role == authn.RoleAdmin && u.Status == StatusActive {
			if err := s.ensureOtherActiveAdmin(ctx); err != nil {
				return err
			}
		}
		return s.repo.Delete(ctx, id)
	})
}

// ensureOtherActiveAdmin fails unless more than one active admin exists.
func (s *service) ensureOtherActiveAdmin(ctx context.Context) error {
	n, err := s.repo.Count(ctx, ListFilter{Role: authn.RoleAdmin, Status: StatusActive})
	if err != nil {
		return err
	}
	if n <= 1 {
		return ErrLastAdmin
	}
	return nil
}

func (s *service) Get(ctx context.Context, id uint64) (*User, error) { return s.repo.FindByID(ctx, id) }

func (s *service) GetByUsername(ctx context.Context, username string) (*User, error) {
	return s.repo.FindByUsername(ctx, strings.TrimSpace(username))
}

func (s *service) List(ctx context.Context, q ListQuery) ([]User, int64, error) {
	return s.repo.List(ctx, ListFilter{Keyword: strings.TrimSpace(q.Keyword), Role: q.Role, Status: q.Status}, q.PageQuery)
}

func (s *service) Count(ctx context.Context) (int64, error) { return s.repo.Count(ctx, ListFilter{}) }

func (s *service) Authenticate(ctx context.Context, username, password string) (*User, error) {
	u, err := s.repo.FindByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			// Burn comparable CPU to make user enumeration by timing harder.
			_ = authn.CheckPassword(dummyHash(), password)
			return nil, ErrBadCredentials
		}
		return nil, err
	}
	if !authn.CheckPassword(u.PasswordHash, password) {
		return nil, ErrBadCredentials
	}
	if u.Status != StatusActive {
		return nil, ErrAccountDisabled
	}
	now := s.now()
	u.LastLoginAt = &now
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) UpdateProfile(ctx context.Context, id uint64, in ProfileInput) (*User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Email != nil {
		u.Email = strings.TrimSpace(*in.Email)
	}
	if in.DisplayName != nil {
		u.DisplayName = strings.TrimSpace(*in.DisplayName)
	}
	if in.Bio != nil {
		u.Bio = strings.TrimSpace(*in.Bio)
	}
	if in.AvatarURL != nil {
		u.AvatarURL = strings.TrimSpace(*in.AvatarURL)
	}
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) ChangePassword(ctx context.Context, id uint64, oldPassword, newPassword string) error {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !authn.CheckPassword(u.PasswordHash, oldPassword) {
		return ErrWrongPassword
	}
	hash, err := authn.HashPassword(newPassword)
	if err != nil {
		return err
	}
	u.PasswordHash = hash
	return s.repo.Save(ctx, u)
}

func (s *service) EnsureAdmin(ctx context.Context, username, password, email string) (bool, error) {
	n, err := s.repo.Count(ctx, ListFilter{Role: authn.RoleAdmin})
	if err != nil || n > 0 {
		return false, err
	}
	if len(password) < 8 {
		return false, errs.ErrValidation.WithMessage("bootstrap.admin_password 至少 8 位（首次启动且无管理员时必填）")
	}
	_, err = s.Create(ctx, CreateInput{Username: username, Password: password, Email: email, Role: authn.RoleAdmin})
	return err == nil, err
}

func (s *service) LoadPrincipal(ctx context.Context, userID uint64) (authn.Principal, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return authn.Principal{}, errs.ErrUnauthorized
		}
		return authn.Principal{}, err
	}
	if u.Status != StatusActive {
		return authn.Principal{}, ErrAccountDisabled
	}
	return u.Principal(), nil
}
