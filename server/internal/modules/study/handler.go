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
	mod.practiceRoutes(group)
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

func (mod *Module) practiceRoutes(group *gin.RouterGroup) {
	group.POST("/practices", func(c *gin.Context) {
		var input PracticeInput
		if err := httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.CreatePractice(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, input)
		respond(c, result, err, true)
	})
	group.GET("/practices", func(c *gin.Context) {
		var query listQuery
		if err := httpx.BindQuery(c, &query); err != nil {
			httpx.Fail(c, err)
			return
		}
		items, total, err := mod.svc.Practices(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, query.PointID, query.PageQuery)
		respond(c, httpx.NewPage(items, total, query.PageQuery), err, false)
	})
	group.GET("/practices/:id", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.GetPractice(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id)
		respond(c, result, err, false)
	})
	group.POST("/practices/:id/attempts", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		var input SubmitInput
		if err := httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.Submit(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, input)
		respond(c, result, err, true)
	})
	group.GET("/practices/:id/attempts", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		var query httpx.PageQuery
		if err := httpx.BindQuery(c, &query); err != nil {
			httpx.Fail(c, err)
			return
		}
		items, total, err := mod.svc.Attempts(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, query)
		respond(c, httpx.NewPage(items, total, query), err, false)
	})
	group.PUT("/attempts/:id/self-assessment", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		var input struct {
			Assessments map[string]string `json:"assessments" binding:"required"`
		}
		if err := httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.SelfAssess(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, input.Assessments)
		respond(c, result, err, false)
	})
	group.POST("/attempts/:id/learning-log", func(c *gin.Context) {
		id, err := httpx.PathID(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		var input struct {
			Minutes int `json:"duration_minutes" binding:"required,min=1,max=480"`
		}
		if err := httpx.BindJSON(c, &input); err != nil {
			httpx.Fail(c, err)
			return
		}
		result, err := mod.svc.RecordAttempt(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, input.Minutes)
		respond(c, result, err, false)
	})
}
