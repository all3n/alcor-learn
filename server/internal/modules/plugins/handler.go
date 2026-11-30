package plugins

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

type Module struct{ service Service }

func NewModule(service Service) *Module { return &Module{service: service} }
func (m *Module) Name() string          { return "plugins" }
func (m *Module) RegisterRoutes(routes module.Routes) {
	group := routes.Admin.Group("/plugins")
	group.GET("", m.list)
	group.POST("/install", m.install)
	group.GET("/:plugin_id", m.get)
	group.DELETE("/:plugin_id", m.uninstall)
	group.POST("/:plugin_id/check-updates", m.checkUpdates)
	group.POST("/:plugin_id/upgrade", m.upgrade)
	group.POST("/:plugin_id/rollback", m.rollback)
	group.POST("/:plugin_id/enable", m.enable)
	group.POST("/:plugin_id/disable", m.disable)
	group.PUT("/:plugin_id/policy", m.policy)
	group.GET("/:plugin_id/operations", m.operations)
}
func (m *Module) list(c *gin.Context) {
	values, err := m.service.List(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, values)
}
func (m *Module) get(c *gin.Context) {
	value, err := m.service.Get(c.Request.Context(), c.Param("plugin_id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}

type installInput struct {
	Registry string `json:"registry" binding:"required,max=128"`
	PluginID string `json:"plugin_id" binding:"required,max=128"`
	Version  string `json:"version" binding:"required,max=32"`
	Approve  bool   `json:"approve"`
}

func (m *Module) install(c *gin.Context) {
	var input installInput
	if err := httpx.BindJSON(c, &input); err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.service.InstallFromRegistry(c.Request.Context(), input.Registry, input.PluginID, input.Version, input.Approve, middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, value)
}

type upgradeInput struct {
	Registry string `json:"registry" binding:"required,max=128"`
	Version  string `json:"version" binding:"required,max=32"`
	Approve  bool   `json:"approve"`
}

func (m *Module) upgrade(c *gin.Context) {
	var input upgradeInput
	if err := httpx.BindJSON(c, &input); err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.service.InstallFromRegistry(c.Request.Context(), input.Registry, c.Param("plugin_id"), input.Version, input.Approve, middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}
func (m *Module) checkUpdates(c *gin.Context) {
	entry, available, err := m.service.CheckUpdate(c.Request.Context(), c.Param("plugin_id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, gin.H{"available": available, "update": entry})
}
func (m *Module) rollback(c *gin.Context) {
	value, err := m.service.Rollback(c.Request.Context(), c.Param("plugin_id"), middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}
func (m *Module) enable(c *gin.Context)  { m.setEnabled(c, true) }
func (m *Module) disable(c *gin.Context) { m.setEnabled(c, false) }
func (m *Module) setEnabled(c *gin.Context, enabled bool) {
	value, err := m.service.SetEnabled(c.Request.Context(), c.Param("plugin_id"), enabled)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}
func (m *Module) policy(c *gin.Context) {
	var input struct {
		Policy string `json:"policy" binding:"required,oneof=manual patch minor"`
	}
	if err := httpx.BindJSON(c, &input); err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.service.SetUpdatePolicy(c.Request.Context(), c.Param("plugin_id"), input.Policy)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}
func (m *Module) operations(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	values, err := m.service.Operations(c.Request.Context(), c.Param("plugin_id"), limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, values)
}
func (m *Module) uninstall(c *gin.Context) {
	if err := m.service.Uninstall(c.Request.Context(), c.Param("plugin_id"), middleware.CurrentPrincipal(c).UserID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
