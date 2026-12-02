package english1000h

import (
	"fmt"
	"net/http"
	"os"
	"path"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module mounts /language/1000h endpoints for the active learner perspective.
type Module struct{ svc Service }

// NewModule constructs the english1000h HTTP module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "english1000h" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	g := r.Authed.Group("/language/1000h")
	g.GET("/overview", m.overview)
	g.GET("/lesson", m.lesson)
	g.GET("/asset", m.asset)
	g.PUT("/lesson-progress", m.saveLessonProgress)
	g.GET("/drills", m.listDrills)
	g.POST("/drills", m.createDrill)
	g.PUT("/drills/:id", m.updateDrill)
	g.DELETE("/drills/:id", m.deleteDrill)
	g.POST("/drills/rewrite", m.rewriteChinese)
	g.POST("/drills/:id/checkin", m.checkinDrill)
	g.POST("/vocab/quick-add", m.quickAddVocab)
}

func currentUserID(c *gin.Context) uint64 {
	return middleware.CurrentPrincipal(c).UserID
}

func (m *Module) overview(c *gin.Context) {
	res, err := m.svc.Overview(c.Request.Context(), currentUserID(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) lesson(c *gin.Context) {
	relPath := c.Query("path")
	if relPath == "" {
		httpx.Fail(c, errs.ErrValidation.WithMessage("缺少章节路径参数 path"))
		return
	}
	res, err := m.svc.GetLesson(c.Request.Context(), currentUserID(c), relPath)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) asset(c *gin.Context) {
	relPath := c.Query("path")
	if relPath == "" {
		httpx.Fail(c, errs.ErrValidation.WithMessage("缺少资源路径参数 path"))
		return
	}
	absPath, mime, err := m.svc.ResolveAsset(relPath)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f, err := os.Open(absPath)
	if err != nil {
		httpx.Fail(c, ErrAssetMissing)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		httpx.Fail(c, ErrAssetMissing)
		return
	}
	c.Header("Content-Type", mime)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%q", path.Base(absPath)))
	http.ServeContent(c.Writer, c.Request, path.Base(absPath), info.ModTime(), f)
}

func (m *Module) saveLessonProgress(c *gin.Context) {
	var in LessonProgressInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.SaveLessonProgress(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) listDrills(c *gin.Context) {
	items, err := m.svc.ListDrills(c.Request.Context(), currentUserID(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) createDrill(c *gin.Context) {
	var in DrillInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.CreateDrill(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, res)
}

func (m *Module) updateDrill(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in DrillInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.UpdateDrill(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) deleteDrill(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteDrill(c.Request.Context(), currentUserID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) rewriteChinese(c *gin.Context) {
	var in RewriteInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.RewriteChinese(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) checkinDrill(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in CheckinInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.CheckinDrill(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) quickAddVocab(c *gin.Context) {
	var in QuickAddVocabInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.QuickAddVocab(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, res)
}
