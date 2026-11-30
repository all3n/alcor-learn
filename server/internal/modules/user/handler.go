package user

import (
	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module exposes admin user management under /admin/users.
type Module struct{ svc Service }

// NewModule returns the user module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "user" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	g := r.Admin.Group("/users")
	g.GET("", m.list)
	g.POST("", m.create)
	g.GET("/:id", m.get)
	g.PUT("/:id", m.update)
	g.DELETE("/:id", m.delete)
}

func (m *Module) list(c *gin.Context) {
	var q ListQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	users, total, err := m.svc.List(c.Request.Context(), q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(httpx.MapSlice(users, ToDTO), total, q.PageQuery))
}

func (m *Module) create(c *gin.Context) {
	var in CreateInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.svc.Create(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, ToDTO(*u))
}

func (m *Module) get(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.svc.Get(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ToDTO(*u))
}

func (m *Module) update(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in UpdateInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.svc.Update(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ToDTO(*u))
}

func (m *Module) delete(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.Delete(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
