// Package user manages accounts, roles, extended profiles and family relations.
package user

import (
	"encoding/json"
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
)

// Account statuses.
const (
	StatusActive   = "active"
	StatusDisabled = "disabled"
)

// Learner stages.
const (
	StagePreschool  = "preschool"
	StagePrimary    = "primary"
	StageMiddle     = "middle"
	StageHigh       = "high"
	StageUniversity = "university"
	StageAdult      = "adult"
)

// Family permissions.
const (
	PermissionViewer   = "viewer"
	PermissionGuardian = "guardian"
)

// NoPasswordSentinel marks a managed child account that has no independent login password yet.
const NoPasswordSentinel = "!managed-no-password"

// User is the persisted account.
type User struct {
	ID                 uint64 `gorm:"primaryKey"`
	Username           string
	Email              string
	DisplayName        string
	PasswordHash       string
	Role               string
	Status             string
	Bio                string
	AvatarURL          string
	BirthDate          string
	Age                *int
	LearnerStage       string
	GradeOrTitle       string
	LearningGoal       string
	FocusDomainIDsJSON string
	FocusTopicsJSON    string
	ManagedByUserID    *uint64
	LastLoginAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// TableName pins the table name.
func (User) TableName() string { return "users" }

// HasPassword reports whether the account has a login password configured.
func (u *User) HasPassword() bool {
	return u.PasswordHash != "" && u.PasswordHash != NoPasswordSentinel
}

// Principal converts the user to an auth principal.
func (u *User) Principal() authn.Principal {
	return authn.Principal{UserID: u.ID, ActorID: u.ID, Username: u.Username, Role: u.Role, ActAsPermission: "self"}
}

// Relation links a child/target account with a family guardian or viewer.
type Relation struct {
	ID             uint64 `gorm:"primaryKey"`
	ChildUserID    uint64
	GuardianUserID uint64
	RelationLabel  string
	Permission     string
	CreatedBy      uint64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TableName pins the table name.
func (Relation) TableName() string { return "user_relations" }

// ShareLink allows a guardian or account owner to authorize family members via a URL token.
type ShareLink struct {
	ID                   uint64 `gorm:"primaryKey"`
	Token                string
	TargetUserID         uint64
	CreatedByUserID      uint64
	Permission           string
	DefaultRelationLabel string
	MaxUses              int
	UsedCount            int
	ExpiresAt            time.Time
	RevokedAt            *time.Time
	CreatedAt            time.Time
}

// TableName pins the table name.
func (ShareLink) TableName() string { return "user_share_links" }

// DTO is the public representation; it never exposes the password hash.
type DTO struct {
	ID              uint64     `json:"id"`
	Username        string     `json:"username"`
	Email           string     `json:"email"`
	DisplayName     string     `json:"display_name"`
	Role            string     `json:"role"`
	Status          string     `json:"status"`
	Bio             string     `json:"bio"`
	AvatarURL       string     `json:"avatar_url"`
	BirthDate       string     `json:"birth_date"`
	Age             *int       `json:"age"`
	LearnerStage    string     `json:"learner_stage"`
	GradeOrTitle    string     `json:"grade_or_title"`
	LearningGoal    string     `json:"learning_goal"`
	FocusDomainIDs  []uint64   `json:"focus_domain_ids"`
	FocusTopics     []string   `json:"focus_topics"`
	ManagedByUserID *uint64    `json:"managed_by_user_id"`
	HasPassword     bool       `json:"has_password"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// LinkedAccountDTO describes a linked child or family account from the caller's perspective.
type LinkedAccountDTO struct {
	RelationID    uint64    `json:"relation_id"`
	RelationLabel string    `json:"relation_label"`
	Permission    string    `json:"permission"`
	Direction     string    `json:"direction"` // "child" (caller can switch into User) or "guardian" (User can access caller/child)
	User          DTO       `json:"user"`
	TargetUserID  uint64    `json:"target_user_id"`
	CreatedAt     time.Time `json:"created_at"`
}

// ShareLinkDTO is the public view of a ShareLink.
type ShareLinkDTO struct {
	ID                   uint64     `json:"id"`
	Token                string     `json:"token"`
	TargetUserID         uint64     `json:"target_user_id"`
	TargetDisplayName    string     `json:"target_display_name"`
	TargetUsername       string     `json:"target_username"`
	TargetStage          string     `json:"target_stage"`
	CreatedByUserID      uint64     `json:"created_by_user_id"`
	Permission           string     `json:"permission"`
	DefaultRelationLabel string     `json:"default_relation_label"`
	MaxUses              int        `json:"max_uses"`
	UsedCount            int        `json:"used_count"`
	ExpiresAt            time.Time  `json:"expires_at"`
	RevokedAt            *time.Time `json:"revoked_at"`
	Active               bool       `json:"active"`
	CreatedAt            time.Time  `json:"created_at"`
}

// ToDTO maps a User to its DTO.
func ToDTO(u User) DTO {
	return DTO{
		ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
		Role: u.Role, Status: u.Status, Bio: u.Bio, AvatarURL: u.AvatarURL,
		BirthDate: u.BirthDate, Age: effectiveAge(u.BirthDate, u.Age),
		LearnerStage: defaultStage(u.LearnerStage), GradeOrTitle: u.GradeOrTitle,
		LearningGoal: u.LearningGoal, FocusDomainIDs: decodeUint64Slice(u.FocusDomainIDsJSON),
		FocusTopics: decodeStringSlice(u.FocusTopicsJSON), ManagedByUserID: u.ManagedByUserID,
		HasPassword: u.HasPassword(), LastLoginAt: u.LastLoginAt,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
}

func defaultStage(s string) string {
	if s == "" {
		return StageAdult
	}
	return s
}

func effectiveAge(birthDate string, age *int) *int {
	return effectiveAgeAt(birthDate, age, time.Now())
}

func effectiveAgeAt(birthDate string, age *int, now time.Time) *int {
	if birthDate != "" {
		if t, err := time.Parse(time.DateOnly, birthDate); err == nil {
			years := now.Year() - t.Year()
			if now.Month() < t.Month() || (now.Month() == t.Month() && now.Day() < t.Day()) {
				years--
			}
			if years >= 0 && years <= 130 {
				return &years
			}
		}
	}
	return age
}

func encodeJSONSlice[T any](items []T) string {
	if len(items) == 0 {
		return "[]"
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeUint64Slice(raw string) []uint64 {
	if raw == "" {
		return []uint64{}
	}
	var out []uint64
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []uint64{}
	}
	return out
}

func decodeStringSlice(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}
