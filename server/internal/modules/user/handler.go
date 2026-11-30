package user

import (
	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module exposes family/linked account management under /family and admin user management under /admin/users.
type Module struct{ svc Service }

// NewModule returns the user module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "user" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	fam := r.Authed.Group("/family")
	fam.GET("/accounts", m.listLinkedAccounts)
	fam.POST("/children", m.createChild)
	fam.PUT("/children/:id", m.updateChild)
	fam.DELETE("/relations/:id", m.removeRelation)
	fam.GET("/shares", m.listShares)
	fam.POST("/shares", m.createShare)
	fam.GET("/shares/preview/:token", m.previewShare)
	fam.POST("/shares/accept", m.acceptShare)
	fam.DELETE("/shares/:id", m.revokeShare)

	g := r.Admin.Group("/users")
	g.GET("", m.list)
	g.POST("", m.create)
	g.GET("/:id", m.get)
	g.PUT("/:id", m.update)
	g.DELETE("/:id", m.delete)
}

func actorID(c *gin.Context) uint64 {
	p := middleware.CurrentPrincipal(c)
	if p.ActorID != 0 {
		return p.ActorID
	}
	return p.UserID
}

// ---- family & linked accounts ----

func (m *Module) listLinkedAccounts(c *gin.Context) {
	items, err := m.svc.ListLinkedAccounts(c.Request.Context(), actorID(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) createChild(c *gin.Context) {
	var in CreateChildInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, _, err := m.svc.CreateChild(c.Request.Context(), actorID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, ToDTO(*u))
}

func (m *Module) updateChild(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in UpdateChildInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	u, err := m.svc.UpdateChild(c.Request.Context(), actorID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ToDTO(*u))
}

func (m *Module) removeRelation(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.RemoveRelation(c.Request.Context(), actorID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) listShares(c *gin.Context) {
	items, err := m.svc.ListShareLinks(c.Request.Context(), actorID(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) createShare(c *gin.Context) {
	var in CreateShareLinkInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	if in.TargetUserID == 0 {
		in.TargetUserID = middleware.CurrentPrincipal(c).UserID
	}
	link, err := m.svc.CreateShareLink(c.Request.Context(), actorID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, link)
}

func (m *Module) previewShare(c *gin.Context) {
	token := c.Param("token")
	link, err := m.svc.PreviewShareLink(c.Request.Context(), token)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, link)
}

func (m *Module) acceptShare(c *gin.Context) {
	var in AcceptShareLinkInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	rel, err := m.svc.AcceptShareLink(c.Request.Context(), actorID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, rel)
}

func (m *Module) revokeShare(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.RevokeShareLink(c.Request.Context(), actorID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

// ---- admin users ----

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
	u, err := m.svc.Update(c.Request.Context(), actorID(c), id, in)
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
	if err := m.svc.Delete(c.Request.Context(), actorID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
