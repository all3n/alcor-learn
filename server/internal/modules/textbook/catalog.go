package textbook

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

const (
	indexFileName        = ".alcor-index.json"
	cachedPDFsSubdir     = "pdfs"
	uploadsSubdir        = "uploads/textbooks"
	mergeFolderSuffix    = ".pdf_merge_folder"
	stageHomeworkOrigin  = "学数学最重要的刷习题在这里"
	stageHomeworkDisplay = "习题与教辅"
)

var (
	ErrInvalidRepoPath   = errs.ErrValidation.WithMessage("无效或越权的教材文件路径")
	ErrIndexNotReady     = errs.ErrValidation.WithMessage("尚未同步 TapXWorld/ChinaTextbook 目录索引，请先点击刷新目录索引")
	ErrBookNotFound      = errs.ErrNotFound.WithMessage("未找到指定教材")
	ErrBookFileNotCached = errs.ErrNotFound.WithMessage("该教材尚未下载到本地缓存，请先按需下载后再打开阅读")

	splitPDFPattern = regexp.MustCompile(`(?i)^(.*\.pdf)\.(\d+)$`)
	gradePattern    = regexp.MustCompile(`(一年级|二年级|三年级|四年级|五年级|六年级|七年级|八年级|九年级|高一|高二|高三|选择性必修[一二三四五六七八九十\d第册]*|必修[一二三四五六七八九十\d第册]*|选修[一二三四五六七八九十\d第册\-—]*|全一册|上册|下册|第[一二三四五六七八九十\d]+册)`)
)

type gitTreePayload struct {
	Truncated bool           `json:"truncated"`
	Tree      []gitTreeEntry `json:"tree"`
}

type gitTreeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

type rawBlob struct {
	Path string
	Size int64
}

// ParseGitHubTree parses a GitHub git/trees?recursive=1 JSON payload into normalized CatalogBook entries.
func ParseGitHubTree(data []byte) ([]CatalogBook, error) {
	var payload gitTreePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("decode GitHub tree JSON: %w", err)
	}
	if len(payload.Tree) == 0 {
		return nil, errors.New("GitHub tree is empty")
	}
	blobs := make([]rawBlob, 0, len(payload.Tree))
	for _, entry := range payload.Tree {
		if entry.Type != "blob" {
			continue
		}
		blobs = append(blobs, rawBlob{Path: entry.Path, Size: entry.Size})
	}
	return buildCatalogFromBlobs(blobs), nil
}

// ParseGitLsTree parses `git ls-tree -r [-l] HEAD` output into normalized CatalogBook entries.
func ParseGitLsTree(data []byte) ([]CatalogBook, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var blobs []rawBlob
	for scanner.Scan() {
		line := scanner.Text()
		tabIdx := strings.IndexByte(line, '\t')
		if tabIdx <= 0 || tabIdx == len(line)-1 {
			continue
		}
		meta := strings.Fields(line[:tabIdx])
		if len(meta) < 3 || meta[1] != "blob" {
			continue
		}
		var size int64
		if len(meta) >= 4 {
			size, _ = strconv.ParseInt(meta[3], 10, 64)
		}
		relPath := unquoteGitPath(line[tabIdx+1:])
		blobs = append(blobs, rawBlob{Path: relPath, Size: size})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return buildCatalogFromBlobs(blobs), nil
}

func unquoteGitPath(p string) string {
	if len(p) >= 2 && p[0] == '"' && p[len(p)-1] == '"' {
		if unq, err := strconv.Unquote(p); err == nil {
			return unq
		}
	}
	return p
}

func buildCatalogFromBlobs(blobs []rawBlob) []CatalogBook {
	type splitPart struct {
		num  int
		path string
		size int64
	}
	singles := map[string]int64{}
	splits := map[string][]splitPart{}

	for _, b := range blobs {
		clean, err := validateCleanRepoPath(b.Path)
		if err != nil {
			continue
		}
		if strings.HasPrefix(clean, ".") {
			continue
		}
		// Ignore hidden folders/files anywhere in path
		skipHidden := false
		for _, seg := range strings.Split(clean, "/") {
			if strings.HasPrefix(seg, ".") {
				skipHidden = true
				break
			}
		}
		if skipHidden {
			continue
		}

		if m := splitPDFPattern.FindStringSubmatch(clean); len(m) == 3 {
			partNum, err := strconv.Atoi(m[2])
			if err != nil || partNum <= 0 {
				continue
			}
			logical := normalizeMergeFolderPath(m[1])
			splits[logical] = append(splits[logical], splitPart{
				num:  partNum,
				path: clean,
				size: maxInt64(b.Size, 0),
			})
			continue
		}

		if strings.HasSuffix(strings.ToLower(clean), ".pdf") {
			logical := normalizeMergeFolderPath(clean)
			singles[logical] = maxInt64(b.Size, 0)
		}
	}

	books := make([]CatalogBook, 0, len(singles)+len(splits))
	seen := map[string]bool{}

	for logical, parts := range splits {
		sort.Slice(parts, func(i, j int) bool {
			if parts[i].num != parts[j].num {
				return parts[i].num < parts[j].num
			}
			return parts[i].path < parts[j].path
		})
		partPaths := make([]string, 0, len(parts))
		var totalSize int64
		for _, p := range parts {
			partPaths = append(partPaths, p.path)
			totalSize += p.size
		}
		book := catalogBookFromLogical(logical, partPaths, totalSize)
		books = append(books, book)
		seen[logical] = true
	}

	for logical, sz := range singles {
		if seen[logical] {
			continue
		}
		book := catalogBookFromLogical(logical, []string{logical}, sz)
		books = append(books, book)
	}

	sort.Slice(books, func(i, j int) bool {
		if books[i].Stage != books[j].Stage {
			return stageSortKey(books[i].Stage) < stageSortKey(books[j].Stage)
		}
		if books[i].Subject != books[j].Subject {
			return books[i].Subject < books[j].Subject
		}
		return books[i].SourcePath < books[j].SourcePath
	})
	return books
}

func stageSortKey(stage string) string {
	switch stage {
	case "小学":
		return "01_" + stage
	case "小学（五•四学制）":
		return "02_" + stage
	case "初中":
		return "03_" + stage
	case "初中（五•四学制）":
		return "04_" + stage
	case "高中":
		return "05_" + stage
	case "大学":
		return "06_" + stage
	case stageHomeworkDisplay:
		return "07_" + stage
	default:
		return "99_" + stage
	}
}

func normalizeMergeFolderPath(raw string) string {
	segs := strings.Split(raw, "/")
	out := make([]string, 0, len(segs))
	for i, seg := range segs {
		if i < len(segs)-1 && strings.HasSuffix(strings.ToLower(seg), mergeFolderSuffix) {
			continue
		}
		out = append(out, seg)
	}
	return strings.Join(out, "/")
}

func catalogBookFromLogical(logical string, partPaths []string, sizeBytes int64) CatalogBook {
	segs := strings.Split(logical, "/")
	base := path.Base(logical)
	title := strings.TrimSuffix(base, path.Ext(base))
	title = strings.TrimSpace(title)
	if title == "" {
		title = base
	}

	stage := "其他"
	subject := "综合"
	edition := ""
	grade := ""

	if len(segs) >= 1 {
		rawStage := strings.TrimSpace(segs[0])
		if rawStage == stageHomeworkOrigin {
			stage = stageHomeworkDisplay
			subject = "数学"
		} else if rawStage != "" {
			stage = rawStage
		}
	}

	dirStart := 1
	if len(segs) >= 3 && segs[0] != stageHomeworkOrigin {
		subject = strings.TrimSpace(segs[1])
		dirStart = 2
	} else if len(segs) == 2 && segs[0] != stageHomeworkOrigin {
		edition = ""
		dirStart = 1
	}

	var editionParts []string
	for i := dirStart; i < len(segs)-1; i++ {
		seg := strings.TrimSpace(segs[i])
		if seg == "" {
			continue
		}
		if grade == "" && looksLikeGradeFolder(seg) {
			grade = seg
			continue
		}
		editionParts = append(editionParts, seg)
	}
	edition = strings.Join(editionParts, " / ")

	if grade == "" {
		matches := gradePattern.FindAllString(title, 2)
		if len(matches) > 0 {
			grade = strings.Join(uniqueNonEmpty(matches), "")
		}
	}

	return CatalogBook{
		SourcePath: logical,
		Title:      title,
		Stage:      stage,
		Subject:    subject,
		Edition:    edition,
		Grade:      grade,
		PartCount:  maxInt(len(partPaths), 1),
		PartPaths:  partPaths,
		SizeBytes:  sizeBytes,
	}
}

func looksLikeGradeFolder(seg string) bool {
	if strings.Contains(seg, "版") || strings.Contains(seg, "出版社") {
		return false
	}
	return gradePattern.MatchString(seg)
}

func uniqueNonEmpty(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func validateCleanRepoPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsRune(raw, '\x00') || strings.ContainsRune(raw, '\\') {
		return "", ErrInvalidRepoPath
	}
	if strings.HasPrefix(raw, "/") || filepath.IsAbs(raw) {
		return "", ErrInvalidRepoPath
	}
	segs := strings.Split(raw, "/")
	cleaned := make([]string, 0, len(segs))
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." {
			return "", ErrInvalidRepoPath
		}
		cleaned = append(cleaned, seg)
	}
	return strings.Join(cleaned, "/"), nil
}

// ValidateAllowedRepoBlobPath guarantees raw points only to a PDF or numbered PDF chunk inside TapXWorld/ChinaTextbook.
func ValidateAllowedRepoBlobPath(raw string) (string, error) {
	clean, err := validateCleanRepoPath(raw)
	if err != nil {
		return "", err
	}
	lower := strings.ToLower(clean)
	if strings.HasSuffix(lower, ".pdf") || splitPDFPattern.MatchString(clean) {
		return clean, nil
	}
	return "", ErrInvalidRepoPath
}

// ValidateLogicalPDFPath ensures a logical textbook path ends with .pdf and has no traversal segments.
func ValidateLogicalPDFPath(raw string) (string, error) {
	clean, err := validateCleanRepoPath(raw)
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(strings.ToLower(clean), ".pdf") {
		return "", ErrInvalidRepoPath
	}
	return clean, nil
}

// RepoVendorRoot returns <vendorDir>/TapXWorld/ChinaTextbook.
func RepoVendorRoot(vendorDir string) string {
	return filepath.Join(strings.TrimSpace(vendorDir), filepath.FromSlash(ChinaTextbookRepo))
}

// IndexFilePath returns <vendorDir>/TapXWorld/ChinaTextbook/.alcor-index.json.
func IndexFilePath(vendorDir string) string {
	return filepath.Join(RepoVendorRoot(vendorDir), indexFileName)
}

// SaveCatalogIndex writes .alcor-index.json atomically inside vendorDir/TapXWorld/ChinaTextbook.
func SaveCatalogIndex(vendorDir string, idx CatalogIndexFile) error {
	if strings.TrimSpace(vendorDir) == "" {
		return errors.New("vendor directory is empty")
	}
	repoRoot := RepoVendorRoot(vendorDir)
	if err := os.MkdirAll(repoRoot, 0o755); err != nil {
		return err
	}
	idx.Repo = ChinaTextbookRepo
	idx.Branch = "master"
	if idx.UpdatedAt.IsZero() {
		idx.UpdatedAt = time.Now().UTC()
	}
	data, err := json.Marshal(idx)
	if err != nil {
		return err
	}
	target, err := resolveSafeTargetPath(repoRoot, indexFileName)
	if err != nil {
		return err
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// LoadCatalogIndex loads the cached .alcor-index.json, or falls back to parsing a blobless local .git repo.
func LoadCatalogIndex(vendorDir string) (*CatalogIndexFile, error) {
	if strings.TrimSpace(vendorDir) == "" {
		return nil, nil
	}
	repoRoot := RepoVendorRoot(vendorDir)
	idxPath := filepath.Join(repoRoot, indexFileName)
	if data, err := os.ReadFile(idxPath); err == nil {
		var idx CatalogIndexFile
		if err := json.Unmarshal(data, &idx); err == nil && len(idx.Books) > 0 {
			if idx.Source == "" {
				idx.Source = "cache"
			}
			return &idx, nil
		}
	}

	gitDir := filepath.Join(repoRoot, ".git")
	if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
		// Omit -l so a --filter=blob:none promisor clone reads trees purely locally without fetching 43 GB of blobs.
		cmd := exec.Command("git", "-c", "core.quotePath=false", "-C", repoRoot, "ls-tree", "-r", "HEAD")
		out, err := cmd.Output()
		if err == nil {
			books := buildCatalogFromLsOutput(out)
			if len(books) > 0 {
				idx := CatalogIndexFile{
					Repo:      ChinaTextbookRepo,
					Branch:    "master",
					Source:    "git_metadata",
					UpdatedAt: time.Now().UTC(),
					Books:     books,
				}
				_ = SaveCatalogIndex(vendorDir, idx)
				return &idx, nil
			}
		}
	}
	return nil, nil
}

func buildCatalogFromLsOutput(out []byte) []CatalogBook {
	books, err := ParseGitLsTree(out)
	if err != nil {
		return nil
	}
	return books
}

// CachedPDFRelPath returns the path relative to vendorDir for a cached ChinaTextbook PDF.
func CachedPDFRelPath(logicalSourcePath string) string {
	return path.Join(ChinaTextbookRepo, cachedPDFsSubdir, logicalSourcePath)
}

// ResolveVendorFilePath resolves a vendor-relative path under vendorDir with symlink escape protection.
func ResolveVendorFilePath(vendorDir, vendorRelPath string, createParents bool) (string, error) {
	if strings.TrimSpace(vendorDir) == "" {
		return "", ErrInvalidRepoPath
	}
	cleanRel, err := validateCleanRepoPath(vendorRelPath)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(vendorDir, 0o755); err != nil {
		return "", err
	}
	evalRoot, err := filepath.EvalSymlinks(vendorDir)
	if err != nil {
		return "", ErrInvalidRepoPath
	}
	target := filepath.Join(evalRoot, filepath.FromSlash(cleanRel))
	if createParents {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
	}
	return resolveSafeTargetPath(evalRoot, cleanRel)
}

// ResolveExistingVendorFile checks that a vendor-relative path points to an existing regular PDF file inside vendorDir.
func ResolveExistingVendorFile(vendorDir, vendorRelPath string) (string, int64, bool) {
	if strings.TrimSpace(vendorDir) == "" || strings.TrimSpace(vendorRelPath) == "" {
		return "", 0, false
	}
	cleanRel, err := validateCleanRepoPath(vendorRelPath)
	if err != nil {
		return "", 0, false
	}
	evalRoot, err := filepath.EvalSymlinks(vendorDir)
	if err != nil {
		return "", 0, false
	}
	target := filepath.Join(evalRoot, filepath.FromSlash(cleanRel))
	evalTarget, err := filepath.EvalSymlinks(target)
	if err != nil || !isSubpath(evalRoot, evalTarget) {
		return "", 0, false
	}
	info, err := os.Stat(evalTarget)
	if err != nil || !info.Mode().IsRegular() || info.Size() < 5 {
		return "", 0, false
	}
	if !hasPDFMagic(evalTarget) {
		return "", 0, false
	}
	return evalTarget, info.Size(), true
}

func resolveSafeTargetPath(rootDir, cleanRel string) (string, error) {
	evalRoot, err := filepath.EvalSymlinks(rootDir)
	if err != nil {
		return "", ErrInvalidRepoPath
	}
	target := filepath.Join(evalRoot, filepath.FromSlash(cleanRel))

	// Walk upward to the deepest existing ancestor so we can EvalSymlinks it and reject symlink escapes.
	cursor := target
	var suffix []string
	for {
		if _, err := os.Lstat(cursor); err == nil {
			evalAncestor, err := filepath.EvalSymlinks(cursor)
			if err != nil {
				return "", ErrInvalidRepoPath
			}
			if evalAncestor != evalRoot && !isSubpath(evalRoot, evalAncestor) {
				return "", ErrInvalidRepoPath
			}
			rebuilt := evalAncestor
			for i := len(suffix) - 1; i >= 0; i-- {
				rebuilt = filepath.Join(rebuilt, suffix[i])
			}
			if !isSubpath(evalRoot, rebuilt) {
				return "", ErrInvalidRepoPath
			}
			return rebuilt, nil
		}
		parent := filepath.Dir(cursor)
		if parent == cursor {
			return "", ErrInvalidRepoPath
		}
		suffix = append(suffix, filepath.Base(cursor))
		cursor = parent
	}
}

func isSubpath(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == "" || rel == "." || rel == ".." || filepath.IsAbs(rel) {
		return false
	}
	sep := string(os.PathSeparator)
	return !strings.HasPrefix(rel, ".."+sep)
}

func hasPDFMagic(filePath string) bool {
	f, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer f.Close()
	var hdr [5]byte
	n, err := f.Read(hdr[:])
	if err != nil || n < 5 {
		return false
	}
	return string(hdr[:]) == "%PDF-"
}
