// Package module defines the contract every business module implements.
//
// A module is a vertical slice (model → repository → service → handler)
// that owns one bounded context. Modules never import each other's
// repositories; when one needs another's data it declares a small "port"
// interface in its own package, which app wiring satisfies with the other
// module's service. See specs/tasks/0001-project-initialization/design.md.
package module

import "github.com/gin-gonic/gin"

// Routes groups the router by access level. All groups live under /api/v1.
type Routes struct {
	Public *gin.RouterGroup // no authentication
	Authed *gin.RouterGroup // any logged-in, active user
	Admin  *gin.RouterGroup // /api/v1/admin, admin role only
}

// Module is a pluggable feature slice.
type Module interface {
	// Name is a short unique identifier used in logs.
	Name() string
	// RegisterRoutes mounts the module's HTTP handlers.
	RegisterRoutes(r Routes)
}
