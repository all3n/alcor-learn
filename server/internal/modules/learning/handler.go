package learning

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module mounts /learning (own logs) and /admin/learning (all logs).
type Module struct{ svc Service }

// NewModule returns the learning module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "learning" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	g := r.Authed.Group("/learning")
	g.GET("/logs", m.list)
	g.POST("/logs", m.create)
	g.GET("/logs/:id", m.get)
	g.PUT("/logs/:id", m.update)
	g.DELETE("/logs/:id", m.delete)
	g.GET("/heatmap", m.heatmap)

	r.Admin.GET("/learning/logs", m.adminList)
}

func (m *Module) list(c *gin.Context) {
	var q ListQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	m.respondList(c, middleware.CurrentPrincipal(c).UserID, q)
}

func (m *Module) adminList(c *gin.Context) {
	var q ListQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	m.respondList(c, 0, q)
}

func (m *Module) respondList(c *gin.Context, ownerID uint64, q ListQuery) {
	logs, total, err := m.svc.List(c.Request.Context(), ownerID, q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(logs, total, q.PageQuery))
}

func (m *Module) create(c *gin.Context) {
	var in LogInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	l, err := m.svc.Create(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, l)
}

func (m *Module) get(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	l, err := m.svc.Get(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, l)
}

func (m *Module) update(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in LogInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	l, err := m.svc.Update(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, l)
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

func (m *Module) heatmap(c *gin.Context) {
	days := 365
	if v := c.Query("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			httpx.Fail(c, errs.ErrBadRequest.WithMessage("无效的 days"))
			return
		}
		days = n
	}
	cells, err := m.svc.Heatmap(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, days)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, cells)
}
