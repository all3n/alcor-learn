package english1000h

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

var (
	ErrInvalidPath   = errs.ErrValidation.WithMessage("无效或越权的教程资源路径")
	ErrLessonMissing = errs.ErrNotFound.WithMessage("未找到指定教程章节，请先同步 ZuodaoTech/everyone-can-use-english 本地素材")
	ErrAssetMissing  = errs.ErrNotFound.WithMessage("未找到指定教程音图资源")

	allowedMarkdownRoots = map[string]bool{
		"1000-hours":         true,
		"book":               true,
		"new-edition-drafts": true,
	}

	allowedAssetMIMEs = map[string]string{
		".mp3":  "audio/mpeg",
		".wav":  "audio/wav",
		".ogg":  "audio/ogg",
		".m4a":  "audio/mp4",
		".svg":  "image/svg+xml",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".webp": "image/webp",
		".gif":  "image/gif",
	}

	numPrefixPattern = regexp.MustCompile(`^(\d+(?:\.\d+)*)`)
)

type catalogLessonMeta struct {
	Path    string
	Section string
	Group   string
	Title   string
	Order   int
}

// VendorStore provides read-only discovery and containment-checked access to
// data/vendor/ZuodaoTech/everyone-can-use-english.
type VendorStore struct {
	vendorDir string
}

// NewVendorStore builds a VendorStore rooted at vendorDir.
func NewVendorStore(vendorDir string) *VendorStore {
	return &VendorStore{vendorDir: strings.TrimSpace(vendorDir)}
}

func (s *VendorStore) repoRoot() (string, bool) {
	if s == nil || s.vendorDir == "" {
		return "", false
	}
	root := filepath.Join(s.vendorDir, filepath.FromSlash(VendorRepo))
	evalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(evalRoot)
	if err != nil || !info.IsDir() {
		return "", false
	}
	return evalRoot, true
}

// Installed reports whether core textbook directories exist under the vendor repo.
func (s *VendorStore) Installed() bool {
	root, ok := s.repoRoot()
	if !ok {
		return false
	}
	for _, sub := range []string{"1000-hours", "book"} {
		info, err := os.Stat(filepath.Join(root, sub))
		if err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

// ListCatalog enumerates lessons across 1000-hours, book, and new-edition-drafts in reading order.
func (s *VendorStore) ListCatalog() []catalogLessonMeta {
	root, ok := s.repoRoot()
	if !ok {
		return nil
	}

	raw := make([]catalogLessonMeta, 0, 128)
	for _, scanTop := range []string{"1000-hours", "book", "new-edition-drafts"} {
		topAbs := filepath.Join(root, scanTop)
		topEval, err := filepath.EvalSymlinks(topAbs)
		if err != nil || !isSubpath(root, topEval) {
			continue
		}
		_ = filepath.WalkDir(topEval, func(fullPath string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				if strings.HasPrefix(name, ".") || name == "node_modules" || name == "public" || name == "dist" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasPrefix(name, ".") || strings.ToLower(filepath.Ext(name)) != ".md" {
				return nil
			}
			evalFile, err := filepath.EvalSymlinks(fullPath)
			if err != nil || !isSubpath(root, evalFile) {
				return nil
			}
			rel, err := filepath.Rel(root, evalFile)
			if err != nil {
				return nil
			}
			relSlash := filepath.ToSlash(rel)
			if !isAllowedLessonRelPath(relSlash) {
				return nil
			}
			data, err := os.ReadFile(evalFile)
			if err != nil {
				return nil
			}
			section, group := classifyLesson(relSlash)
			title := ExtractMarkdownTitle(relSlash, string(data))
			raw = append(raw, catalogLessonMeta{
				Path:    relSlash,
				Section: section,
				Group:   group,
				Title:   title,
			})
			return nil
		})
	}

	sort.Slice(raw, func(i, j int) bool {
		return lessonSortKey(raw[i].Path) < lessonSortKey(raw[j].Path)
	})
	for i := range raw {
		raw[i].Order = i + 1
	}
	return raw
}

func isAllowedLessonRelPath(rel string) bool {
	clean, err := cleanRelPath(rel)
	if err != nil {
		return false
	}
	first := strings.SplitN(clean, "/", 2)[0]
	if !allowedMarkdownRoots[first] {
		return false
	}
	if strings.HasPrefix(clean, "1000-hours/enjoy-app/") {
		return false
	}
	return strings.HasSuffix(strings.ToLower(clean), ".md")
}

func classifyLesson(rel string) (section, group string) {
	switch {
	case strings.HasPrefix(rel, "1000-hours/sounds-of-american-english/"):
		return "sounds", "语音塑造（美式音标与发音）"
	case strings.HasPrefix(rel, "1000-hours/training-tasks/"):
		return "1000h", "训练任务与 AI 辅助"
	case strings.HasPrefix(rel, "1000-hours/self-training/"):
		return "1000h", "自我训练方法"
	case strings.HasPrefix(rel, "1000-hours/in-the-brain/"):
		return "1000h", "大脑内部机制"
	case strings.HasPrefix(rel, "1000-hours/"):
		return "1000h", "一千小时导论"
	case strings.HasPrefix(rel, "book/"):
		return "book", "人人都能用英语（2010）"
	case strings.HasPrefix(rel, "new-edition-drafts/"):
		return "drafts", "新版第一轮讲解"
	default:
		return "1000h", "其他资料"
	}
}

func lessonSortKey(rel string) string {
	switch {
	case rel == "1000-hours/intro.md":
		return "10_01_intro"
	case rel == "1000-hours/why.md":
		return "10_02_why"
	case rel == "1000-hours/what.md":
		return "10_03_what"
	case rel == "1000-hours/README.md" || rel == "1000-hours/index.md":
		return "10_04_" + rel
	case strings.HasPrefix(rel, "1000-hours/training-tasks/"):
		return "11_" + trainingTaskRank(rel) + "_" + naturalNameKey(path.Base(rel))
	case strings.HasPrefix(rel, "1000-hours/sounds-of-american-english/"):
		return "20_" + naturalNameKey(path.Base(rel))
	case strings.HasPrefix(rel, "1000-hours/self-training/"):
		return "30_" + naturalNameKey(path.Base(rel))
	case strings.HasPrefix(rel, "1000-hours/in-the-brain/"):
		return "40_" + naturalNameKey(path.Base(rel))
	case strings.HasPrefix(rel, "book/"):
		return "50_" + bookRank(rel) + "_" + naturalNameKey(path.Base(rel))
	case strings.HasPrefix(rel, "new-edition-drafts/"):
		return "60_" + naturalNameKey(rel)
	default:
		return "90_" + naturalNameKey(rel)
	}
}

func trainingTaskRank(rel string) string {
	base := path.Base(rel)
	order := map[string]string{
		"kick-off.md": "01", "procedures.md": "02", "ai.md": "03", "language.md": "04",
		"predicaments.md": "05", "revolution.md": "06", "ground.md": "07", "wonder.md": "08", "surprise.md": "09",
	}
	if r, ok := order[base]; ok {
		return r
	}
	return "99"
}

func bookRank(rel string) string {
	base := path.Base(rel)
	if base == "README.md" {
		return "00"
	}
	if base == "end.md" {
		return "90"
	}
	if strings.HasPrefix(base, "chapter") {
		numStr := strings.TrimSuffix(strings.TrimPrefix(base, "chapter"), ".md")
		if n, err := strconv.Atoi(numStr); err == nil {
			return padInt(n)
		}
	}
	return "50"
}

func naturalNameKey(name string) string {
	m := numPrefixPattern.FindStringSubmatch(name)
	if len(m) < 2 {
		return "9999_" + name
	}
	parts := strings.Split(m[1], ".")
	padded := make([]string, 0, 4)
	for _, p := range parts {
		n, _ := strconv.Atoi(p)
		padded = append(padded, padInt(n))
	}
	for len(padded) < 4 {
		padded = append(padded, "0000")
	}
	return strings.Join(padded, ".") + "_" + name
}

func padInt(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}

// ReadLesson reads a safe markdown file inside the vendor repository.
func (s *VendorStore) ReadLesson(relPath string) (string, string, string, string, error) {
	clean, err := cleanRelPath(relPath)
	if err != nil || !isAllowedLessonRelPath(clean) {
		return "", "", "", "", ErrInvalidPath
	}
	root, ok := s.repoRoot()
	if !ok {
		return "", "", "", "", ErrLessonMissing
	}
	evalFile, err := resolveRegularUnderRoot(root, clean)
	if err != nil {
		return "", "", "", "", ErrLessonMissing
	}
	data, err := os.ReadFile(evalFile)
	if err != nil {
		return "", "", "", "", ErrLessonMissing
	}
	raw := string(data)
	section, group := classifyLesson(clean)
	title := ExtractMarkdownTitle(clean, raw)
	return raw, section, group, title, nil
}

// ResolveAsset validates and resolves an audio or image file under the vendor repo.
func (s *VendorStore) ResolveAsset(relPath string) (string, string, error) {
	clean, err := cleanRelPath(relPath)
	if err != nil {
		return "", "", ErrInvalidPath
	}
	ext := strings.ToLower(path.Ext(clean))
	mime, ok := allowedAssetMIMEs[ext]
	if !ok {
		return "", "", ErrInvalidPath
	}
	first := strings.SplitN(clean, "/", 2)[0]
	if !allowedMarkdownRoots[first] {
		return "", "", ErrInvalidPath
	}
	root, ok := s.repoRoot()
	if !ok {
		return "", "", ErrAssetMissing
	}
	evalFile, err := resolveRegularUnderRoot(root, clean)
	if err != nil {
		return "", "", ErrAssetMissing
	}
	return evalFile, mime, nil
}

func resolveRegularUnderRoot(evalRoot, cleanRel string) (string, error) {
	target := filepath.Join(evalRoot, filepath.FromSlash(cleanRel))
	evalTarget, err := filepath.EvalSymlinks(target)
	if err != nil || !isSubpath(evalRoot, evalTarget) {
		return "", ErrInvalidPath
	}
	info, err := os.Stat(evalTarget)
	if err != nil || !info.Mode().IsRegular() {
		return "", ErrInvalidPath
	}
	return evalTarget, nil
}

func isAllowedAssetExt(rel string) bool {
	_, ok := allowedAssetMIMEs[strings.ToLower(path.Ext(rel))]
	return ok
}

func cleanRelPath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') || strings.ContainsRune(trimmed, '\\') {
		return "", ErrInvalidPath
	}
	if strings.HasPrefix(trimmed, "/") || filepath.IsAbs(trimmed) {
		return "", ErrInvalidPath
	}
	segs := strings.Split(trimmed, "/")
	out := make([]string, 0, len(segs))
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", ErrInvalidPath
		}
		out = append(out, seg)
	}
	return strings.Join(out, "/"), nil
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
