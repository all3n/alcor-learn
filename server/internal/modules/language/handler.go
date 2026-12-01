package language

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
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

	// Wordbooks, catalog & dataset presets
	g.GET("/wordbooks/catalog", m.listCatalogBooks)
	g.POST("/wordbooks/subscribe", m.subscribeCatalogBook)
	g.GET("/datasets/presets", m.listDatasetPresets)
	g.GET("/datasets/vendor", m.listVendorDatasets)
	g.GET("/wordbooks", m.listWordbooks)
	g.POST("/wordbooks", m.createWordbook)
	g.PUT("/wordbooks/:id", m.updateWordbook)
	g.DELETE("/wordbooks/:id", m.deleteWordbook)
	g.POST("/wordbooks/:id/items", m.addWordbookItems)
	g.DELETE("/wordbooks/:id/items/:vocab_id", m.removeWordbookItem)

	// Vocabulary, tags, dataset imports & flashcard study session
	g.GET("/vocab", m.listVocab)
	g.POST("/vocab", m.createVocab)
	g.POST("/vocab/import", m.importVocab)
	g.POST("/vocab/import-file", m.importVocabFile)
	g.POST("/vocab/import-remote", m.importVocabRemote)
	g.POST("/vocab/import-vendor", m.importVocabVendor)
	g.POST("/vocab/tags/batch", m.batchVocabTags)
	g.PUT("/vocab/:id", m.updateVocab)
	g.POST("/vocab/:id/review", m.reviewVocab)
	g.DELETE("/vocab/:id", m.deleteVocab)
	g.GET("/tags", m.listTags)
	g.GET("/study-session", m.studySession)

	// Grammar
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

func (m *Module) listCatalogBooks(c *gin.Context) {
	items, err := m.svc.ListCatalogBooks(c.Request.Context(), currentUserID(c), c.Query("language_code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) subscribeCatalogBook(c *gin.Context) {
	var in struct {
		CatalogCode string `json:"catalog_code" binding:"required,max=64"`
	}
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	b, err := m.svc.SubscribeCatalogBook(c.Request.Context(), currentUserID(c), in.CatalogCode)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, b)
}

func (m *Module) listDatasetPresets(c *gin.Context) {
	items, err := m.svc.ListDatasetPresets(c.Request.Context(), c.Query("language_code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) listVendorDatasets(c *gin.Context) {
	items, err := m.svc.ListVendorDatasets(c.Request.Context(), c.Query("language_code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) listWordbooks(c *gin.Context) {
	items, err := m.svc.ListWordbooks(c.Request.Context(), currentUserID(c), c.Query("language_code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) createWordbook(c *gin.Context) {
	var in VocabBookInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	b, err := m.svc.CreateWordbook(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, b)
}

func (m *Module) updateWordbook(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in VocabBookUpdateInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	b, err := m.svc.UpdateWordbook(c.Request.Context(), currentUserID(c), id, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, b)
}

func (m *Module) deleteWordbook(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.DeleteWordbook(c.Request.Context(), currentUserID(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (m *Module) addWordbookItems(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var in struct {
		VocabIDs []uint64 `json:"vocab_ids" binding:"required,min=1,max=500"`
	}
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	b, err := m.svc.AddItemsToWordbook(c.Request.Context(), currentUserID(c), id, in.VocabIDs)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, b)
}

func (m *Module) removeWordbookItem(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	vocabID, err := httpx.PathID(c, "vocab_id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := m.svc.RemoveItemFromWordbook(c.Request.Context(), currentUserID(c), id, vocabID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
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

func (m *Module) importVocab(c *gin.Context) {
	var in ImportVocabInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.ImportVocab(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) importVocabFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadFileBytes+(1<<20))
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, errs.ErrValidation.WithMessage("请选择要导入的词表文件（支持 .xlsx / .txt / .csv / .tsv，最大 15 MiB）"))
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Fail(c, errs.ErrBadRequest.WithMessage("读取上传文件失败"))
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxUploadFileBytes+1))
	if err != nil {
		httpx.Fail(c, errs.ErrBadRequest.WithMessage("读取上传文件内容失败"))
		return
	}
	if int64(len(data)) > maxUploadFileBytes {
		httpx.Fail(c, errs.ErrValidation.WithMessage("词表文件超过 15 MiB 大小限制"))
		return
	}

	var bookID *uint64
	if rawBookID := strings.TrimSpace(c.PostForm("book_id")); rawBookID != "" {
		parsedID, err := strconv.ParseUint(rawBookID, 10, 64)
		if err != nil {
			httpx.Fail(c, errs.ErrValidation.WithMessage("无效的 book_id"))
			return
		}
		if parsedID > 0 {
			bookID = &parsedID
		}
	}
	offset, _ := strconv.Atoi(strings.TrimSpace(c.PostForm("offset")))
	limit, _ := strconv.Atoi(strings.TrimSpace(c.PostForm("limit")))
	var defaultTags []string
	if rawTags := strings.TrimSpace(c.PostForm("default_tags")); rawTags != "" {
		defaultTags = NormalizeTags([]string{rawTags})
	}

	res, err := m.svc.ImportVocabFile(c.Request.Context(), currentUserID(c), ImportFileInput{
		LanguageCode: c.PostForm("language_code"),
		Filename:     fh.Filename,
		Data:         data,
		BookID:       bookID,
		BookName:     c.PostForm("book_name"),
		DefaultTags:  defaultTags,
		Offset:       offset,
		Limit:        limit,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) importVocabRemote(c *gin.Context) {
	var in ImportRemoteInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.ImportVocabRemote(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) importVocabVendor(c *gin.Context) {
	var in ImportVendorInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.ImportVocabVendor(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) batchVocabTags(c *gin.Context) {
	var in BatchVocabTagsInput
	if err := httpx.BindJSON(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.BatchUpdateVocabTags(c.Request.Context(), currentUserID(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
}

func (m *Module) listTags(c *gin.Context) {
	items, err := m.svc.ListTags(c.Request.Context(), currentUserID(c), c.Query("language_code"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (m *Module) studySession(c *gin.Context) {
	var q StudySessionQuery
	if err := httpx.BindQuery(c, &q); err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := m.svc.BuildStudySession(c.Request.Context(), currentUserID(c), q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, res)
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
