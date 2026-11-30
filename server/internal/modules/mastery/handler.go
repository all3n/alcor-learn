package mastery

import (
	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module mounts /mastery for the current user.
type Module struct{ svc Service }

// NewModule returns the mastery module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "mastery" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	g := r.Authed.Group("/mastery")
	g.GET("", m.list)
	g.GET("/points/:id", m.get)
	g.POST("/assessments", m.assess)
	g.GET("/assessments", m.history)
}

func (m *Module) list(c *gin.Context) {
	var q ListQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := m.svc.List(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) get(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	v, err := m.svc.Get(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, v)
}

func (m *Module) assess(c *gin.Context) {
	var in AssessInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	v, err := m.svc.Assess(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, v)
}

func (m *Module) history(c *gin.Context) {
	var q AssessmentQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	items, total, err := m.svc.History(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(items, total, q.PageQuery))
}
