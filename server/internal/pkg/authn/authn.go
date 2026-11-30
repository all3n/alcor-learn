// Package authn issues and verifies access tokens and hashes passwords.
package authn

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Roles.
const (
	RoleAdmin   = "admin"
	RoleLearner = "learner"
)

// Principal is the authenticated caller (with optional Act-As perspective).
type Principal struct {
	UserID          uint64 `json:"user_id"`           // Effective user ID (self or switched child user)
	ActorID         uint64 `json:"actor_id"`          // Actual logged-in user ID
	Username        string `json:"username"`          // Effective username
	ActorUsername   string `json:"actor_username"`    // Actual logged-in username
	Role            string `json:"role"`              // Actual logged-in user's role
	ActAsPermission string `json:"act_as_permission"` // "self", "guardian", "viewer", or "admin"
}

// IsAdmin reports whether the authenticated actor has the admin role.
func (p Principal) IsAdmin() bool { return p.Role == RoleAdmin }

// IsActingAs reports whether the caller is viewing/operating as a linked user.
func (p Principal) IsActingAs() bool { return p.ActorID != 0 && p.UserID != p.ActorID }

// CanWrite reports whether the caller can mutate data in the current perspective.
func (p Principal) CanWrite() bool {
	return p.ActAsPermission == "" || p.ActAsPermission == "self" || p.ActAsPermission == "guardian" || p.ActAsPermission == "admin"
}

type claims struct {
	Username string `json:"usr"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// TokenManager signs and parses HS256 JWTs.
type TokenManager struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// Issuer is the JWT iss claim.
const Issuer = "alcor-learn"

// NewTokenManager returns a TokenManager.
func NewTokenManager(secret string, ttl time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), ttl: ttl, now: time.Now}
}

// Issue signs a token for p and returns it with its expiry.
func (m *TokenManager) Issue(p Principal) (string, time.Time, error) {
	now := m.now()
	exp := now.Add(m.ttl)
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Username: p.Username,
		Role:     p.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   strconv.FormatUint(p.UserID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	})
	s, err := tok.SignedString(m.secret)
	return s, exp, err
}

// ErrInvalidToken is returned for any malformed, expired or forged token.
var ErrInvalidToken = errors.New("invalid token")

// Parse verifies the token and returns its principal.
func (m *TokenManager) Parse(token string) (Principal, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil {
		return Principal{}, ErrInvalidToken
	}
	id, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil || id == 0 {
		return Principal{}, ErrInvalidToken
	}
	return Principal{UserID: id, ActorID: id, Username: c.Username, ActorUsername: c.Username, Role: c.Role, ActAsPermission: "self"}, nil
}

// HashPassword returns a bcrypt hash.
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword reports whether plain matches hash.
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
