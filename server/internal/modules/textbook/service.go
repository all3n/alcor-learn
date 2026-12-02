package textbook

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

const maxUploadPDFBytes int64 = 100 << 20 // 100 MiB

// KnowledgeDomainInfo is a minimal projection of a knowledge domain visible to a learner.
type KnowledgeDomainInfo struct {
	ID   uint64
	Name string
}

// KnowledgePort resolves and validates learner-visible knowledge domains.
type KnowledgePort interface {
	ListDomainsForUser(ctx context.Context, userID uint64) ([]KnowledgeDomainInfo, error)
}

// LearningPort creates a reading log entry in the learning module.
type LearningPort interface {
	CreateReadingLog(ctx context.Context, userID uint64, title string, durationMinutes int, content, resourceURL string, pointIDs []uint64) (any, error)
}

// Service defines all textbook library use cases.
type Service interface {
	GetCatalog(ctx context.Context, userID uint64, filter CatalogFilter) (CatalogResponseDTO, error)
	SyncCatalogIndex(ctx context.Context) (IndexSyncResultDTO, error)
	ListShelf(ctx context.Context, userID uint64, filter ShelfFilter) ([]TextbookDTO, int64, error)
	GetBook(ctx context.Context, userID, id uint64) (TextbookDTO, error)
	ImportFromCatalog(ctx context.Context, userID uint64, in ImportInput) (TextbookDTO, error)
	UploadPDF(ctx context.Context, userID uint64, title, stage, subject, edition, grade, notes string, tags []string, linkedDomainID *uint64, filename string, r io.Reader) (TextbookDTO, error)
	UpdateBook(ctx context.Context, userID, id uint64, in UpdateInput) (TextbookDTO, error)
	DownloadCache(ctx context.Context, userID, id uint64) (TextbookDTO, error)
	EvictCache(ctx context.Context, userID, id uint64) (TextbookDTO, error)
	DeleteBook(ctx context.Context, userID, id uint64, deleteLocalFile bool) error
	OpenBookFile(ctx context.Context, userID, id uint64) (absPath string, downloadName string, err error)
	LogStudy(ctx context.Context, userID, id uint64, in LogStudyInput) (any, error)
}

// ServiceOption customizes optional Service dependencies.
type ServiceOption func(*service)

// WithFetcher overrides the remote GitHub textbook fetcher (e.g. in tests).
func WithFetcher(f TextbookFetcher) ServiceOption {
	return func(s *service) {
		if f != nil {
			s.fetcher = f
		}
	}
}

// WithVendorDir overrides the local data/vendor directory.
func WithVendorDir(dir string) ServiceOption {
	return func(s *service) {
		s.vendorDir = strings.TrimSpace(dir)
	}
}

type service struct {
	repo      Repository
	knowledge KnowledgePort
	learning  LearningPort
	fetcher   TextbookFetcher
	vendorDir string
	indexMu   sync.RWMutex
	fileMu    sync.Mutex
}

// NewService constructs a textbook Service.
func NewService(repo Repository, knowledge KnowledgePort, learning LearningPort, opts ...ServiceOption) Service {
	s := &service{
		repo:      repo,
		knowledge: knowledge,
		learning:  learning,
		fetcher:   NewSafeTextbookFetcher(nil),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *service) SyncCatalogIndex(ctx context.Context) (IndexSyncResultDTO, error) {
	if s.fetcher == nil {
		return IndexSyncResultDTO{}, errs.ErrInternal.WithMessage("未配置教材目录拉取器")
	}
	if strings.TrimSpace(s.vendorDir) == "" {
		return IndexSyncResultDTO{}, errs.ErrInternal.WithMessage("未配置本地 data/vendor 目录")
	}
	rawTree, err := s.fetcher.FetchTree(ctx)
	if err != nil {
		return IndexSyncResultDTO{}, err
	}
	books, err := ParseGitHubTree(rawTree)
	if err != nil {
		return IndexSyncResultDTO{}, errs.ErrBadRequest.WithMessage("解析 TapXWorld/ChinaTextbook 目录树失败")
	}
	if len(books) == 0 {
		return IndexSyncResultDTO{}, errs.ErrBadRequest.WithMessage("TapXWorld/ChinaTextbook 目录树中未发现有效 PDF 教材")
	}
	now := time.Now().UTC()
	idx := CatalogIndexFile{
		Repo:      ChinaTextbookRepo,
		Branch:    "master",
		Source:    "github_api",
		UpdatedAt: now,
		Books:     books,
	}

	s.indexMu.Lock()
	err = SaveCatalogIndex(s.vendorDir, idx)
	s.indexMu.Unlock()
	if err != nil {
		return IndexSyncResultDTO{}, err
	}

	splitCount, totalSize := countIndexStats(books)
	return IndexSyncResultDTO{
		Repo:           ChinaTextbookRepo,
		TotalBooks:     len(books),
		SplitBooks:     splitCount,
		TotalSizeBytes: totalSize,
		UpdatedAt:      now,
		Source:         idx.Source,
	}, nil
}

func countIndexStats(books []CatalogBook) (splitCount int, totalSize int64) {
	for _, b := range books {
		if b.PartCount > 1 {
			splitCount++
		}
		totalSize += b.SizeBytes
	}
	return splitCount, totalSize
}

func (s *service) loadIndex() (*CatalogIndexFile, error) {
	s.indexMu.RLock()
	idx, err := LoadCatalogIndex(s.vendorDir)
	s.indexMu.RUnlock()
	return idx, err
}

func (s *service) GetCatalog(ctx context.Context, userID uint64, filter CatalogFilter) (CatalogResponseDTO, error) {
	pq := httpx.PageQuery{Page: filter.Page, PageSize: filter.PageSize}.Normalize()
	resp := CatalogResponseDTO{
		Repo:        ChinaTextbookRepo,
		RepoURL:     ChinaTextbookRepoURL,
		License:     ChinaTextbookLicense,
		IndexReady:  false,
		IndexSource: "none",
		Stages:      []string{},
		Subjects:    []string{},
		Editions:    []string{},
		Items:       []CatalogEntryDTO{},
		Page:        pq.Page,
		PageSize:    pq.PageSize,
	}

	idx, err := s.loadIndex()
	if err != nil {
		return resp, err
	}
	if idx == nil || len(idx.Books) == 0 {
		return resp, nil
	}

	resp.IndexReady = true
	resp.IndexSource = idx.Source
	if !idx.UpdatedAt.IsZero() {
		t := idx.UpdatedAt
		resp.UpdatedAt = &t
	}
	resp.TotalBooks = len(idx.Books)

	shelfRows, err := s.repo.ListAllByUser(ctx, userID)
	if err != nil {
		return resp, err
	}
	shelfByPath := make(map[string]uint64, len(shelfRows))
	for _, row := range shelfRows {
		if row.SourceType == SourceChinaTextbook && row.SourceRepo == ChinaTextbookRepo {
			shelfByPath[row.SourcePath] = row.ID
		}
	}

	stageFilter := strings.TrimSpace(filter.Stage)
	subjectFilter := strings.TrimSpace(filter.Subject)
	editionFilter := strings.TrimSpace(filter.Edition)
	kw := strings.ToLower(strings.TrimSpace(filter.Keyword))

	stageSet := map[string]bool{}
	subjectSet := map[string]bool{}
	editionSet := map[string]bool{}
	matched := make([]CatalogEntryDTO, 0, pq.Limit())

	for _, book := range idx.Books {
		if book.PartCount > 1 {
			resp.SplitBooks++
		}
		_, _, cached := ResolveExistingVendorFile(s.vendorDir, CachedPDFRelPath(book.SourcePath))
		if cached {
			resp.CachedBooks++
		}

		stageSet[book.Stage] = true
		if stageFilter == "" || book.Stage == stageFilter {
			subjectSet[book.Subject] = true
		}
		if (stageFilter == "" || book.Stage == stageFilter) &&
			(subjectFilter == "" || book.Subject == subjectFilter) &&
			strings.TrimSpace(book.Edition) != "" {
			editionSet[book.Edition] = true
		}

		if stageFilter != "" && book.Stage != stageFilter {
			continue
		}
		if subjectFilter != "" && book.Subject != subjectFilter {
			continue
		}
		if editionFilter != "" && book.Edition != editionFilter {
			continue
		}
		if filter.CachedOnly && !cached {
			continue
		}
		if kw != "" {
			haystack := strings.ToLower(book.Title + " " + book.Subject + " " + book.Edition + " " + book.Grade + " " + book.SourcePath)
			if !strings.Contains(haystack, kw) {
				continue
			}
		}

		var shelfID *uint64
		inShelf := false
		if id, ok := shelfByPath[book.SourcePath]; ok {
			idCopy := id
			shelfID = &idCopy
			inShelf = true
		}
		matched = append(matched, CatalogEntryDTO{
			SourcePath:  book.SourcePath,
			Title:       book.Title,
			Stage:       book.Stage,
			Subject:     book.Subject,
			Edition:     book.Edition,
			Grade:       book.Grade,
			PartCount:   book.PartCount,
			PartPaths:   append([]string(nil), book.PartPaths...),
			SizeBytes:   book.SizeBytes,
			IsSplit:     book.PartCount > 1,
			LocalCached: cached,
			InShelf:     inShelf,
			ShelfBookID: shelfID,
		})
	}

	resp.Stages = sortedMapKeys(stageSet, true)
	resp.Subjects = sortedMapKeys(subjectSet, false)
	resp.Editions = sortedMapKeys(editionSet, false)
	resp.Total = int64(len(matched))

	start := pq.Offset()
	if start >= len(matched) {
		resp.Items = []CatalogEntryDTO{}
		return resp, nil
	}
	end := start + pq.Limit()
	if end > len(matched) {
		end = len(matched)
	}
	resp.Items = matched[start:end]
	return resp, nil
}

func sortedMapKeys(m map[string]bool, useStageOrder bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if strings.TrimSpace(k) != "" {
			out = append(out, k)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if useStageOrder {
			return stageSortKey(out[i]) < stageSortKey(out[j])
		}
		return out[i] < out[j]
	})
	return out
}

func (s *service) ImportFromCatalog(ctx context.Context, userID uint64, in ImportInput) (TextbookDTO, error) {
	logical, err := ValidateLogicalPDFPath(in.SourcePath)
	if err != nil {
		return TextbookDTO{}, err
	}
	idx, err := s.loadIndex()
	if err != nil {
		return TextbookDTO{}, err
	}
	if idx == nil || len(idx.Books) == 0 {
		return TextbookDTO{}, ErrIndexNotReady
	}

	var catalogBook *CatalogBook
	for i := range idx.Books {
		if idx.Books[i].SourcePath == logical {
			catalogBook = &idx.Books[i]
			break
		}
	}
	if catalogBook == nil {
		return TextbookDTO{}, errs.ErrNotFound.WithMessage("目录索引中未找到该教材路径，请刷新目录索引后重试")
	}

	if in.LinkedDomainID != nil {
		if err := s.ensureDomainVisible(ctx, userID, *in.LinkedDomainID); err != nil {
			return TextbookDTO{}, err
		}
	}

	downloadNow := true
	if in.DownloadNow != nil {
		downloadNow = *in.DownloadNow
	}

	expectedRel := CachedPDFRelPath(catalogBook.SourcePath)
	localPath := ""
	actualSize := catalogBook.SizeBytes

	if _, diskSize, ok := ResolveExistingVendorFile(s.vendorDir, expectedRel); ok {
		localPath = expectedRel
		actualSize = diskSize
	} else if downloadNow {
		rel, diskSize, err := s.downloadWithLock(ctx, catalogBook.SourcePath, catalogBook.PartPaths)
		if err != nil {
			return TextbookDTO{}, err
		}
		localPath = rel
		actualSize = diskSize
	}

	existing, err := s.repo.GetBySource(ctx, userID, ChinaTextbookRepo, catalogBook.SourcePath)
	if err != nil {
		return TextbookDTO{}, err
	}

	defaultTags := normalizeTags(append([]string{catalogBook.Stage, catalogBook.Subject}, in.Tags...))
	if existing != nil {
		if len(in.Tags) > 0 {
			existing.Tags = joinTags(normalizeTags(append(splitTags(existing.Tags), in.Tags...)))
		}
		if strings.TrimSpace(in.Notes) != "" {
			existing.Notes = strings.TrimSpace(in.Notes)
		}
		if in.LinkedDomainID != nil {
			existing.LinkedDomainID = in.LinkedDomainID
		}
		if localPath != "" {
			existing.LocalPath = localPath
			existing.FileSizeBytes = actualSize
		}
		existing.PartPathsJSON = encodePartPaths(catalogBook.PartPaths)
		existing.PartCount = maxInt(catalogBook.PartCount, 1)
		if err := s.repo.Save(ctx, existing); err != nil {
			return TextbookDTO{}, err
		}
		return s.toDTO(ctx, userID, existing), nil
	}

	book := &Textbook{
		UserID:         userID,
		SourceType:     SourceChinaTextbook,
		SourceRepo:     ChinaTextbookRepo,
		SourcePath:     catalogBook.SourcePath,
		PartPathsJSON:  encodePartPaths(catalogBook.PartPaths),
		Title:          catalogBook.Title,
		Stage:          catalogBook.Stage,
		Subject:        catalogBook.Subject,
		Edition:        catalogBook.Edition,
		Grade:          catalogBook.Grade,
		LocalPath:      localPath,
		FileSizeBytes:  actualSize,
		PartCount:      maxInt(catalogBook.PartCount, 1),
		CurrentPage:    1,
		TotalPages:     0,
		Notes:          strings.TrimSpace(in.Notes),
		Tags:           joinTags(defaultTags),
		LinkedDomainID: in.LinkedDomainID,
	}
	if err := s.repo.Create(ctx, book); err != nil {
		return TextbookDTO{}, err
	}
	return s.toDTO(ctx, userID, book), nil
}

func (s *service) downloadWithLock(ctx context.Context, logicalPath string, partPaths []string) (string, int64, error) {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()

	expectedRel := CachedPDFRelPath(logicalPath)
	if _, diskSize, ok := ResolveExistingVendorFile(s.vendorDir, expectedRel); ok {
		return expectedRel, diskSize, nil
	}
	return DownloadAndMergePDF(ctx, s.fetcher, s.vendorDir, logicalPath, partPaths)
}

func (s *service) UploadPDF(ctx context.Context, userID uint64, title, stage, subject, edition, grade, notes string, tags []string, linkedDomainID *uint64, filename string, r io.Reader) (TextbookDTO, error) {
	if r == nil {
		return TextbookDTO{}, errs.ErrValidation.WithMessage("请选择要上传的 PDF 教材文件")
	}
	baseName := strings.TrimSpace(filepath.Base(filename))
	if strings.ToLower(path.Ext(baseName)) != ".pdf" {
		return TextbookDTO{}, errs.ErrValidation.WithMessage("仅支持上传 .pdf 格式教材文件")
	}
	if strings.TrimSpace(s.vendorDir) == "" {
		return TextbookDTO{}, errs.ErrInternal.WithMessage("未配置本地 data/vendor 存储目录")
	}
	if linkedDomainID != nil {
		if err := s.ensureDomainVisible(ctx, userID, *linkedDomainID); err != nil {
			return TextbookDTO{}, err
		}
	}

	var rnd [6]byte
	_, _ = rand.Read(rnd[:])
	token := hex.EncodeToString(rnd[:])

	cleanStage := strings.TrimSpace(stage)
	if cleanStage == "" {
		cleanStage = "自定义"
	}
	cleanSubject := strings.TrimSpace(subject)
	if cleanSubject == "" {
		cleanSubject = "综合"
	}
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		cleanTitle = strings.TrimSpace(strings.TrimSuffix(baseName, path.Ext(baseName)))
	}
	if cleanTitle == "" {
		cleanTitle = "未命名教材"
	}
	if len([]rune(cleanTitle)) > 200 {
		cleanTitle = string([]rune(cleanTitle)[:200])
	}

	storedName := fmt.Sprintf("%d-%s.pdf", time.Now().Unix(), token)
	vendorRel := path.Join(uploadsSubdir, fmt.Sprintf("u%d", userID), storedName)
	targetAbs, err := ResolveVendorFilePath(s.vendorDir, vendorRel, true)
	if err != nil {
		return TextbookDTO{}, err
	}
	tmpAbs := targetAbs + ".tmp"
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpAbs)
		}
	}()

	out, err := os.OpenFile(tmpAbs, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return TextbookDTO{}, err
	}
	n, err := io.Copy(out, io.LimitReader(r, maxUploadPDFBytes+1))
	if err != nil {
		_ = out.Close()
		return TextbookDTO{}, err
	}
	if n > maxUploadPDFBytes {
		_ = out.Close()
		return TextbookDTO{}, errs.ErrValidation.WithMessage("上传的 PDF 超过 100 MiB 限制")
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return TextbookDTO{}, err
	}
	if err := out.Close(); err != nil {
		return TextbookDTO{}, err
	}
	if n < 5 || !hasPDFMagic(tmpAbs) {
		return TextbookDTO{}, errs.ErrValidation.WithMessage("文件内容不是有效的 PDF（缺少 PDF 魔数头）")
	}
	if err := os.Rename(tmpAbs, targetAbs); err != nil {
		return TextbookDTO{}, err
	}
	cleanupTmp = false

	allTags := normalizeTags(append([]string{cleanStage, cleanSubject}, tags...))
	book := &Textbook{
		UserID:         userID,
		SourceType:     SourceUpload,
		SourceRepo:     UploadRepoKey,
		SourcePath:     storedName,
		PartPathsJSON:  encodePartPaths([]string{vendorRel}),
		Title:          cleanTitle,
		Stage:          cleanStage,
		Subject:        cleanSubject,
		Edition:        strings.TrimSpace(edition),
		Grade:          strings.TrimSpace(grade),
		LocalPath:      vendorRel,
		FileSizeBytes:  n,
		PartCount:      1,
		CurrentPage:    1,
		TotalPages:     0,
		Notes:          strings.TrimSpace(notes),
		Tags:           joinTags(allTags),
		LinkedDomainID: linkedDomainID,
	}
	if err := s.repo.Create(ctx, book); err != nil {
		_ = os.Remove(targetAbs)
		return TextbookDTO{}, err
	}
	return s.toDTO(ctx, userID, book), nil
}

func (s *service) ListShelf(ctx context.Context, userID uint64, filter ShelfFilter) ([]TextbookDTO, int64, error) {
	rows, total, err := s.repo.List(ctx, userID, filter)
	if err != nil {
		return nil, 0, err
	}
	domainNames := s.loadDomainMap(ctx, userID)
	out := make([]TextbookDTO, 0, len(rows))
	for i := range rows {
		out = append(out, s.toDTOWithDomains(&rows[i], domainNames))
	}
	return out, total, nil
}

func (s *service) GetBook(ctx context.Context, userID, id uint64) (TextbookDTO, error) {
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return TextbookDTO{}, err
	}
	return s.toDTO(ctx, userID, book), nil
}

func (s *service) UpdateBook(ctx context.Context, userID, id uint64, in UpdateInput) (TextbookDTO, error) {
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return TextbookDTO{}, err
	}
	if in.Title != nil {
		v := strings.TrimSpace(*in.Title)
		if v == "" {
			return TextbookDTO{}, errs.ErrValidation.WithMessage("教材名称不能为空")
		}
		book.Title = v
	}
	if in.Stage != nil {
		if v := strings.TrimSpace(*in.Stage); v != "" {
			book.Stage = v
		}
	}
	if in.Subject != nil {
		if v := strings.TrimSpace(*in.Subject); v != "" {
			book.Subject = v
		}
	}
	if in.Edition != nil {
		book.Edition = strings.TrimSpace(*in.Edition)
	}
	if in.Grade != nil {
		book.Grade = strings.TrimSpace(*in.Grade)
	}
	if in.TotalPages != nil {
		book.TotalPages = *in.TotalPages
	}
	if in.CurrentPage != nil {
		page := *in.CurrentPage
		if page < 1 {
			page = 1
		}
		if book.TotalPages > 0 && page > book.TotalPages {
			page = book.TotalPages
		}
		book.CurrentPage = page
		now := time.Now().UTC()
		book.LastReadAt = &now
	} else if in.MarkRead {
		now := time.Now().UTC()
		book.LastReadAt = &now
	}
	if in.Notes != nil {
		book.Notes = *in.Notes
	}
	if in.Tags != nil {
		book.Tags = joinTags(*in.Tags)
	}
	if in.ClearLinkedDomain {
		book.LinkedDomainID = nil
	} else if in.LinkedDomainID != nil {
		if *in.LinkedDomainID == 0 {
			book.LinkedDomainID = nil
		} else {
			if err := s.ensureDomainVisible(ctx, userID, *in.LinkedDomainID); err != nil {
				return TextbookDTO{}, err
			}
			v := *in.LinkedDomainID
			book.LinkedDomainID = &v
		}
	}

	if err := s.repo.Save(ctx, book); err != nil {
		return TextbookDTO{}, err
	}
	return s.toDTO(ctx, userID, book), nil
}

func (s *service) DownloadCache(ctx context.Context, userID, id uint64) (TextbookDTO, error) {
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return TextbookDTO{}, err
	}
	if book.SourceType != SourceChinaTextbook {
		if _, _, ok := ResolveExistingVendorFile(s.vendorDir, book.LocalPath); ok {
			return s.toDTO(ctx, userID, book), nil
		}
		return TextbookDTO{}, errs.ErrValidation.WithMessage("本地上传教材无远程仓库源，无法重新拉取")
	}

	parts := parsePartPaths(book.PartPathsJSON)
	if len(parts) == 0 {
		parts = []string{book.SourcePath}
	}
	rel, sizeBytes, err := s.downloadWithLock(ctx, book.SourcePath, parts)
	if err != nil {
		return TextbookDTO{}, err
	}
	book.LocalPath = rel
	book.FileSizeBytes = sizeBytes
	if err := s.repo.Save(ctx, book); err != nil {
		return TextbookDTO{}, err
	}
	return s.toDTO(ctx, userID, book), nil
}

func (s *service) EvictCache(ctx context.Context, userID, id uint64) (TextbookDTO, error) {
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return TextbookDTO{}, err
	}
	if book.SourceType != SourceChinaTextbook {
		return TextbookDTO{}, errs.ErrValidation.WithMessage("本地上传的教材没有远端可重拉源，如需清理请直接从书架移除")
	}
	localRel := strings.TrimSpace(book.LocalPath)
	if localRel != "" {
		if abs, _, ok := ResolveExistingVendorFile(s.vendorDir, localRel); ok {
			_ = os.Remove(abs)
		}
		book.LocalPath = ""
		if err := s.repo.Save(ctx, book); err != nil {
			return TextbookDTO{}, err
		}
	}
	return s.toDTO(ctx, userID, book), nil
}

func (s *service) DeleteBook(ctx context.Context, userID, id uint64, deleteLocalFile bool) error {
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return err
	}
	localRel := strings.TrimSpace(book.LocalPath)
	if err := s.repo.Delete(ctx, userID, id); err != nil {
		return err
	}
	if localRel == "" {
		return nil
	}
	if book.SourceType == SourceUpload {
		if abs, _, ok := ResolveExistingVendorFile(s.vendorDir, localRel); ok {
			_ = os.Remove(abs)
		}
		return nil
	}
	if deleteLocalFile {
		refs, err := s.repo.CountByLocalPath(ctx, localRel)
		if err == nil && refs == 0 {
			if abs, _, ok := ResolveExistingVendorFile(s.vendorDir, localRel); ok {
				_ = os.Remove(abs)
			}
		}
	}
	return nil
}

func (s *service) OpenBookFile(ctx context.Context, userID, id uint64) (string, string, error) {
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return "", "", err
	}
	localRel := strings.TrimSpace(book.LocalPath)
	if localRel == "" && book.SourceType == SourceChinaTextbook {
		// Check shared cache automatically in case another user cached this book cleanly on disk
		candidate := CachedPDFRelPath(book.SourcePath)
		if abs, sz, ok := ResolveExistingVendorFile(s.vendorDir, candidate); ok {
			book.LocalPath = candidate
			book.FileSizeBytes = sz
			_ = s.repo.Save(ctx, book)
			return abs, safeDownloadPDFName(book.Title), nil
		}
		return "", "", ErrBookFileNotCached
	}
	abs, _, ok := ResolveExistingVendorFile(s.vendorDir, localRel)
	if !ok {
		return "", "", ErrBookFileNotCached
	}
	return abs, safeDownloadPDFName(book.Title), nil
}

func safeDownloadPDFName(title string) string {
	clean := strings.TrimSpace(title)
	clean = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == '\x00' || r == '"' {
			return '_'
		}
		return r
	}, clean)
	if clean == "" {
		clean = "textbook"
	}
	if !strings.HasSuffix(strings.ToLower(clean), ".pdf") {
		clean += ".pdf"
	}
	return clean
}

func (s *service) LogStudy(ctx context.Context, userID, id uint64, in LogStudyInput) (any, error) {
	if s.learning == nil {
		return nil, errs.ErrInternal.WithMessage("未挂载学习记录模块")
	}
	book, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if in.TotalPages != nil {
		book.TotalPages = *in.TotalPages
	}
	if in.CurrentPage != nil {
		p := *in.CurrentPage
		if p < 1 {
			p = 1
		}
		if book.TotalPages > 0 && p > book.TotalPages {
			p = book.TotalPages
		}
		book.CurrentPage = p
	}
	book.LastReadAt = &now
	if err := s.repo.Save(ctx, book); err != nil {
		return nil, err
	}

	title := fmt.Sprintf("教材精读：%s", book.Title)
	if len([]rune(title)) > 120 {
		title = string([]rune(title)[:120])
	}
	var contentBuf strings.Builder
	contentBuf.WriteString(fmt.Sprintf("教材：《%s》", book.Title))
	if book.Stage != "" || book.Subject != "" {
		contentBuf.WriteString(fmt.Sprintf("（%s · %s", book.Stage, book.Subject))
		if book.Edition != "" {
			contentBuf.WriteString(" · " + book.Edition)
		}
		contentBuf.WriteString("）")
	}
	if book.CurrentPage > 0 {
		if book.TotalPages > 0 {
			contentBuf.WriteString(fmt.Sprintf("\n当前阅读进度：第 %d / %d 页", book.CurrentPage, book.TotalPages))
		} else {
			contentBuf.WriteString(fmt.Sprintf("\n当前阅读进度：第 %d 页", book.CurrentPage))
		}
	}
	if trimmed := strings.TrimSpace(in.Summary); trimmed != "" {
		contentBuf.WriteString("\n\n阅读小结：\n" + trimmed)
	}

	resourceURL := ""
	if book.SourceType == SourceChinaTextbook {
		resourceURL = buildGitHubBlobViewURL(book.SourcePath)
	}
	return s.learning.CreateReadingLog(ctx, userID, title, in.DurationMinutes, contentBuf.String(), resourceURL, in.PointIDs)
}

func buildGitHubBlobViewURL(logicalSourcePath string) string {
	segs := strings.Split(logicalSourcePath, "/")
	escaped := make([]string, 0, len(segs))
	for _, seg := range segs {
		escaped = append(escaped, url.PathEscape(seg))
	}
	u := "https://github.com/TapXWorld/ChinaTextbook/blob/master/" + strings.Join(escaped, "/")
	if len(u) > 512 {
		return ChinaTextbookRepoURL
	}
	return u
}

func (s *service) ensureDomainVisible(ctx context.Context, userID, domainID uint64) error {
	if s.knowledge == nil {
		return nil
	}
	domains, err := s.knowledge.ListDomainsForUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, d := range domains {
		if d.ID == domainID {
			return nil
		}
	}
	return errs.ErrValidation.WithMessage("所选知识领域不存在或当前学习者无权关联")
}

func (s *service) loadDomainMap(ctx context.Context, userID uint64) map[uint64]string {
	m := map[uint64]string{}
	if s.knowledge == nil {
		return m
	}
	domains, err := s.knowledge.ListDomainsForUser(ctx, userID)
	if err != nil {
		return m
	}
	for _, d := range domains {
		m[d.ID] = d.Name
	}
	return m
}

func (s *service) toDTO(ctx context.Context, userID uint64, b *Textbook) TextbookDTO {
	return s.toDTOWithDomains(b, s.loadDomainMap(ctx, userID))
}

func (s *service) toDTOWithDomains(b *Textbook, domainNames map[uint64]string) TextbookDTO {
	localRel := strings.TrimSpace(b.LocalPath)
	isCached := false
	actualSize := b.FileSizeBytes

	if localRel != "" {
		if _, sz, ok := ResolveExistingVendorFile(s.vendorDir, localRel); ok {
			isCached = true
			actualSize = sz
		}
	} else if b.SourceType == SourceChinaTextbook {
		candidate := CachedPDFRelPath(b.SourcePath)
		if _, sz, ok := ResolveExistingVendorFile(s.vendorDir, candidate); ok {
			isCached = true
			localRel = candidate
			actualSize = sz
		}
	}

	status := CacheStatusRemoteOnly
	if isCached {
		status = CacheStatusCached
	} else if b.SourceType == SourceUpload {
		status = CacheStatusMissing
	}

	domainName := ""
	if b.LinkedDomainID != nil {
		domainName = domainNames[*b.LinkedDomainID]
	}

	return TextbookDTO{
		ID:               b.ID,
		UserID:           b.UserID,
		SourceType:       b.SourceType,
		SourceRepo:       b.SourceRepo,
		SourcePath:       b.SourcePath,
		PartPaths:        parsePartPaths(b.PartPathsJSON),
		Title:            b.Title,
		Stage:            b.Stage,
		Subject:          b.Subject,
		Edition:          b.Edition,
		Grade:            b.Grade,
		LocalPath:        localRel,
		FileSizeBytes:    actualSize,
		PartCount:        maxInt(b.PartCount, 1),
		CurrentPage:      maxInt(b.CurrentPage, 1),
		TotalPages:       b.TotalPages,
		Notes:            b.Notes,
		Tags:             splitTags(b.Tags),
		LinkedDomainID:   b.LinkedDomainID,
		LinkedDomainName: domainName,
		CacheStatus:      status,
		IsCached:         isCached,
		LastReadAt:       b.LastReadAt,
		CreatedAt:        b.CreatedAt,
		UpdatedAt:        b.UpdatedAt,
	}
}
