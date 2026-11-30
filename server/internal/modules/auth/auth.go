// Package auth provides login, registration and self-service account APIs.
package auth

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/modules/user"
	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// LoginInput is the login body.
type LoginInput struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password" binding:"required,max=72"`
}

// RegisterInput is the self-registration body.
type RegisterInput struct {
	Username    string `json:"username" binding:"required,min=3,max=64,alphanumunicode"`
	Password    string `json:"password" binding:"required,min=8,max=72"`
	Email       string `json:"email" binding:"omitempty,email,max=128"`
	DisplayName string `json:"display_name" binding:"omitempty,max=64"`
}

// PasswordInput changes the caller's password.
type PasswordInput struct {
	OldPassword string `json:"old_password" binding:"required,max=72"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=72"`
}

// TokenResponse is returned after login / registration.
type TokenResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	User        user.DTO  `json:"user"`
}

// Options configures the auth module.
type Options struct {
	AllowRegister bool
}

// Module implements module.Module.
type Module struct {
	users  user.Service
	tokens *authn.TokenManager
	opts   Options
}

// NewModule returns the auth module.
func NewModule(users user.Service, tokens *authn.TokenManager, opts Options) *Module {
	return &Module{users: users, tokens: tokens, opts: opts}
}

// Name implements module.Module.
func (m *Module) Name() string { return "auth" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	r.Public.POST("/auth/login", m.login)
	r.Public.POST("/auth/register", m.register)
	r.Public.GET("/auth/options", m.options)

	r.Authed.GET("/auth/me", m.me)
	r.Authed.PUT("/auth/profile", m.updateProfile)
	r.Authed.PUT("/auth/password", m.changePassword)
}

func (m *Module) issue(c *gin.Context, u *user.User, created bool) {
	tok, exp, err := m.tokens.Issue(u.Principal())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	resp := TokenResponse{AccessToken: tok, TokenType: "Bearer", ExpiresAt: exp, User: user.ToDTO(*u)}
	if created {
		httpx.Created(c, resp)
		return
	}
	httpx.OK(c, resp)
}

func (m *Module) login(c *gin.Context) {
	var in LoginInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.users.Authenticate(c.Request.Context(), in.Username, in.Password)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	m.issue(c, u, false)
}

func (m *Module) register(c *gin.Context) {
	if !m.opts.AllowRegister {
		httpx.Fail(c, errs.ErrForbidden.WithMessage("系统未开放注册"))
		return
	}
	var in RegisterInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.users.Create(c.Request.Context(), user.CreateInput{
		Username: in.Username, Password: in.Password, Email: in.Email, DisplayName: in.DisplayName,
		Role: authn.RoleLearner,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	m.issue(c, u, true)
}

func (m *Module) options(c *gin.Context) {
	httpx.OK(c, gin.H{"allow_register": m.opts.AllowRegister})
}

func (m *Module) me(c *gin.Context) {
	u, err := m.users.Get(c.Request.Context(), middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, user.ToDTO(*u))
}

func (m *Module) updateProfile(c *gin.Context) {
	var in user.ProfileInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.users.UpdateProfile(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, user.ToDTO(*u))
}

func (m *Module) changePassword(c *gin.Context) {
	var in PasswordInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.users.ChangePassword(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in.OldPassword, in.NewPassword); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
