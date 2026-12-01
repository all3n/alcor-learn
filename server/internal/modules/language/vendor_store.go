package language

import (
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

var (
	ErrDisallowedVendorRepo = errs.ErrValidation.WithMessage("仅支持受控的本地开源词库仓库：lilinji/English 与 Badestrand/russian-dictionary")
	ErrInvalidVendorPath    = errs.ErrValidation.WithMessage("无效或越权的本地词库文件路径")
	ErrVendorFileNotFound   = errs.ErrNotFound.WithMessage("本地 data/vendor 下未找到指定词表文件")
)

type vendorRepoSpec struct {
	Repo         string
	LanguageCode string
	RepoURL      string
	License      string
	AllowedExts  map[string]bool
}

var registeredVendorRepos = []vendorRepoSpec{
	{
		Repo:         "lilinji/English",
		LanguageCode: "en",
		RepoURL:      "https://github.com/lilinji/English",
		License:      "CC BY-NC-SA 4.0 (仅限个人非商业学习)",
		AllowedExts:  map[string]bool{".xlsx": true, ".txt": true, ".csv": true, ".tsv": true},
	},
	{
		Repo:         "Badestrand/russian-dictionary",
		LanguageCode: "ru",
		RepoURL:      "https://github.com/Badestrand/russian-dictionary",
		License:      "CC BY-SA 4.0 (OpenRussian.org)",
		AllowedExts:  map[string]bool{".csv": true, ".tsv": true, ".txt": true},
	},
}

func findVendorRepoSpec(repoKey string) (vendorRepoSpec, bool) {
	trimmed := strings.TrimSpace(repoKey)
	for _, spec := range registeredVendorRepos {
		if strings.EqualFold(spec.Repo, trimmed) {
			return spec, true
		}
	}
	return vendorRepoSpec{}, false
}

// VendorStore manages read-only discovery and safe file access under data/vendor.
type VendorStore struct {
	rootDir string
}

// NewVendorStore creates a VendorStore rooted at rootDir.
func NewVendorStore(rootDir string) *VendorStore {
	return &VendorStore{rootDir: strings.TrimSpace(rootDir)}
}

// ListCatalogs scans registered vendor repositories under rootDir (optionally filtered by languageCode).
func (s *VendorStore) ListCatalogs(languageCode string) []VendorCatalogDTO {
	code := normalizeCode(languageCode)
	out := make([]VendorCatalogDTO, 0, len(registeredVendorRepos))
	for _, spec := range registeredVendorRepos {
		if code != "" && spec.LanguageCode != code {
			continue
		}
		files := s.scanRepoFiles(spec)
		out = append(out, VendorCatalogDTO{
			Repo:         spec.Repo,
			LanguageCode: spec.LanguageCode,
			RepoURL:      spec.RepoURL,
			License:      spec.License,
			Installed:    len(files) > 0,
			FileCount:    len(files),
			Files:        files,
		})
	}
	return out
}

func (s *VendorStore) scanRepoFiles(spec vendorRepoSpec) []VendorFileDTO {
	if s == nil || s.rootDir == "" {
		return []VendorFileDTO{}
	}
	repoRoot := filepath.Join(s.rootDir, filepath.FromSlash(spec.Repo))
	evalRoot, err := filepath.EvalSymlinks(repoRoot)
	if err != nil {
		return []VendorFileDTO{}
	}
	rootInfo, err := os.Stat(evalRoot)
	if err != nil || !rootInfo.IsDir() {
		return []VendorFileDTO{}
	}

	files := make([]VendorFileDTO, 0, 32)
	_ = filepath.WalkDir(evalRoot, func(fullPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if fullPath != evalRoot && (strings.HasPrefix(name, ".") || name == "assets") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if !spec.AllowedExts[ext] {
			return nil
		}
		// Ensure symlinks do not escape repo root and target is a regular file
		evalTarget, err := filepath.EvalSymlinks(fullPath)
		if err != nil || !isSubpath(evalRoot, evalTarget) {
			return nil
		}
		info, err := os.Stat(evalTarget)
		if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 {
			return nil
		}

		rel, err := filepath.Rel(evalRoot, evalTarget)
		if err != nil || !isCleanRelative(rel) {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		group := "根目录"
		if idx := strings.IndexByte(relSlash, '/'); idx > 0 {
			group = relSlash[:idx]
		}
		title := strings.TrimSuffix(filepath.Base(relSlash), filepath.Ext(relSlash))
		files = append(files, VendorFileDTO{
			RelativePath: relSlash,
			Group:        group,
			Title:        title,
			Format:       strings.TrimPrefix(ext, "."),
			SizeBytes:    info.Size(),
		})
		return nil
	})

	sort.Slice(files, func(i, j int) bool {
		if files[i].Group != files[j].Group {
			return files[i].Group < files[j].Group
		}
		return files[i].RelativePath < files[j].RelativePath
	})
	return files
}

// ReadVendorFile safely reads a dataset file inside a registered local vendor repository.
func (s *VendorStore) ReadVendorFile(repoKey, relPath string) ([]byte, string, error) {
	spec, ok := findVendorRepoSpec(repoKey)
	if !ok {
		return nil, "", ErrDisallowedVendorRepo
	}
	cleanRel, err := validateVendorRelativePath(relPath, spec.AllowedExts)
	if err != nil {
		return nil, "", err
	}
	if s == nil || s.rootDir == "" {
		return nil, "", ErrVendorFileNotFound
	}

	repoRoot := filepath.Join(s.rootDir, filepath.FromSlash(spec.Repo))
	evalRoot, err := filepath.EvalSymlinks(repoRoot)
	if err != nil {
		return nil, "", ErrVendorFileNotFound
	}

	targetPath := filepath.Join(evalRoot, filepath.FromSlash(cleanRel))
	evalTarget, err := filepath.EvalSymlinks(targetPath)
	if err != nil {
		// Detect symlinks pointing to non-existent external paths vs missing normal files
		if linfo, lerr := os.Lstat(targetPath); lerr == nil && linfo.Mode()&os.ModeSymlink != 0 {
			return nil, "", ErrInvalidVendorPath
		}
		if os.IsNotExist(err) {
			return nil, "", ErrVendorFileNotFound
		}
		return nil, "", ErrInvalidVendorPath
	}

	if !isSubpath(evalRoot, evalTarget) {
		return nil, "", ErrInvalidVendorPath
	}

	info, err := os.Stat(evalTarget)
	if err != nil || !info.Mode().IsRegular() {
		return nil, "", ErrVendorFileNotFound
	}
	if info.Size() > maxUploadFileBytes {
		return nil, "", errs.ErrValidation.WithMessage("本地词表文件超过 15 MiB 大小限制")
	}

	f, err := os.Open(evalTarget)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxUploadFileBytes+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(data)) > maxUploadFileBytes {
		return nil, "", errs.ErrValidation.WithMessage("本地词表文件超过 15 MiB 大小限制")
	}
	return data, path.Base(cleanRel), nil
}

func validateVendorRelativePath(raw string, allowedExts map[string]bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsRune(raw, '\x00') || strings.ContainsRune(raw, '\\') {
		return "", ErrInvalidVendorPath
	}
	if strings.HasPrefix(raw, "/") || filepath.IsAbs(raw) {
		return "", ErrInvalidVendorPath
	}
	segs := strings.Split(raw, "/")
	cleaned := make([]string, 0, len(segs))
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." {
			return "", ErrInvalidVendorPath
		}
		cleaned = append(cleaned, seg)
	}
	rel := strings.Join(cleaned, "/")
	ext := strings.ToLower(path.Ext(rel))
	if !allowedExts[ext] {
		return "", ErrInvalidVendorPath
	}
	return rel, nil
}

func isSubpath(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return isCleanRelative(rel)
}

func isCleanRelative(rel string) bool {
	if rel == "" || rel == "." || rel == ".." || filepath.IsAbs(rel) {
		return false
	}
	sep := string(os.PathSeparator)
	return !strings.HasPrefix(rel, ".."+sep)
}
