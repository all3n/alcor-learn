package textbook_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/textbook"
)

type fakeFetcher struct {
	treeJSON  string
	downloads int
	files     map[string][]byte
}

func (f *fakeFetcher) FetchTree(context.Context) ([]byte, error) {
	return []byte(f.treeJSON), nil
}

func (f *fakeFetcher) DownloadFile(_ context.Context, relPath string, dst io.Writer, _ int64) (int64, error) {
	f.downloads++
	data, ok := f.files[relPath]
	if !ok {
		return 0, fmt.Errorf("missing fixture %s", relPath)
	}
	n, err := dst.Write(data)
	return int64(n), err
}

type fakeKnowledge struct {
	domains []textbook.KnowledgeDomainInfo
}

func (k *fakeKnowledge) ListDomainsForUser(_ context.Context, _ uint64) ([]textbook.KnowledgeDomainInfo, error) {
	return k.domains, nil
}

type recordedStudyLog struct {
	Title           string
	DurationMinutes int
	Content         string
	ResourceURL     string
}

type fakeLearning struct {
	logs []recordedStudyLog
}

func (l *fakeLearning) CreateReadingLog(_ context.Context, _ uint64, title string, durationMinutes int, content, resourceURL string, _ []uint64) (any, error) {
	entry := recordedStudyLog{
		Title: title, DurationMinutes: durationMinutes, Content: content, ResourceURL: resourceURL,
	}
	l.logs = append(l.logs, entry)
	return map[string]any{"id": len(l.logs), "title": title, "duration_minutes": durationMinutes}, nil
}

func newTestService(t *testing.T, fetcher textbook.TextbookFetcher) (textbook.Service, *fakeLearning, string) {
	t.Helper()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())

	vendorDir := t.TempDir()
	learn := &fakeLearning{}
	know := &fakeKnowledge{domains: []textbook.KnowledgeDomainInfo{{ID: 10, Name: "小学数学"}, {ID: 20, Name: "高等数学"}}}
	svc := textbook.NewService(
		textbook.NewRepository(db),
		know,
		learn,
		textbook.WithVendorDir(vendorDir),
		textbook.WithFetcher(fetcher),
	)
	return svc, learn, vendorDir
}

func TestTextbookServiceFullLifecycle(t *testing.T) {
	ctx := context.Background()
	singlePath := "小学/数学/人教版/一年级上册.pdf"
	splitLogical := "初中/数学/人教版/七年级上册.pdf"
	splitPart1 := "初中/数学/人教版/七年级上册.pdf_merge_folder/七年级上册.pdf.1"
	splitPart2 := "初中/数学/人教版/七年级上册.pdf_merge_folder/七年级上册.pdf.2"

	fetcher := &fakeFetcher{
		treeJSON: `{
			"truncated": false,
			"tree": [
				{"path": "` + singlePath + `", "type": "blob", "size": 16},
				{"path": "` + splitPart1 + `", "type": "blob", "size": 10},
				{"path": "` + splitPart2 + `", "type": "blob", "size": 10}
			]
		}`,
		files: map[string][]byte{
			singlePath: []byte("%PDF-1.5\nmath-g1"),
			splitPart1: []byte("%PDF-1.6\np"),
			splitPart2: []byte("art2-math7"),
		},
	}
	svc, learn, vendorDir := newTestService(t, fetcher)

	// 1. Before sync, catalog reports index_ready=false cleanly.
	cat, err := svc.GetCatalog(ctx, 1, textbook.CatalogFilter{})
	require.NoError(t, err)
	assert.False(t, cat.IndexReady)

	// 2. Sync lightweight index.
	syncRes, err := svc.SyncCatalogIndex(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, syncRes.TotalBooks)
	assert.Equal(t, 1, syncRes.SplitBooks)

	// 3. Cascading filter by stage & keyword.
	cat, err = svc.GetCatalog(ctx, 1, textbook.CatalogFilter{Stage: "初中"})
	require.NoError(t, err)
	assert.True(t, cat.IndexReady)
	assert.Equal(t, 2, cat.TotalBooks)
	assert.Equal(t, int64(1), cat.Total)
	assert.True(t, cat.Items[0].IsSplit)
	assert.Equal(t, 2, cat.Items[0].PartCount)

	// 4. Import split book for user 1 (auto-downloads & merges 2 parts).
	domainID := uint64(10)
	book1, err := svc.ImportFromCatalog(ctx, 1, textbook.ImportInput{
		SourcePath:     splitLogical,
		LinkedDomainID: &domainID,
		Tags:           []string{"重点预习"},
	})
	require.NoError(t, err)
	assert.True(t, book1.IsCached)
	assert.Equal(t, textbook.CacheStatusCached, book1.CacheStatus)
	assert.Equal(t, 2, book1.PartCount)
	assert.Equal(t, int64(20), book1.FileSizeBytes)
	assert.Equal(t, "小学数学", book1.LinkedDomainName)
	assert.Equal(t, 2, fetcher.downloads)

	// 5. User 2 imports same book -> reuses shared vendor cache with ZERO extra downloads!
	book2, err := svc.ImportFromCatalog(ctx, 2, textbook.ImportInput{SourcePath: splitLogical})
	require.NoError(t, err)
	assert.True(t, book2.IsCached)
	assert.Equal(t, 2, fetcher.downloads)

	// 6. Verify OpenBookFile returns valid merged PDF bytes.
	absPath, dlName, err := svc.OpenBookFile(ctx, 1, book1.ID)
	require.NoError(t, err)
	assert.Equal(t, "七年级上册.pdf", dlName)
	content, err := os.ReadFile(absPath)
	require.NoError(t, err)
	assert.Equal(t, "%PDF-1.6\npart2-math7", string(content))

	// 7. Update progress, notes, and record reading log.
	curPage, totalPages := 18, 132
	updated, err := svc.UpdateBook(ctx, 1, book1.ID, textbook.UpdateInput{
		CurrentPage: &curPage,
		TotalPages:  &totalPages,
		Notes:       stringPtr("第一章有理数笔记"),
	})
	require.NoError(t, err)
	assert.Equal(t, 18, updated.CurrentPage)
	assert.Equal(t, 132, updated.TotalPages)
	assert.NotNil(t, updated.LastReadAt)

	_, err = svc.LogStudy(ctx, 1, book1.ID, textbook.LogStudyInput{
		DurationMinutes: 35,
		Summary:         "完成正负数例题",
	})
	require.NoError(t, err)
	require.Len(t, learn.logs, 1)
	assert.Contains(t, learn.logs[0].Content, "第 18 / 132 页")

	// 8. Evict local cache preserves shelf entry & progress, then re-download works.
	evicted, err := svc.EvictCache(ctx, 1, book1.ID)
	require.NoError(t, err)
	assert.False(t, evicted.IsCached)
	assert.Equal(t, textbook.CacheStatusRemoteOnly, evicted.CacheStatus)
	_, _, err = svc.OpenBookFile(ctx, 1, book1.ID)
	require.Error(t, err)

	redownloaded, err := svc.DownloadCache(ctx, 1, book1.ID)
	require.NoError(t, err)
	assert.True(t, redownloaded.IsCached)
	assert.Equal(t, 4, fetcher.downloads)

	// 9. Upload local custom PDF & verify validation.
	_, err = svc.UploadPDF(ctx, 1, "无效文件", "自定义", "物理", "", "", "", nil, nil, "bad.pdf", bytes.NewBufferString("plain text"))
	require.Error(t, err)

	uploaded, err := svc.UploadPDF(ctx, 1, "奥数讲义", "小学", "数学", "自编", "六年级", "周末拓展", []string{"竞赛"}, &domainID, "math_camp.pdf", bytes.NewBufferString("%PDF-1.4\ncustom"))
	require.NoError(t, err)
	assert.Equal(t, textbook.SourceUpload, uploaded.SourceType)
	assert.True(t, uploaded.IsCached)

	// Evicting uploaded book cache is rejected because there is no remote source.
	_, err = svc.EvictCache(ctx, 1, uploaded.ID)
	require.Error(t, err)

	// Deleting uploaded book cleans up its file from vendorDir.
	upAbs, _, ok := textbook.ResolveExistingVendorFile(vendorDir, uploaded.LocalPath)
	require.True(t, ok)
	require.NoError(t, svc.DeleteBook(ctx, 1, uploaded.ID, true))
	_, statErr := os.Stat(upAbs)
	assert.True(t, os.IsNotExist(statErr))
}

func stringPtr(s string) *string { return &s }
