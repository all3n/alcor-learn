package knowledge

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module mounts read and user-custom APIs for authenticated users, and global write APIs for admins.
type Module struct {
	svc   Service
	graph *GraphService
}

// NewModule returns the knowledge module.
func NewModule(svc Service, graph *GraphService) *Module { return &Module{svc: svc, graph: graph} }

// Name implements module.Module.
func (m *Module) Name() string { return "knowledge" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	read := r.Authed.Group("/knowledge")
	read.GET("/domains", m.listDomains)
	read.GET("/points", m.listPoints)
	read.GET("/points/options", m.pointOptions)
	read.GET("/points/:id", m.getPoint)
	read.GET("/relations", m.listRelations)
	read.GET("/graph", m.getGraph)

	read.POST("/custom/domains", m.createUserDomain)
	read.PUT("/custom/domains/:id", m.updateUserDomain)
	read.DELETE("/custom/domains/:id", m.deleteUserDomain)
	read.POST("/custom/points", m.createUserPoint)
	read.PUT("/custom/points/:id", m.updateUserPoint)
	read.DELETE("/custom/points/:id", m.deleteUserPoint)
	read.POST("/custom/relations", m.createUserRelation)
	read.DELETE("/custom/relations/:id", m.deleteUserRelation)
	read.POST("/templates/apply", m.applyTemplate)

	write := r.Admin.Group("/knowledge")
	write.POST("/domains", m.createDomain)
	write.PUT("/domains/:id", m.updateDomain)
	write.DELETE("/domains/:id", m.deleteDomain)
	write.POST("/points", m.createPoint)
	write.PUT("/points/:id", m.updatePoint)
	write.DELETE("/points/:id", m.deletePoint)
	write.POST("/relations", m.createRelation)
	write.DELETE("/relations/:id", m.deleteRelation)
}

func toDomainDTO(d *Domain) DomainDTO {
	return DomainDTO{
		ID: d.ID, OwnerUserID: d.OwnerUserID, Name: d.Name, Description: d.Description,
		Color: d.Color, SortOrder: d.SortOrder,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

// ---- domains ----

func (m *Module) listDomains(c *gin.Context) {
	ds, err := m.svc.ListDomainsForUser(c.Request.Context(), middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ds)
}

func (m *Module) createDomain(c *gin.Context) {
	var in DomainInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := m.svc.CreateDomain(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, toDomainDTO(d))
}

func (m *Module) updateDomain(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in DomainInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := m.svc.UpdateDomain(c.Request.Context(), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, toDomainDTO(d))
}

func (m *Module) deleteDomain(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteDomain(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

// ---- user custom domains, points & templates ----

func (m *Module) createUserDomain(c *gin.Context) {
	var in DomainInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := m.svc.CreateUserDomain(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, toDomainDTO(d))
}

func (m *Module) updateUserDomain(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in DomainInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := m.svc.UpdateUserDomain(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, toDomainDTO(d))
}

func (m *Module) deleteUserDomain(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteUserDomain(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) createUserPoint(c *gin.Context) {
	var in PointInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := m.svc.CreateUserPoint(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, ToPointDTO(*p))
}

func (m *Module) updateUserPoint(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in PointInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := m.svc.UpdateUserPoint(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ToPointDTO(*p))
}

func (m *Module) deleteUserPoint(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteUserPoint(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) applyTemplate(c *gin.Context) {
	var in struct {
		Template string `json:"template" binding:"required"`
	}
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	ds, err := m.svc.ApplyTemplate(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in.Template)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ds)
}

// ---- points ----

func (m *Module) visibleDomainIDs(c *gin.Context) ([]uint64, map[uint64]bool, error) {
	ds, err := m.svc.ListDomainsForUser(c.Request.Context(), middleware.CurrentPrincipal(c).UserID)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]uint64, 0, len(ds))
	set := make(map[uint64]bool, len(ds))
	for _, d := range ds {
		ids = append(ids, d.ID)
		set[d.ID] = true
	}
	return ids, set, nil
}

func (m *Module) listPoints(c *gin.Context) {
	var q PointQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	ids, _, err := m.visibleDomainIDs(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if q.DomainID == 0 {
		if len(ids) == 0 {
			httpx.OK(c, httpx.NewPage([]PointDTO{}, 0, q.PageQuery))
			return
		}
		q.DomainIDs = ids
	}
	ps, total, err := m.svc.ListPoints(c.Request.Context(), q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(httpx.MapSlice(ps, ToPointDTO), total, q.PageQuery))
}

func (m *Module) pointOptions(c *gin.Context) {
	var domainID uint64
	if v := c.Query("domain_id"); v != "" {
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			httpx.Fail(c, errs.ErrBadRequest.WithMessage("无效的 domain_id"))
			return
		}
		domainID = id
	}
	_, visibleSet, err := m.visibleDomainIDs(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	opts, err := m.svc.PointOptions(c.Request.Context(), domainID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	filtered := make([]PointOption, 0, len(opts))
	for _, opt := range opts {
		if visibleSet[opt.DomainID] {
			filtered = append(filtered, opt)
		}
	}
	httpx.OK(c, filtered)
}

func (m *Module) getPoint(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := VisiblePoint(c.Request.Context(), m.svc, middleware.CurrentPrincipal(c).UserID, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ToPointDTO(*p))
}

func (m *Module) createPoint(c *gin.Context) {
	var in PointInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := m.svc.CreatePoint(c.Request.Context(), middleware.CurrentPrincipal(c).UserID, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, ToPointDTO(*p))
}

func (m *Module) updatePoint(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in PointInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := m.svc.UpdatePoint(c.Request.Context(), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ToPointDTO(*p))
}

func (m *Module) deletePoint(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeletePoint(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

// ---- relations ----

func (m *Module) listRelations(c *gin.Context) {
	var q RelationQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	rels, err := m.svc.ListRelations(c.Request.Context(), q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.MapSlice(rels, ToRelationDTO))
}

func (m *Module) createRelation(c *gin.Context) {
	var in RelationInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	rel, err := m.svc.CreateRelation(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, ToRelationDTO(*rel))
}

func (m *Module) deleteRelation(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteRelation(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) createUserRelation(c *gin.Context) {
	var in RelationInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	p := middleware.CurrentPrincipal(c)
	rel, err := m.svc.CreateUserRelation(c.Request.Context(), p.UserID, p.IsAdmin(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, ToRelationDTO(*rel))
}

func (m *Module) deleteUserRelation(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	p := middleware.CurrentPrincipal(c)
	if err := m.svc.DeleteUserRelation(c.Request.Context(), p.UserID, p.IsAdmin(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

// ---- graph ----

type graphQuery struct {
	DomainID uint64 `form:"domain_id"`
	UserID   uint64 `form:"user_id"` // admin only: view another user's overlay
}

func (m *Module) getGraph(c *gin.Context) {
	var q graphQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	p := middleware.CurrentPrincipal(c)
	userID := p.UserID
	if q.UserID != 0 && q.UserID != p.UserID {
		if !p.IsAdmin() {
			httpx.Fail(c, errs.ErrForbidden)
			return
		}
		userID = q.UserID
	}
	g, err := m.graph.Build(c.Request.Context(), userID, q.DomainID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, g)
}
