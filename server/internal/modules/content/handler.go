package content

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

type LearningLogCreator interface {
	CreateFromContent(context.Context, uint64, Item, []uint64, int) (any, error)
}
type Module struct {
	service Service
	logs    LearningLogCreator
}

func NewModule(service Service, logs LearningLogCreator) *Module {
	return &Module{service: service, logs: logs}
}
func (m *Module) Name() string { return "content" }
func (m *Module) RegisterRoutes(routes module.Routes) {
	group := routes.Authed.Group("/content")
	group.GET("/channels", m.channels)
	group.GET("/items", m.items)
	group.GET("/items/:id", m.item)
	group.POST("/items/:id/create-log", m.createLog)
	admin := routes.Admin.Group("/content")
	admin.GET("/channels", m.adminChannels)
	admin.POST("/channels", m.createChannel)
	admin.PUT("/channels/:id", m.updateChannel)
	admin.DELETE("/channels/:id", m.deleteChannel)
	admin.POST("/channels/:id/sync", m.sync)
	admin.GET("/sync-runs", m.runs)
}
func (m *Module) channels(c *gin.Context) {
	values, err := m.service.ListChannels(c.Request.Context(), true)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, values)
}
func (m *Module) adminChannels(c *gin.Context) {
	values, err := m.service.ListChannels(c.Request.Context(), false)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, values)
}

type itemQuery struct {
	httpx.PageQuery
	ChannelID   uint64 `form:"channel_id"`
	Topic       string `form:"topic" binding:"omitempty,max=64"`
	ContentType string `form:"content_type" binding:"omitempty,max=32"`
	Language    string `form:"language" binding:"omitempty,max=16"`
	Keyword     string `form:"keyword" binding:"omitempty,max=128"`
}

func (m *Module) items(c *gin.Context) {
	var query itemQuery
	if err := httpx.BindQuery(c, &query); err != nil {
		httpx.Fail(c, err)
		return
	}
	values, total, err := m.service.ListItems(c.Request.Context(), ItemQuery{ChannelID: query.ChannelID, Topic: query.Topic, ContentType: query.ContentType, Language: query.Language, Keyword: query.Keyword, Offset: query.Offset(), Limit: query.Limit()})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(values, total, query.PageQuery))
}
func (m *Module) item(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.service.GetItem(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}
func (m *Module) createLog(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var input struct {
		PointIDs        []uint64 `json:"point_ids" binding:"max=50"`
		DurationMinutes int      `json:"duration_minutes" binding:"min=0,max=1440"`
	}
	if err := httpx.BindJSON(c, &input); err != nil {
		httpx.Fail(c, err)
		return
	}
	item, err := m.service.GetItem(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.logs.CreateFromContent(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, item, input.PointIDs, input.DurationMinutes)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, value)
}
func (m *Module) createChannel(c *gin.Context) {
	var input ChannelInput
	if err := httpx.BindJSON(c, &input); err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.service.CreateChannel(c.Request.Context(), input)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, value)
}
func (m *Module) updateChannel(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var input ChannelInput
	if err := httpx.BindJSON(c, &input); err != nil {
		httpx.Fail(c, err)
		return
	}
	value, err := m.service.UpdateChannel(c.Request.Context(), id, input)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, value)
}
func (m *Module) deleteChannel(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.service.DeleteChannel(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
func (m *Module) sync(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	go func() {
		if _, err := m.service.Sync(context.Background(), id, "manual"); err != nil {
			slog.Error("manual content sync failed", "channel_id", id, "error", err)
		}
	}()
	c.JSON(http.StatusAccepted, gin.H{"data": gin.H{"accepted": true}})
}
func (m *Module) runs(c *gin.Context) {
	channelID, _ := strconv.ParseUint(c.Query("channel_id"), 10, 64)
	values, err := m.service.Runs(c.Request.Context(), channelID, 100)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, values)
}
