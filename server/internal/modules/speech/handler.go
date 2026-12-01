package speech

import (
	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/gin-gonic/gin"
)

type Module struct{ service *Service }

func NewModule(service *Service) *Module { return &Module{service} }
func (*Module) Name() string             { return "speech" }
func (module *Module) RegisterRoutes(routes module.Routes) {
	group := routes.Authed.Group("/speech")
	group.GET("/providers", func(ctx *gin.Context) {
		result, err := module.service.Providers(ctx.Request.Context(), middleware.CurrentPrincipal(ctx).UserID, ctx.Query("language_code"))
		if err != nil {
			httpx.Fail(ctx, err)
			return
		}
		httpx.OK(ctx, result)
	})
	group.GET("/preferences/:language", func(ctx *gin.Context) {
		result, err := module.service.Preference(ctx.Request.Context(), middleware.CurrentPrincipal(ctx).UserID, ctx.Param("language"))
		if err != nil {
			httpx.Fail(ctx, err)
			return
		}
		httpx.OK(ctx, result)
	})
	group.PUT("/preferences/:language", func(ctx *gin.Context) {
		var input Preference
		if err := httpx.BindJSON(ctx, &input); err != nil {
			httpx.Fail(ctx, err)
			return
		}
		result, err := module.service.SavePreference(ctx.Request.Context(), middleware.CurrentPrincipal(ctx).UserID, ctx.Param("language"), input)
		if err != nil {
			httpx.Fail(ctx, err)
			return
		}
		httpx.OK(ctx, result)
	})
	group.POST("/synthesize", func(ctx *gin.Context) {
		var input Input
		if err := httpx.BindJSON(ctx, &input); err != nil {
			httpx.Fail(ctx, err)
			return
		}
		audio, err := module.service.Synthesize(ctx.Request.Context(), middleware.CurrentPrincipal(ctx).UserID, input)
		if err != nil {
			httpx.Fail(ctx, err)
			return
		}
		ctx.Header("Cache-Control", "no-store")
		ctx.Header("X-Content-Type-Options", "nosniff")
		ctx.Data(200, audio.MIME, audio.Data)
	})
}
