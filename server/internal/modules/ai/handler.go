package ai

import (
	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/gin-gonic/gin"
)

type Module struct{ svc *Service }

func NewModule(svc *Service) *Module { return &Module{svc: svc} }
func (*Module) Name() string         { return "ai" }
func (m *Module) RegisterRoutes(routes module.Routes) {
	group := routes.Authed.Group("/ai")
	group.GET("/models", func(c *gin.Context) { httpx.OK(c, m.svc.Models()) })
	group.GET("/context-preview", func(c *gin.Context) {
		result, err := m.svc.Preview(c.Request.Context(), middleware.CurrentPrincipal(c).UserID)
		respond(c, result, err, false)
	})
	group.POST("/generate", func(c *gin.Context) {
		var input GenerateInput
		if err := httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := m.svc.Generate(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, input)
		respond(c, result, err, true)
	})
	group.GET("/artifacts", func(c *gin.Context) {
		var query struct {
			httpx.PageQuery
			Kind string `form:"kind" binding:"omitempty,oneof=personal_report study_plan language_coach custom_analysis"`
		}
		if err := httpx.BindQuery(c, &query); err != nil {
			httpx.Fail(c, err)
			return
		}
		items, total, err := m.svc.List(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, query.Kind, query.PageQuery)
		respond(c, httpx.NewPage(items, total, query.PageQuery), err, false)
	})
	group.GET("/artifacts/:id", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := m.svc.Get(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id)
		respond(c, result, err, false)
	})
	group.DELETE("/artifacts/:id", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if err = m.svc.Delete(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id); err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.NoContent(c)
	})
	group.PUT("/artifacts/:id/plan-items", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		var input struct {
			Index  *int  `json:"index" binding:"required,min=0"`
			Done   *bool `json:"done" binding:"required"`
			Record bool  `json:"record_learning"`
		}
		if err = httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := m.svc.UpdateItem(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, *input.Index, *input.Done, input.Record)
		respond(c, result, err, false)
	})
}
func respond(c *gin.Context, value any, err error, created bool) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if created {
		httpx.Created(c, value)
	} else {
		httpx.OK(c, value)
	}
}
