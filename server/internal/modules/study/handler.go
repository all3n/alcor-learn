package study

import (
	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/gin-gonic/gin"
)

type Module struct{ svc *Service }

func NewModule(svc *Service) *Module { return &Module{svc: svc} }
func (*Module) Name() string         { return "study" }

type listQuery struct {
	httpx.PageQuery
	PointID uint64 `form:"point_id"`
}

func respond(c *gin.Context, result any, err error, created bool) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if created {
		httpx.Created(c, result)
	} else {
		httpx.OK(c, result)
	}
}
func (mod *Module) RegisterRoutes(routes module.Routes) {
	group := routes.Authed.Group("/study")
	group.POST("/lessons", func(c *gin.Context) {
		var input LessonInput
		if err := httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.CreateLesson(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, input)
		respond(c, result, err, true)
	})
	group.GET("/lessons", func(c *gin.Context) {
		var query listQuery
		if err := httpx.BindQuery(c, &query); err != nil {
			httpx.Fail(c, err)
			return
		}
		items, total, err := mod.svc.Lessons(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, query.PointID, query.PageQuery)
		respond(c, httpx.NewPage(items, total, query.PageQuery), err, false)
	})
	group.GET("/lessons/:id", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.GetLesson(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id)
		respond(c, result, err, false)
	})
}
