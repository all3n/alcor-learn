package app_test

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/app"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
)

type fixtureDatasetFetcher struct {
	files map[string][]byte
}

func (f fixtureDatasetFetcher) Fetch(_ context.Context, rawURL string, _ int64) ([]byte, error) {
	if b, ok := f.files[rawURL]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("fixture missing %s", rawURL)
}

func makeFixtureXLSX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	sw, err := zw.Create("xl/sharedStrings.xml")
	require.NoError(t, err)
	_, _ = sw.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<si><t>单词</t></si><si><t>英音</t></si><si><t>美音</t></si><si><t>释义</t></si>` +
		`<si><t>mitigate</t></si><si><t>[ˈmɪtɪɡeɪt]</t></si><si><t>vt. 减轻；缓和</t></si>` +
		`<si><t>ubiquitous</t></si><si><t>[juːˈbɪkwɪtəs]</t></si><si><t>adj. 无处不在的</t></si>` +
		`</sst>`))
	w, err := zw.Create("xl/worksheets/sheet1.xml")
	require.NoError(t, err)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
		`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c></row>` +
		`<row r="2"><c r="A2" t="s"><v>4</v></c><c r="B2" t="s"><v>5</v></c><c r="C2" t="s"><v>5</v></c><c r="D2" t="s"><v>6</v></c></row>` +
		`<row r="3"><c r="A3" t="s"><v>7</v></c><c r="B3" t="s"><v>8</v></c><c r="C3" t="s"><v>8</v></c><c r="D3" t="s"><v>9</v></c></row>` +
		`</sheetData></worksheet>`))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func doMultipartUpload(t *testing.T, srvURL, path, token string, actAs uint64, fields map[string]string, filename string, fileBytes []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		require.NoError(t, mw.WriteField(k, v))
	}
	part, err := mw.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = part.Write(fileBytes)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req, err := http.NewRequest(http.MethodPost, srvURL+"/api/v1"+path, &body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	if actAs > 0 {
		req.Header.Set("X-Act-As-User", fmt.Sprintf("%d", actAs))
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return res
}

func TestVocabularyBooksDatasetsTagsAndFamilyPermissionsHTTP(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "test")
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Database.DSN = ":memory:"
	cfg.Database.LogLevel = "silent"
	cfg.Auth.AllowRegister = true
	cfg.Bootstrap.AdminPassword = "admin-pass-123"
	cfg.Server.ServeWeb = false
	cfg.Datasets.VendorDir = t.TempDir()

	xlsxData := makeFixtureXLSX(t)
	ruTSV := []byte("bare\taccented\ttranslations_en\ttranslations_de\tgender\tpartner\tanimate\tindeclinable\tsg_only\tpl_only\tsg_nom\tsg_gen\tsg_dat\tsg_acc\tsg_inst\tsg_prep\tpl_nom\tpl_gen\n" +
		"человек\tчелове'к\tperson, man\tMensch\tm\t\t1\t0\t0\t0\tчелове'к\tчелове'ка\tчелове'ку\tчелове'ка\tчелове'ком\tчелове'ке\tлю'ди\tлюде'й\n" +
		"время\tвре'мя\ttime, tense\tZeit\tn\t\t0\t0\t0\t0\tвре'мя\tвре'мени\tвре'мени\tвре'мя\tвре'менем\tвре'мени\tвремена'\tвремён\n" +
		"дело\tде'ло\tbusiness, matter\tSache\tn\t\t0\t0\t0\t0\tде'ло\tде'ла\tде'лу\tде'ло\tде'лом\tде'ле\tдела'\tде'л\n")

	fetcher := fixtureDatasetFetcher{
		files: map[string][]byte{
			"https://raw.githubusercontent.com/lilinji/English/main/9.%E6%89%87%E8%B4%9D%E8%8B%B1%E8%AF%AD%EF%BC%88IT%EF%BC%89/%E5%9B%9B%E7%BA%A7%E7%9C%9F%E9%A2%98%E6%A0%B8%E5%BF%83%E8%AF%8D%E6%B1%87%E4%B9%A6.txt": []byte("cart n.手推车\nmitigate v.缓和，减轻\n"),
			"https://raw.githubusercontent.com/Badestrand/russian-dictionary/master/nouns.csv":                                                                                                                        ruTSV,
		},
	}

	db, err := database.Open(cfg.Database)
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	a := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)), app.WithLanguageDatasetFetcher(fetcher))
	require.NoError(t, a.Bootstrap(context.Background()))
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(func() { srv.Close(); _ = database.Close(db) })
	h := &harness{t: t, srv: srv, db: db}

	// Register parent, viewer, and an unrelated stranger
	register := func(username, password string) string {
		r := h.do("POST", "/auth/register", "", map[string]string{"username": username, "password": password})
		require.Equal(t, http.StatusCreated, r.Status, r.Error)
		return h.login(username, password)
	}
	parent := register("vocab_parent", "pass-123456")
	viewer := register("vocab_viewer", "pass-123456")
	stranger := register("vocab_stranger", "pass-123456")

	child := decode[struct{ ID uint64 }](t, h.do("POST", "/family/children", parent, map[string]any{
		"username": "vocab_child", "display_name": "果果", "learner_stage": "middle",
	}))
	share := decode[struct{ Token string }](t, h.do("POST", "/family/shares", parent, map[string]any{
		"target_user_id": child.ID, "permission": "viewer", "relation_label": "外婆",
	}))
	require.Equal(t, http.StatusOK, h.do("POST", "/family/shares/accept", viewer, map[string]any{
		"token": share.Token, "relation_label": "外婆",
	}).Status)

	// 1. Guardian subscribes child to CET-4 & Work books and checks presets
	presetsResp := h.doActAs("GET", "/language/datasets/presets?language_code=en", parent, child.ID, nil)
	require.Equal(t, http.StatusOK, presetsResp.Status)
	presets := decode[[]language.DatasetPresetDTO](t, presetsResp)
	assert.NotEmpty(t, presets)

	subWork := h.doActAs("POST", "/language/wordbooks/subscribe", parent, child.ID, map[string]any{"catalog_code": "en_work"})
	require.Equal(t, http.StatusOK, subWork.Status)
	workBook := decode[language.VocabBookDTO](t, subWork)
	assert.GreaterOrEqual(t, workBook.TotalCount, 20)

	// 2. Upload lilinji/English .xlsx file via multipart/form-data into a new book
	upRes := doMultipartUpload(t, srv.URL, "/language/vocab/import-file", parent, child.ID, map[string]string{
		"language_code": "en",
		"book_name":     "六级核心导入本",
		"default_tags":  "六级,XLSX导入",
	}, "六级新大纲.xlsx", xlsxData)
	defer upRes.Body.Close()
	require.Equal(t, http.StatusOK, upRes.StatusCode)
	rawBody, _ := io.ReadAll(upRes.Body)
	assert.Contains(t, string(rawBody), `"book"`)

	// 3. Remote import from allowlisted lilinji/English blob URL -> auto normalized to raw.githubusercontent.com
	remEN := h.doActAs("POST", "/language/vocab/import-remote", parent, child.ID, map[string]any{
		"language_code": "en",
		"source_url":    "https://github.com/lilinji/English/blob/main/9.扇贝英语（IT）/四级真题核心词汇书.txt",
		"book_name":     "四级真题TXT词本",
		"default_tags":  []string{"四级", "真题"},
	})
	require.Equal(t, http.StatusOK, remEN.Status, remEN.Error)
	remENData := decode[language.ImportResultDTO](t, remEN)
	assert.Equal(t, 2, remENData.TotalProcessed)

	// 4. Remote import from allowlisted Badestrand/russian-dictionary with Top-2 limit
	remRU := h.doActAs("POST", "/language/vocab/import-remote", parent, child.ID, map[string]any{
		"language_code": "ru",
		"source_url":    "https://github.com/Badestrand/russian-dictionary/blob/master/nouns.csv",
		"book_name":     "俄语高频名词 Top 2",
		"limit":         2,
	})
	require.Equal(t, http.StatusOK, remRU.Status, remRU.Error)
	remRUData := decode[language.ImportResultDTO](t, remRU)
	assert.Equal(t, 2, remRUData.CreatedCount)
	require.NotNil(t, remRUData.Book)

	// Disallowed remote URL must be rejected with 422 validation_error
	badRem := h.doActAs("POST", "/language/vocab/import-remote", parent, child.ID, map[string]any{
		"language_code": "en",
		"source_url":    "https://evil.example.org/words.txt",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, badRem.Status)

	// 5. Stranger cannot attach vocab to child's wordbook (tenant isolation)
	strangerTry := h.do("POST", "/language/vocab", stranger, map[string]any{
		"language_code": "en",
		"term":          "intruder",
		"meaning":       "入侵测试",
		"book_ids":      []uint64{workBook.ID},
	})
	assert.Equal(t, http.StatusUnprocessableEntity, strangerTry.Status)

	// 6. Viewer (外婆) can read child's wordbooks, tags, and study-session, but cannot mutate
	viewerBooks := h.doActAs("GET", "/language/wordbooks?language_code=en", viewer, child.ID, nil)
	require.Equal(t, http.StatusOK, viewerBooks.Status)
	assert.Len(t, decode[[]language.VocabBookDTO](t, viewerBooks), 3)

	viewerSession := h.doActAs("GET", fmt.Sprintf("/language/study-session?language_code=ru&book_id=%d", remRUData.Book.ID), viewer, child.ID, nil)
	require.Equal(t, http.StatusOK, viewerSession.Status)
	sessDTO := decode[language.StudySessionDTO](t, viewerSession)
	require.Len(t, sessDTO.Items, 2)
	assert.True(t, strings.Contains(sessDTO.Items[0].Phonetic, "\u0301"), "OpenRussian stress mark should be converted")

	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/language/wordbooks/subscribe", viewer, child.ID, map[string]any{"catalog_code": "en_cet4"}).Status)
	forbUpload := doMultipartUpload(t, srv.URL, "/language/vocab/import-file", viewer, child.ID, map[string]string{"language_code": "en"}, "a.txt", []byte("test n.测试\n"))
	_ = forbUpload.Body.Close()
	assert.Equal(t, http.StatusForbidden, forbUpload.StatusCode)
}

func TestLocalVendorDatasetsHTTPAndFamilyPermissions(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "test")
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Database.DSN = ":memory:"
	cfg.Database.LogLevel = "silent"
	cfg.Auth.AllowRegister = true
	cfg.Bootstrap.AdminPassword = "admin-pass-123"
	cfg.Server.ServeWeb = false

	vendorRoot := t.TempDir()
	cfg.Datasets.VendorDir = vendorRoot
	enDir := filepath.Join(vendorRoot, "lilinji", "English", "3.四级")
	ruDir := filepath.Join(vendorRoot, "Badestrand", "russian-dictionary")
	require.NoError(t, os.MkdirAll(enDir, 0o755))
	require.NoError(t, os.MkdirAll(ruDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(enDir, "四级核心词.xlsx"), makeFixtureXLSX(t), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(ruDir, "nouns.csv"), []byte("bare\taccented\ttranslations_en\ttranslations_de\tgender\nдом\tдом\thouse\tHaus\tm\n"), 0o644))

	db, err := database.Open(cfg.Database)
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	a := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, a.Bootstrap(context.Background()))
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(func() { srv.Close(); _ = database.Close(db) })
	h := &harness{t: t, srv: srv, db: db}

	register := func(username, password string) string {
		r := h.do("POST", "/auth/register", "", map[string]string{"username": username, "password": password})
		require.Equal(t, http.StatusCreated, r.Status, r.Error)
		return h.login(username, password)
	}
	parent := register("vendor_parent", "pass-123456")
	viewer := register("vendor_viewer", "pass-123456")

	child := decode[struct{ ID uint64 }](t, h.do("POST", "/family/children", parent, map[string]any{
		"username": "vendor_child", "display_name": "小文", "learner_stage": "middle",
	}))
	share := decode[struct{ Token string }](t, h.do("POST", "/family/shares", parent, map[string]any{
		"target_user_id": child.ID, "permission": "viewer", "relation_label": "爸爸",
	}))
	require.Equal(t, http.StatusOK, h.do("POST", "/family/shares/accept", viewer, map[string]any{
		"token": share.Token, "relation_label": "爸爸",
	}).Status)

	// 1. Guardian & Viewer can both browse local vendor datasets
	enResp := h.doActAs("GET", "/language/datasets/vendor?language_code=en", viewer, child.ID, nil)
	require.Equal(t, http.StatusOK, enResp.Status)
	enCatalogs := decode[[]language.VendorCatalogDTO](t, enResp)
	require.Len(t, enCatalogs, 1)
	assert.True(t, enCatalogs[0].Installed)
	assert.Equal(t, 1, enCatalogs[0].FileCount)
	assert.Equal(t, "3.四级/四级核心词.xlsx", enCatalogs[0].Files[0].RelativePath)

	// 2. Guardian imports directly from local vendor (.xlsx & OpenRussian nouns.csv)
	impEN := h.doActAs("POST", "/language/vocab/import-vendor", parent, child.ID, map[string]any{
		"language_code": "en",
		"repo":          "lilinji/English",
		"relative_path": "3.四级/四级核心词.xlsx",
		"default_tags":  []string{"四级", "本地Vendor"},
	})
	require.Equal(t, http.StatusOK, impEN.Status, impEN.Error)
	impENData := decode[language.ImportResultDTO](t, impEN)
	assert.Equal(t, 2, impENData.CreatedCount)
	require.NotNil(t, impENData.Book)
	assert.Equal(t, language.BookSourceVendor, impENData.Book.SourceType)

	impRU := h.doActAs("POST", "/language/vocab/import-vendor", parent, child.ID, map[string]any{
		"language_code": "ru",
		"repo":          "Badestrand/russian-dictionary",
		"relative_path": "nouns.csv",
	})
	require.Equal(t, http.StatusOK, impRU.Status, impRU.Error)
	assert.Equal(t, 1, decode[language.ImportResultDTO](t, impRU).CreatedCount)

	// 3. Traversal attempt returns 422
	badTrav := h.doActAs("POST", "/language/vocab/import-vendor", parent, child.ID, map[string]any{
		"language_code": "en",
		"repo":          "lilinji/English",
		"relative_path": "../Badestrand/russian-dictionary/nouns.csv",
	})
	assert.Equal(t, http.StatusUnprocessableEntity, badTrav.Status)

	// 4. Viewer cannot mutate via import-vendor (403)
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/language/vocab/import-vendor", viewer, child.ID, map[string]any{
		"language_code": "en",
		"repo":          "lilinji/English",
		"relative_path": "3.四级/四级核心词.xlsx",
	}).Status)
}
