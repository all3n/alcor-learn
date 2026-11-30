// Package user manages accounts, roles and profiles.
package user

import (
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
)

// Account statuses.
const (
	StatusActive   = "active"
	StatusDisabled = "disabled"
)

// User is the persisted account.
type User struct {
	ID           uint64 `gorm:"primaryKey"`
	Username     string
	Email        string
	DisplayName  string
	PasswordHash string
	Role         string
	Status       string
	Bio          string
	AvatarURL    string
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TableName pins the table name.
func (User) TableName() string { return "users" }

// Principal converts the user to an auth principal.
func (u *User) Principal() authn.Principal {
	return authn.Principal{UserID: u.ID, Username: u.Username, Role: u.Role}
}

// DTO is the public representation; it never exposes the password hash.
type DTO struct {
	ID          uint64     `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	Bio         string     `json:"bio"`
	AvatarURL   string     `json:"avatar_url"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ToDTO maps a User to its DTO.
func ToDTO(u User) DTO {
	return DTO{
		ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
		Role: u.Role, Status: u.Status, Bio: u.Bio, AvatarURL: u.AvatarURL,
		LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
	}
}
