package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/pkg/authn"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

const principalKey = "principal"

// ActAsHeader allows an authenticated guardian/viewer to switch perspective to a linked user.
const ActAsHeader = "X-Act-As-User"

// PrincipalLoader re-reads the caller on each request so that role changes
// and account disabling take effect immediately, not at token expiry.
type PrincipalLoader interface {
	LoadPrincipal(ctx context.Context, userID uint64) (authn.Principal, error)
	ResolveActAs(ctx context.Context, actor authn.Principal, targetUserID uint64) (authn.Principal, error)
}

// Authenticate requires a valid Bearer token belonging to an active user,
// and optionally resolves an X-Act-As-User perspective header.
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
		if rawActAs := strings.TrimSpace(c.GetHeader(ActAsHeader)); rawActAs != "" {
			targetID, err := strconv.ParseUint(rawActAs, 10, 64)
			if err != nil || targetID == 0 {
				httpx.Fail(c, errs.ErrBadRequest.WithMessage("无效的 X-Act-As-User"))
				return
			}
			p, err = loader.ResolveActAs(c.Request.Context(), p, targetID)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			// Read-only viewer perspective cannot mutate target user's data.
			if !p.CanWrite() && !isReadOnlyMethod(c.Request.Method) && !isFamilySelfAction(c.Request.URL.Path) {
				httpx.Fail(c, errs.ErrForbidden.WithMessage("当前为陪伴只读视角，无权修改该用户的数据"))
				return
			}
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

func isReadOnlyMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

// isFamilySelfAction allows the actor to accept a share link or manage their own relation even if header is set.
func isFamilySelfAction(path string) bool {
	return strings.HasPrefix(path, "/api/v1/family/shares/accept")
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
