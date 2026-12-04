package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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
	Username       string   `json:"username" binding:"required,min=3,max=64"`
	Password       string   `json:"password" binding:"required,min=8,max=72"`
	Email          string   `json:"email" binding:"omitempty,email,max=128"`
	DisplayName    string   `json:"display_name" binding:"omitempty,max=64"`
	Role           string   `json:"role" binding:"omitempty,oneof=admin learner"`
	BirthDate      string   `json:"birth_date" binding:"omitempty,max=16"`
	Age            *int     `json:"age" binding:"omitempty,min=0,max=130"`
	LearnerStage   string   `json:"learner_stage" binding:"omitempty,oneof=preschool primary middle high university adult"`
	GradeOrTitle   string   `json:"grade_or_title" binding:"omitempty,max=64"`
	LearningGoal   string   `json:"learning_goal" binding:"omitempty,max=512"`
	FocusDomainIDs []uint64 `json:"focus_domain_ids" binding:"max=50"`
	FocusTopics    []string `json:"focus_topics" binding:"max=20,dive,max=32"`
}

// UpdateInput is an admin partial update. Nil fields are left untouched.
type UpdateInput struct {
	Email          *string  `json:"email" binding:"omitempty,email,max=128"`
	DisplayName    *string  `json:"display_name" binding:"omitempty,max=64"`
	Role           *string  `json:"role" binding:"omitempty,oneof=admin learner"`
	Status         *string  `json:"status" binding:"omitempty,oneof=active disabled"`
	Password       *string  `json:"password" binding:"omitempty,min=8,max=72"`
	Bio            *string  `json:"bio" binding:"omitempty,max=512"`
	AvatarURL      *string  `json:"avatar_url" binding:"omitempty,url,max=255"`
	BirthDate      *string  `json:"birth_date" binding:"omitempty,max=16"`
	Age            *int     `json:"age" binding:"omitempty,min=0,max=130"`
	LearnerStage   *string  `json:"learner_stage" binding:"omitempty,oneof=preschool primary middle high university adult"`
	GradeOrTitle   *string  `json:"grade_or_title" binding:"omitempty,max=64"`
	LearningGoal   *string  `json:"learning_goal" binding:"omitempty,max=512"`
	FocusDomainIDs []uint64 `json:"focus_domain_ids" binding:"omitempty,max=50"`
	FocusTopics    []string `json:"focus_topics" binding:"omitempty,max=20,dive,max=32"`
}

// ProfileInput is a self-service or guardian profile update.
type ProfileInput struct {
	Email          *string  `json:"email" binding:"omitempty,email,max=128"`
	DisplayName    *string  `json:"display_name" binding:"omitempty,max=64"`
	Bio            *string  `json:"bio" binding:"omitempty,max=512"`
	AvatarURL      *string  `json:"avatar_url" binding:"omitempty,max=255"`
	BirthDate      *string  `json:"birth_date" binding:"omitempty,max=16"`
	Age            *int     `json:"age" binding:"omitempty,min=0,max=130"`
	LearnerStage   *string  `json:"learner_stage" binding:"omitempty,oneof=preschool primary middle high university adult"`
	GradeOrTitle   *string  `json:"grade_or_title" binding:"omitempty,max=64"`
	LearningGoal   *string  `json:"learning_goal" binding:"omitempty,max=512"`
	FocusDomainIDs []uint64 `json:"focus_domain_ids" binding:"omitempty,max=50"`
	FocusTopics    []string `json:"focus_topics" binding:"omitempty,max=20,dive,max=32"`
}

// CreateChildInput creates a child/dependent account managed by the caller.
type CreateChildInput struct {
	Username       string   `json:"username" binding:"required,min=3,max=64"`
	Password       string   `json:"password" binding:"omitempty,min=8,max=72"` // optional: empty creates a managed passwordless child account
	DisplayName    string   `json:"display_name" binding:"required,max=64"`
	RelationLabel  string   `json:"relation_label" binding:"omitempty,max=32"`
	BirthDate      string   `json:"birth_date" binding:"omitempty,max=16"`
	Age            *int     `json:"age" binding:"omitempty,min=0,max=130"`
	LearnerStage   string   `json:"learner_stage" binding:"omitempty,oneof=preschool primary middle high university adult"`
	GradeOrTitle   string   `json:"grade_or_title" binding:"omitempty,max=64"`
	LearningGoal   string   `json:"learning_goal" binding:"omitempty,max=512"`
	FocusDomainIDs []uint64 `json:"focus_domain_ids" binding:"max=50"`
	FocusTopics    []string `json:"focus_topics" binding:"max=20,dive,max=32"`
}

// UpdateChildInput updates a child account by its guardian.
type UpdateChildInput struct {
	ProfileInput
	Password      *string `json:"password" binding:"omitempty,min=8,max=72"`
	RelationLabel *string `json:"relation_label" binding:"omitempty,max=32"`
}

// CreateShareLinkInput creates a family authorization share link.
type CreateShareLinkInput struct {
	TargetUserID         uint64 `json:"target_user_id"` // 0 defaults to caller's current user ID
	Permission           string `json:"permission" binding:"required,oneof=viewer guardian"`
	DefaultRelationLabel string `json:"default_relation_label" binding:"omitempty,max=32"`
	MaxUses              int    `json:"max_uses" binding:"min=0,max=100"`
	ExpiresInHours       int    `json:"expires_in_hours" binding:"min=0,max=720"`
}

// AcceptShareLinkInput accepts a family authorization share link.
type AcceptShareLinkInput struct {
	Token         string `json:"token" binding:"required,max=128"`
	RelationLabel string `json:"relation_label" binding:"omitempty,max=32"`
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
	ResolveActAs(ctx context.Context, actor authn.Principal, targetUserID uint64) (authn.Principal, error)

	// Family & child accounts
	CreateChild(ctx context.Context, guardianID uint64, in CreateChildInput) (*User, *Relation, error)
	UpdateChild(ctx context.Context, guardianID, childID uint64, in UpdateChildInput) (*User, error)
	ListLinkedAccounts(ctx context.Context, userID uint64) ([]LinkedAccountDTO, error)
	RemoveRelation(ctx context.Context, actorID, relationID uint64) error

	// Share links
	CreateShareLink(ctx context.Context, actorID uint64, in CreateShareLinkInput) (*ShareLinkDTO, error)
	ListShareLinks(ctx context.Context, actorID uint64) ([]ShareLinkDTO, error)
	PreviewShareLink(ctx context.Context, token string) (*ShareLinkDTO, error)
	AcceptShareLink(ctx context.Context, actorID uint64, in AcceptShareLinkInput) (*LinkedAccountDTO, error)
	RevokeShareLink(ctx context.Context, actorID, linkID uint64) error
}

// Errors.
var (
	ErrUsernameTaken    = errs.ErrConflict.WithMessage("用户名已存在")
	ErrInvalidUsername  = errs.ErrValidation.WithMessage("用户名仅支持字母、数字、中文、下划线与连字符")
	ErrBadCredentials   = errs.ErrUnauthorized.WithMessage("用户名或密码错误")
	ErrAccountDisabled  = errs.ErrForbidden.WithMessage("账号已被禁用")
	ErrNoPasswordSet    = errs.ErrForbidden.WithMessage("该子账号尚未设置独立登录密码，请由家长账号登录后切换视角或设置密码")
	ErrLastAdmin        = errs.ErrConflict.WithMessage("至少需要保留一个启用的管理员")
	ErrSelfOperation    = errs.ErrConflict.WithMessage("不能对自己执行该操作")
	ErrWrongPassword    = errs.ErrValidation.WithMessage("原密码错误")
	ErrInvalidBirthDate = errs.ErrValidation.WithMessage("出生日期格式应为 YYYY-MM-DD")
	ErrNotGuardian      = errs.ErrForbidden.WithMessage("无权管理该关联用户")
	ErrNotLinked        = errs.ErrForbidden.WithMessage("未授权访问该关联用户视角")
	ErrShareLinkExpired = errs.ErrConflict.WithMessage("分享链接已过期、已撤销或已达使用次数上限")
	ErrSelfShareLink    = errs.ErrConflict.WithMessage("不能接受指向自己的分享链接")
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

func validateUsername(s string) error {
	if len(s) < 3 || len(s) > 64 {
		return ErrInvalidUsername
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r > 127 {
			continue
		}
		return ErrInvalidUsername
	}
	return nil
}

func validateBirthDate(s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return ErrInvalidBirthDate
	}
	return nil
}

func (s *service) Create(ctx context.Context, in CreateInput) (*User, error) {
	username := strings.TrimSpace(in.Username)
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if err := validateBirthDate(strings.TrimSpace(in.BirthDate)); err != nil {
		return nil, err
	}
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
	stage := in.LearnerStage
	if stage == "" {
		stage = StageAdult
	}
	u := &User{
		Username: username, Email: strings.TrimSpace(in.Email), DisplayName: display,
		PasswordHash: hash, Role: role, Status: StatusActive,
		BirthDate: strings.TrimSpace(in.BirthDate), Age: in.Age,
		LearnerStage: stage, GradeOrTitle: strings.TrimSpace(in.GradeOrTitle),
		LearningGoal:       strings.TrimSpace(in.LearningGoal),
		FocusDomainIDsJSON: encodeJSONSlice(in.FocusDomainIDs),
		FocusTopicsJSON:    encodeJSONSlice(in.FocusTopics),
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) Update(ctx context.Context, actorID, id uint64, in UpdateInput) (*User, error) {
	if in.BirthDate != nil {
		if err := validateBirthDate(strings.TrimSpace(*in.BirthDate)); err != nil {
			return nil, err
		}
	}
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
		applyProfileFields(u, ProfileInput{
			Bio: in.Bio, AvatarURL: in.AvatarURL, BirthDate: in.BirthDate,
			Age: in.Age, LearnerStage: in.LearnerStage, GradeOrTitle: in.GradeOrTitle,
			LearningGoal: in.LearningGoal, FocusDomainIDs: in.FocusDomainIDs, FocusTopics: in.FocusTopics,
		})
		out = u
		return s.repo.Save(ctx, u)
	})
	return out, err
}

func applyProfileFields(u *User, in ProfileInput) {
	if in.Email != nil {
		u.Email = strings.TrimSpace(*in.Email)
	}
	if in.DisplayName != nil {
		if d := strings.TrimSpace(*in.DisplayName); d != "" {
			u.DisplayName = d
		}
	}
	if in.Bio != nil {
		u.Bio = strings.TrimSpace(*in.Bio)
	}
	if in.AvatarURL != nil {
		u.AvatarURL = strings.TrimSpace(*in.AvatarURL)
	}
	if in.BirthDate != nil {
		u.BirthDate = strings.TrimSpace(*in.BirthDate)
	}
	if in.Age != nil {
		u.Age = in.Age
	}
	if in.LearnerStage != nil {
		u.LearnerStage = strings.TrimSpace(*in.LearnerStage)
	}
	if in.GradeOrTitle != nil {
		u.GradeOrTitle = strings.TrimSpace(*in.GradeOrTitle)
	}
	if in.LearningGoal != nil {
		u.LearningGoal = strings.TrimSpace(*in.LearningGoal)
	}
	if in.FocusDomainIDs != nil {
		u.FocusDomainIDsJSON = encodeJSONSlice(in.FocusDomainIDs)
	}
	if in.FocusTopics != nil {
		u.FocusTopicsJSON = encodeJSONSlice(in.FocusTopics)
	}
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
			_ = authn.CheckPassword(dummyHash(), password)
			return nil, ErrBadCredentials
		}
		return nil, err
	}
	if !u.HasPassword() {
		_ = authn.CheckPassword(dummyHash(), password)
		return nil, ErrNoPasswordSet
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
	if in.BirthDate != nil {
		if err := validateBirthDate(strings.TrimSpace(*in.BirthDate)); err != nil {
			return nil, err
		}
	}
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	applyProfileFields(u, in)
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
	if u.HasPassword() && !authn.CheckPassword(u.PasswordHash, oldPassword) {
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

// ResolveActAs checks whether actor is allowed to switch perspective into targetUserID.
func (s *service) ResolveActAs(ctx context.Context, actor authn.Principal, targetUserID uint64) (authn.Principal, error) {
	if targetUserID == 0 || targetUserID == actor.ActorID {
		return actor, nil
	}
	target, err := s.repo.FindByID(ctx, targetUserID)
	if err != nil {
		return authn.Principal{}, err
	}
	if target.Status != StatusActive {
		return authn.Principal{}, ErrAccountDisabled
	}
	perm := ""
	if rel, err := s.repo.FindRelation(ctx, targetUserID, actor.ActorID); err == nil {
		perm = rel.Permission
	} else if actor.IsAdmin() {
		perm = "admin"
	} else {
		return authn.Principal{}, ErrNotLinked
	}
	return authn.Principal{
		UserID:          target.ID,
		ActorID:         actor.ActorID,
		Username:        target.Username,
		ActorUsername:   actor.ActorUsername,
		Role:            actor.Role,
		ActAsPermission: perm,
	}, nil
}

// ---- family & child accounts ----

func (s *service) CreateChild(ctx context.Context, guardianID uint64, in CreateChildInput) (*User, *Relation, error) {
	username := strings.TrimSpace(in.Username)
	if err := validateUsername(username); err != nil {
		return nil, nil, err
	}
	if err := validateBirthDate(strings.TrimSpace(in.BirthDate)); err != nil {
		return nil, nil, err
	}
	var child *User
	var rel *Relation
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.repo.FindByUsername(ctx, username); err == nil {
			return ErrUsernameTaken
		} else if !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		hash := NoPasswordSentinel
		if strings.TrimSpace(in.Password) != "" {
			var err error
			hash, err = authn.HashPassword(in.Password)
			if err != nil {
				return err
			}
		}
		stage := in.LearnerStage
		if stage == "" {
			stage = StagePrimary
		}
		display := strings.TrimSpace(in.DisplayName)
		if display == "" {
			display = username
		}
		u := &User{
			Username:           username,
			DisplayName:        display,
			PasswordHash:       hash,
			Role:               authn.RoleLearner,
			Status:             StatusActive,
			BirthDate:          strings.TrimSpace(in.BirthDate),
			Age:                in.Age,
			LearnerStage:       stage,
			GradeOrTitle:       strings.TrimSpace(in.GradeOrTitle),
			LearningGoal:       strings.TrimSpace(in.LearningGoal),
			FocusDomainIDsJSON: encodeJSONSlice(in.FocusDomainIDs),
			FocusTopicsJSON:    encodeJSONSlice(in.FocusTopics),
			ManagedByUserID:    &guardianID,
		}
		if err := s.repo.Create(ctx, u); err != nil {
			return err
		}
		label := strings.TrimSpace(in.RelationLabel)
		if label == "" {
			label = "父母/监护人"
		}
		r := &Relation{
			ChildUserID:    u.ID,
			GuardianUserID: guardianID,
			RelationLabel:  label,
			Permission:     PermissionGuardian,
			CreatedBy:      guardianID,
		}
		if err := s.repo.UpsertRelation(ctx, r); err != nil {
			return err
		}
		child = u
		rel = r
		return nil
	})
	return child, rel, err
}

func (s *service) canManageTarget(ctx context.Context, actorID, targetUserID uint64) (bool, error) {
	if actorID == targetUserID {
		return true, nil
	}
	actor, err := s.repo.FindByID(ctx, actorID)
	if err != nil {
		return false, err
	}
	if actor.Role == authn.RoleAdmin {
		return true, nil
	}
	rel, err := s.repo.FindRelation(ctx, targetUserID, actorID)
	if err != nil {
		if errors.Is(err, ErrRelationNotFound) {
			return false, nil
		}
		return false, err
	}
	return rel.Permission == PermissionGuardian, nil
}

func (s *service) UpdateChild(ctx context.Context, guardianID, childID uint64, in UpdateChildInput) (*User, error) {
	ok, err := s.canManageTarget(ctx, guardianID, childID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotGuardian
	}
	if in.BirthDate != nil {
		if err := validateBirthDate(strings.TrimSpace(*in.BirthDate)); err != nil {
			return nil, err
		}
	}
	var out *User
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		u, err := s.repo.FindByID(ctx, childID)
		if err != nil {
			return err
		}
		applyProfileFields(u, in.ProfileInput)
		if in.Password != nil && strings.TrimSpace(*in.Password) != "" {
			hash, err := authn.HashPassword(*in.Password)
			if err != nil {
				return err
			}
			u.PasswordHash = hash
		}
		if err := s.repo.Save(ctx, u); err != nil {
			return err
		}
		if in.RelationLabel != nil && strings.TrimSpace(*in.RelationLabel) != "" && guardianID != childID {
			if rel, err := s.repo.FindRelation(ctx, childID, guardianID); err == nil {
				rel.RelationLabel = strings.TrimSpace(*in.RelationLabel)
				if err := s.repo.UpsertRelation(ctx, rel); err != nil {
					return err
				}
			}
		}
		out = u
		return nil
	})
	return out, err
}

func (s *service) ListLinkedAccounts(ctx context.Context, userID uint64) ([]LinkedAccountDTO, error) {
	asGuardian, err := s.repo.ListRelationsByGuardian(ctx, userID)
	if err != nil {
		return nil, err
	}
	asChild, err := s.repo.ListRelationsByChild(ctx, userID)
	if err != nil {
		return nil, err
	}
	idSet := map[uint64]bool{}
	var childIDs []uint64
	for _, r := range asGuardian {
		idSet[r.ChildUserID] = true
		if r.Permission == PermissionGuardian {
			childIDs = append(childIDs, r.ChildUserID)
		}
	}
	for _, r := range asChild {
		idSet[r.GuardianUserID] = true
	}
	// Also load other family members authorized on the children that userID manages as guardian.
	var coGuardianRels []Relation
	for _, cid := range childIDs {
		rels, err := s.repo.ListRelationsByChild(ctx, cid)
		if err != nil {
			return nil, err
		}
		for _, r := range rels {
			if r.GuardianUserID != userID {
				idSet[r.GuardianUserID] = true
				coGuardianRels = append(coGuardianRels, r)
			}
		}
	}

	ids := make([]uint64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	users, err := s.repo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uint64]User, len(users))
	for _, u := range users {
		userMap[u.ID] = u
	}

	out := make([]LinkedAccountDTO, 0, len(asGuardian)+len(asChild)+len(coGuardianRels))
	for _, r := range asGuardian {
		u, ok := userMap[r.ChildUserID]
		if !ok {
			continue
		}
		out = append(out, LinkedAccountDTO{
			RelationID:    r.ID,
			RelationLabel: r.RelationLabel,
			Permission:    r.Permission,
			Direction:     "child",
			User:          ToDTO(u),
			TargetUserID:  r.ChildUserID,
			CreatedAt:     r.CreatedAt,
		})
	}
	for _, r := range asChild {
		u, ok := userMap[r.GuardianUserID]
		if !ok {
			continue
		}
		out = append(out, LinkedAccountDTO{
			RelationID:    r.ID,
			RelationLabel: r.RelationLabel,
			Permission:    r.Permission,
			Direction:     "guardian",
			User:          ToDTO(u),
			TargetUserID:  r.ChildUserID,
			CreatedAt:     r.CreatedAt,
		})
	}
	for _, r := range coGuardianRels {
		u, ok := userMap[r.GuardianUserID]
		if !ok {
			continue
		}
		out = append(out, LinkedAccountDTO{
			RelationID:    r.ID,
			RelationLabel: r.RelationLabel,
			Permission:    r.Permission,
			Direction:     "guardian",
			User:          ToDTO(u),
			TargetUserID:  r.ChildUserID,
			CreatedAt:     r.CreatedAt,
		})
	}
	return out, nil
}

func (s *service) RemoveRelation(ctx context.Context, actorID, relationID uint64) error {
	rel, err := s.repo.FindRelationByID(ctx, relationID)
	if err != nil {
		return err
	}
	if rel.GuardianUserID != actorID && rel.ChildUserID != actorID {
		ok, err := s.canManageTarget(ctx, actorID, rel.ChildUserID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNotGuardian
		}
	}
	return s.repo.DeleteRelation(ctx, relationID)
}

// ---- share links ----

func generateToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *service) toShareLinkDTO(link ShareLink, target User) ShareLinkDTO {
	now := s.now()
	active := link.RevokedAt == nil && now.Before(link.ExpiresAt) && (link.MaxUses == 0 || link.UsedCount < link.MaxUses)
	return ShareLinkDTO{
		ID:                   link.ID,
		Token:                link.Token,
		TargetUserID:         link.TargetUserID,
		TargetDisplayName:    target.DisplayName,
		TargetUsername:       target.Username,
		TargetStage:          defaultStage(target.LearnerStage),
		CreatedByUserID:      link.CreatedByUserID,
		Permission:           link.Permission,
		DefaultRelationLabel: link.DefaultRelationLabel,
		MaxUses:              link.MaxUses,
		UsedCount:            link.UsedCount,
		ExpiresAt:            link.ExpiresAt,
		RevokedAt:            link.RevokedAt,
		Active:               active,
		CreatedAt:            link.CreatedAt,
	}
}

func (s *service) CreateShareLink(ctx context.Context, actorID uint64, in CreateShareLinkInput) (*ShareLinkDTO, error) {
	targetID := in.TargetUserID
	if targetID == 0 {
		targetID = actorID
	}
	ok, err := s.canManageTarget(ctx, actorID, targetID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotGuardian
	}
	target, err := s.repo.FindByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	tok, err := generateToken()
	if err != nil {
		return nil, err
	}
	hours := in.ExpiresInHours
	if hours <= 0 {
		hours = 72
	}
	maxUses := in.MaxUses
	if maxUses <= 0 {
		maxUses = 5
	}
	label := strings.TrimSpace(in.DefaultRelationLabel)
	if label == "" {
		label = "家人"
	}
	link := &ShareLink{
		Token:                tok,
		TargetUserID:         targetID,
		CreatedByUserID:      actorID,
		Permission:           in.Permission,
		DefaultRelationLabel: label,
		MaxUses:              maxUses,
		UsedCount:            0,
		ExpiresAt:            s.now().Add(time.Duration(hours) * time.Hour),
	}
	if err := s.repo.CreateShareLink(ctx, link); err != nil {
		return nil, err
	}
	dto := s.toShareLinkDTO(*link, *target)
	return &dto, nil
}

func (s *service) ListShareLinks(ctx context.Context, actorID uint64) ([]ShareLinkDTO, error) {
	targetIDs := []uint64{actorID}
	rels, err := s.repo.ListRelationsByGuardian(ctx, actorID)
	if err != nil {
		return nil, err
	}
	for _, r := range rels {
		if r.Permission == PermissionGuardian {
			targetIDs = append(targetIDs, r.ChildUserID)
		}
	}
	links, err := s.repo.ListShareLinks(ctx, targetIDs)
	if err != nil {
		return nil, err
	}
	users, err := s.repo.FindByIDs(ctx, targetIDs)
	if err != nil {
		return nil, err
	}
	userMap := make(map[uint64]User, len(users))
	for _, u := range users {
		userMap[u.ID] = u
	}
	out := make([]ShareLinkDTO, 0, len(links))
	for _, l := range links {
		out = append(out, s.toShareLinkDTO(l, userMap[l.TargetUserID]))
	}
	return out, nil
}

func (s *service) PreviewShareLink(ctx context.Context, token string) (*ShareLinkDTO, error) {
	link, err := s.repo.FindShareLinkByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, err
	}
	target, err := s.repo.FindByID(ctx, link.TargetUserID)
	if err != nil {
		return nil, err
	}
	dto := s.toShareLinkDTO(*link, *target)
	return &dto, nil
}

func (s *service) AcceptShareLink(ctx context.Context, actorID uint64, in AcceptShareLinkInput) (*LinkedAccountDTO, error) {
	var out *LinkedAccountDTO
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		link, err := s.repo.FindShareLinkByToken(ctx, strings.TrimSpace(in.Token))
		if err != nil {
			return err
		}
		target, err := s.repo.FindByID(ctx, link.TargetUserID)
		if err != nil {
			return err
		}
		dto := s.toShareLinkDTO(*link, *target)
		if !dto.Active {
			return ErrShareLinkExpired
		}
		if link.TargetUserID == actorID {
			return ErrSelfShareLink
		}
		label := strings.TrimSpace(in.RelationLabel)
		if label == "" {
			label = link.DefaultRelationLabel
		}
		if label == "" {
			label = "家人"
		}
		rel := &Relation{
			ChildUserID:    link.TargetUserID,
			GuardianUserID: actorID,
			RelationLabel:  label,
			Permission:     link.Permission,
			CreatedBy:      link.CreatedByUserID,
		}
		if err := s.repo.UpsertRelation(ctx, rel); err != nil {
			return err
		}
		link.UsedCount++
		if err := s.repo.SaveShareLink(ctx, link); err != nil {
			return err
		}
		out = &LinkedAccountDTO{
			RelationID:    rel.ID,
			RelationLabel: rel.RelationLabel,
			Permission:    rel.Permission,
			Direction:     "child",
			User:          ToDTO(*target),
			TargetUserID:  target.ID,
			CreatedAt:     rel.CreatedAt,
		}
		return nil
	})
	return out, err
}

func (s *service) RevokeShareLink(ctx context.Context, actorID, linkID uint64) error {
	link, err := s.repo.FindShareLinkByID(ctx, linkID)
	if err != nil {
		return err
	}
	ok, err := s.canManageTarget(ctx, actorID, link.TargetUserID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotGuardian
	}
	now := s.now()
	link.RevokedAt = &now
	return s.repo.SaveShareLink(ctx, link)
}
