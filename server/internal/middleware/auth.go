package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

const principalKey = "principal"

// PrincipalLoader re-reads the caller on each request so that role changes
// and account disabling take effect immediately, not at token expiry.
type PrincipalLoader interface {
	LoadPrincipal(ctx context.Context, userID uint64) (authn.Principal, error)
}

// Authenticate requires a valid Bearer token belonging to an active user.
func Authenticate(tokens *authn.TokenManager, loader PrincipalLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || raw == "" {
			httpx.Fail(c, errs.ErrUnauthorized)
			return
		}
		claimed, err := tokens.Parse(raw)
		if err != nil {
			httpx.Fail(c, errs.ErrUnauthorized)
			return
		}
		p, err := loader.LoadPrincipal(c.Request.Context(), claimed.UserID)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

// RequireAdmin must run after Authenticate.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !CurrentPrincipal(c).IsAdmin() {
			httpx.Fail(c, errs.ErrForbidden)
			return
		}
		c.Next()
	}
}

// CurrentPrincipal returns the authenticated caller (zero value if none).
func CurrentPrincipal(c *gin.Context) authn.Principal {
	p, _ := c.Get(principalKey)
	pr, _ := p.(authn.Principal)
	return pr
}
