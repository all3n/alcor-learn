package language

import (
	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module mounts /language endpoints for the current perspective user.
type Module struct{ svc Service }

// NewModule returns the language module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "language" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	g := r.Authed.Group("/language")
	g.GET("/overview", m.overview)
	g.POST("/profiles", m.createProfile)
	g.PUT("/profiles/:code", m.updateProfile)
	g.DELETE("/profiles/:code", m.deleteProfile)
	g.POST("/templates/apply", m.applyTemplate)

	g.GET("/vocab", m.listVocab)
	g.POST("/vocab", m.createVocab)
	g.PUT("/vocab/:id", m.updateVocab)
	g.POST("/vocab/:id/review", m.reviewVocab)
	g.DELETE("/vocab/:id", m.deleteVocab)

	g.GET("/grammar", m.listGrammar)
	g.POST("/grammar", m.createGrammar)
	g.PUT("/grammar/:id", m.updateGrammar)
	g.DELETE("/grammar/:id", m.deleteGrammar)
}

func currentUserID(c *gin.Context) uint64 {
	return middleware.CurrentPrincipal(c).UserID
}

func (m *Module) overview(c *gin.Context) {
	items, err := m.svc.Overview(c.Request.Context(), currentUserID(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) createProfile(c *gin.Context) {
	var in ProfileInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	sum, err := m.svc.SaveProfile(c.Request.Context(), currentUserID(c), in.LanguageCode, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, sum)
}

func (m *Module) updateProfile(c *gin.Context) {
	code := c.Param("code")
	var in ProfileInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	sum, err := m.svc.SaveProfile(c.Request.Context(), currentUserID(c), code, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, sum)
}

func (m *Module) deleteProfile(c *gin.Context) {
	code := c.Param("code")
	if err := m.svc.DeleteProfile(c.Request.Context(), currentUserID(c), code); err != nil {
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
	sum, err := m.svc.ApplyTemplate(c.Request.Context(), currentUserID(c), in.Template)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, sum)
}

func (m *Module) listVocab(c *gin.Context) {
	var q VocabQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	items, total, err := m.svc.ListVocab(c.Request.Context(), currentUserID(c), q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(items, total, q.PageQuery))
}

func (m *Module) createVocab(c *gin.Context) {
	var in VocabInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	v, err := m.svc.CreateVocab(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, v)
}

func (m *Module) updateVocab(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in VocabInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	v, err := m.svc.UpdateVocab(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, v)
}

func (m *Module) reviewVocab(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in ReviewVocabInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	v, err := m.svc.ReviewVocab(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, v)
}

func (m *Module) deleteVocab(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteVocab(c.Request.Context(), currentUserID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) listGrammar(c *gin.Context) {
	var q GrammarQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := m.svc.ListGrammar(c.Request.Context(), currentUserID(c), q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) createGrammar(c *gin.Context) {
	var in GrammarInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	g, err := m.svc.CreateGrammar(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, g)
}

func (m *Module) updateGrammar(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in GrammarInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	g, err := m.svc.UpdateGrammar(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, g)
}

func (m *Module) deleteGrammar(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteGrammar(c.Request.Context(), currentUserID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
