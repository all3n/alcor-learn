package app_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/app"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
)

type stubTextbookFetcher struct {
	treeJSON string
	files    map[string][]byte
}

func (f *stubTextbookFetcher) FetchTree(context.Context) ([]byte, error) {
	return []byte(f.treeJSON), nil
}

func (f *stubTextbookFetcher) DownloadFile(_ context.Context, relPath string, dst io.Writer, _ int64) (int64, error) {
	b, ok := f.files[relPath]
	if !ok {
		return 0, fmt.Errorf("missing blob %s", relPath)
	}
	n, err := dst.Write(b)
	return int64(n), err
}

func TestChinaTextbookHTTPWorkflow(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "test")
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Database.DSN = ":memory:"
	cfg.Database.LogLevel = "silent"
	cfg.Auth.AllowRegister = true
	cfg.Bootstrap.AdminPassword = "admin-pass-123"
	cfg.Server.ServeWeb = false
	cfg.Datasets.VendorDir = t.TempDir()
	cfg.Content.SyncTimeout = 50 * time.Millisecond
	cfg.Content.Lease = time.Second

	db, err := database.Open(cfg.Database)
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())

	part1 := "高中/数学/人教版A版/必修一.pdf_merge_folder/必修一.pdf.1"
	part2 := "高中/数学/人教版A版/必修一.pdf_merge_folder/必修一.pdf.2"
	single := "大学/高等数学/同济第七版/高数上册.pdf"

	fetcher := &stubTextbookFetcher{
		treeJSON: `{
			"truncated": false,
			"tree": [
				{"path": "` + single + `", "type": "blob", "size": 18},
				{"path": "` + part1 + `", "type": "blob", "size": 10},
				{"path": "` + part2 + `", "type": "blob", "size": 10}
			]
		}`,
		files: map[string][]byte{
			single: []byte("%PDF-1.7\nuni-calc"),
			part1:  []byte("%PDF-1.6\na"),
			part2:  []byte("bcdefghijk"),
		},
	}

	a := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)), app.WithTextbookFetcher(fetcher))
	require.NoError(t, a.Bootstrap(context.Background()))
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(func() { srv.Close(); _ = database.Close(db) })

	h := &harness{t: t, srv: srv, db: db}

	// Register mom and viewer uncle
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "mom_tb", "password": "mom-pass-123"}).Status)
	mom := h.login("mom_tb", "mom-pass-123")
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "uncle_tb", "password": "uncle-pass-123"}).Status)
	uncle := h.login("uncle_tb", "uncle-pass-123")

	// Mom creates child perspective
	r := h.do("POST", "/family/children", mom, map[string]any{
		"username": "kid_tb", "display_name": "乐乐", "relation_label": "妈妈",
		"age": 16, "learner_stage": "high", "grade_or_title": "高一",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	kidID := decode[idOnly](t, r).ID

	// Grant viewer permission to uncle
	r = h.do("POST", "/family/shares", mom, map[string]any{
		"target_user_id": kidID, "permission": "viewer", "default_relation_label": "叔叔",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	token := decode[struct {
		Token string `json:"token"`
	}](t, r).Token
	require.Equal(t, http.StatusOK, h.do("POST", "/family/shares/accept", uncle, map[string]any{"token": token, "relation_label": "叔叔"}).Status)

	// 1. Sync catalog index
	r = h.doActAs("POST", "/textbooks/catalog/sync", mom, kidID, nil)
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	syncRes := decode[struct {
		TotalBooks int `json:"total_books"`
		SplitBooks int `json:"split_books"`
	}](t, r)
	assert.Equal(t, 2, syncRes.TotalBooks)
	assert.Equal(t, 1, syncRes.SplitBooks)

	// 2. Query catalog
	r = h.doActAs("GET", "/textbooks/catalog?stage=高中", mom, kidID, nil)
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	cat := decode[struct {
		IndexReady bool `json:"index_ready"`
		Items      []struct {
			SourcePath string `json:"source_path"`
			IsSplit    bool   `json:"is_split"`
			PartCount  int    `json:"part_count"`
		} `json:"items"`
	}](t, r)
	assert.True(t, cat.IndexReady)
	require.Len(t, cat.Items, 1)
	assert.True(t, cat.Items[0].IsSplit)
	assert.Equal(t, 2, cat.Items[0].PartCount)

	// 3. Create custom domain & import split textbook on demand
	r = h.doActAs("POST", "/knowledge/custom/domains", mom, kidID, map[string]any{"name": "高中数学"})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	domainID := decode[idOnly](t, r).ID

	r = h.doActAs("POST", "/textbooks/import", mom, kidID, map[string]any{
		"source_path":      cat.Items[0].SourcePath,
		"linked_domain_id": domainID,
		"tags":             []string{"高一上"},
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	imported := decode[struct {
		ID               uint64 `json:"id"`
		IsCached         bool   `json:"is_cached"`
		FileSizeBytes    int64  `json:"file_size_bytes"`
		LinkedDomainName string `json:"linked_domain_name"`
	}](t, r)
	assert.True(t, imported.IsCached)
	assert.Equal(t, int64(20), imported.FileSizeBytes)
	assert.Equal(t, "高中数学", imported.LinkedDomainName)

	// 4. Stream merged PDF with HTTP Range header (206 Partial Content) & viewer read access
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/textbooks/%d/file", srv.URL, imported.ID), nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+uncle)
	req.Header.Set("X-Act-As-User", fmt.Sprintf("%d", kidID))
	req.Header.Set("Range", "bytes=0-7")
	rawResp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer rawResp.Body.Close()
	assert.Equal(t, http.StatusPartialContent, rawResp.StatusCode)
	assert.Equal(t, "application/pdf", rawResp.Header.Get("Content-Type"))
	chunk, err := io.ReadAll(rawResp.Body)
	require.NoError(t, err)
	assert.Equal(t, "%PDF-1.6", string(chunk))

	// Viewer cannot mutate textbook progress or upload/import
	assert.Equal(t, http.StatusForbidden, h.doActAs("PUT", fmt.Sprintf("/textbooks/%d", imported.ID), uncle, kidID, map[string]any{"current_page": 5}).Status)
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/textbooks/import", uncle, kidID, map[string]any{"source_path": single}).Status)

	// 5. Update progress/notes and record reading log
	r = h.doActAs("PUT", fmt.Sprintf("/textbooks/%d", imported.ID), mom, kidID, map[string]any{
		"current_page": 15,
		"total_pages":  148,
		"notes":        "函数概念精读笔记",
	})
	require.Equal(t, http.StatusOK, r.Status, r.Error)

	r = h.doActAs("POST", fmt.Sprintf("/textbooks/%d/study-logs", imported.ID), mom, kidID, map[string]any{
		"duration_minutes": 40,
		"summary":          "完成集合与函数第一章练习",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)

	// Verify kid's learning log was created
	logsRes := decode[struct {
		Total int `json:"total"`
	}](t, h.doActAs("GET", "/learning/logs", mom, kidID, nil))
	assert.Equal(t, 1, logsRes.Total)

	// 6. Evict cache -> GET file returns 404 -> Re-download returns 200
	r = h.doActAs("DELETE", fmt.Sprintf("/textbooks/%d/cache", imported.ID), mom, kidID, nil)
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	assert.False(t, decode[struct {
		IsCached bool `json:"is_cached"`
	}](t, r).IsCached)
	assert.Equal(t, http.StatusNotFound, h.doActAs("GET", fmt.Sprintf("/textbooks/%d/file", imported.ID), mom, kidID, nil).Status)

	r = h.doActAs("POST", fmt.Sprintf("/textbooks/%d/download", imported.ID), mom, kidID, nil)
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	assert.True(t, decode[struct {
		IsCached bool `json:"is_cached"`
	}](t, r).IsCached)

	// 7. Multipart PDF upload
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	require.NoError(t, mw.WriteField("title", "校本补充练习"))
	require.NoError(t, mw.WriteField("stage", "高中"))
	require.NoError(t, mw.WriteField("subject", "数学"))
	fw, err := mw.CreateFormFile("file", "school.pdf")
	require.NoError(t, err)
	_, err = fw.Write([]byte("%PDF-1.4\nschool-workbook"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	upReq, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/textbooks/upload", &buf)
	require.NoError(t, err)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upReq.Header.Set("Authorization", "Bearer "+mom)
	upReq.Header.Set("X-Act-As-User", fmt.Sprintf("%d", kidID))
	upResp, err := http.DefaultClient.Do(upReq)
	require.NoError(t, err)
	defer upResp.Body.Close()
	assert.Equal(t, http.StatusCreated, upResp.StatusCode)
}
