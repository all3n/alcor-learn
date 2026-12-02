package textbook

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// Module mounts /textbooks endpoints for the active learner perspective.
type Module struct{ svc Service }

// NewModule constructs the textbook HTTP module.
func NewModule(svc Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "textbook" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	g := r.Authed.Group("/textbooks")
	g.GET("/catalog", m.getCatalog)
	g.POST("/catalog/sync", m.syncCatalog)
	g.GET("", m.listShelf)
	g.POST("/import", m.importBook)
	g.POST("/upload", m.uploadPDF)
	g.GET("/:id", m.getBook)
	g.PUT("/:id", m.updateBook)
	g.POST("/:id/download", m.downloadCache)
	g.DELETE("/:id/cache", m.evictCache)
	g.DELETE("/:id", m.deleteBook)
	g.GET("/:id/file", m.serveBookFile)
	g.POST("/:id/study-logs", m.logStudy)
}

func currentUserID(c *gin.Context) uint64 {
	return middleware.CurrentPrincipal(c).UserID
}

func parsePageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return page, pageSize
}

func (m *Module) getCatalog(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	cachedOnly := c.Query("cached_only") == "true" || c.Query("cached_only") == "1"
	resp, err := m.svc.GetCatalog(c.Request.Context(), currentUserID(c), CatalogFilter{
		Stage:      c.Query("stage"),
		Subject:    c.Query("subject"),
		Edition:    c.Query("edition"),
		Keyword:    c.Query("q"),
		CachedOnly: cachedOnly,
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, resp)
}

func (m *Module) syncCatalog(c *gin.Context) {
	res, err := m.svc.SyncCatalogIndex(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) listShelf(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	cachedOnly := c.Query("cached_only") == "true" || c.Query("cached_only") == "1"
	items, total, err := m.svc.ListShelf(c.Request.Context(), currentUserID(c), ShelfFilter{
		Stage:      c.Query("stage"),
		Subject:    c.Query("subject"),
		SourceType: c.Query("source_type"),
		Keyword:    c.Query("q"),
		CachedOnly: cachedOnly,
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, httpx.NewPage(items, total, httpx.PageQuery{Page: page, PageSize: pageSize}))
}

func (m *Module) getBook(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	book, err := m.svc.GetBook(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, book)
}

func (m *Module) importBook(c *gin.Context) {
	var in ImportInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	book, err := m.svc.ImportFromCatalog(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, book)
}

func (m *Module) uploadPDF(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadPDFBytes+(2<<20))
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, errs.ErrValidation.WithMessage("请上传不超过 100 MiB 的 PDF 教材文件"))
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Fail(c, errs.ErrBadRequest.WithMessage("读取上传文件失败"))
		return
	}
	defer f.Close()

	var linkedDomainID *uint64
	if raw := strings.TrimSpace(c.PostForm("linked_domain_id")); raw != "" {
		if id, perr := strconv.ParseUint(raw, 10, 64); perr == nil && id > 0 {
			linkedDomainID = &id
		}
	}
	var tags []string
	if rawTags := strings.TrimSpace(c.PostForm("tags")); rawTags != "" {
		tags = splitTags(rawTags)
	}

	book, err := m.svc.UploadPDF(
		c.Request.Context(),
		currentUserID(c),
		c.PostForm("title"),
		c.PostForm("stage"),
		c.PostForm("subject"),
		c.PostForm("edition"),
		c.PostForm("grade"),
		c.PostForm("notes"),
		tags,
		linkedDomainID,
		fh.Filename,
		f,
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, book)
}

func (m *Module) updateBook(c *gin.Context) {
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
	book, err := m.svc.UpdateBook(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, book)
}

func (m *Module) downloadCache(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	book, err := m.svc.DownloadCache(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, book)
}

func (m *Module) evictCache(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	book, err := m.svc.EvictCache(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, book)
}

func (m *Module) deleteBook(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	deleteFile := c.Query("delete_file") == "true" || c.Query("delete_file") == "1"
	if err := m.svc.DeleteBook(c.Request.Context(), currentUserID(c), id, deleteFile); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) serveBookFile(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	absPath, downloadName, err := m.svc.OpenBookFile(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f, err := os.Open(absPath)
	if err != nil {
		httpx.Fail(c, ErrBookFileNotCached)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		httpx.Fail(c, ErrBookFileNotCached)
		return
	}

	disposition := "inline"
	if c.Query("download") == "1" || c.Query("download") == "true" {
		disposition = "attachment"
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=300")
	c.Header("Content-Disposition", fmt.Sprintf("%s; filename=\"textbook.pdf\"; filename*=UTF-8''%s", disposition, url.PathEscape(downloadName)))
	http.ServeContent(c.Writer, c.Request, downloadName, info.ModTime(), f)
}

func (m *Module) logStudy(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in LogStudyInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.LogStudy(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, res)
}
