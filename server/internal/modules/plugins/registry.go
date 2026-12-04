package plugins

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type RegistryEntry struct {
	PluginID string `json:"plugin_id"`
	Version  string `json:"version"`
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
}

type RegistryIndex struct {
	Plugins []RegistryEntry `json:"plugins"`
}

type Registry interface {
	Available(context.Context, string) ([]RegistryEntry, error)
	FetchPackage(context.Context, string, string) (string, func(), error)
}

type HTTPRegistry struct {
	BaseURL   string
	Client    *http.Client
	AllowHTTP bool
	MaxBytes  int64
}

func (r HTTPRegistry) Available(ctx context.Context, pluginID string) ([]RegistryEntry, error) {
	base, err := r.baseURL()
	if err != nil {
		return nil, err
	}
	indexURL := *base
	indexURL.Path = path.Join(indexURL.Path, "index.json")
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, indexURL.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := r.clientFor(base).Do(request)
	if err != nil {
		return nil, fmt.Errorf("download registry index: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry index returned %s", response.Status)
	}
	var index RegistryIndex
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&index); err != nil {
		return nil, fmt.Errorf("decode registry index: %w", err)
	}
	entries := make([]RegistryEntry, 0)
	for _, entry := range index.Plugins {
		if entry.PluginID != pluginID {
			continue
		}
		if _, err := ParseVersion(entry.Version); err != nil {
			return nil, fmt.Errorf("registry version: %w", err)
		}
		if !validRegistryPath(entry.Path) {
			return nil, fmt.Errorf("registry package path must be relative")
		}
		if digest, err := hex.DecodeString(entry.SHA256); err != nil || len(digest) != sha256.Size {
			return nil, fmt.Errorf("registry package checksum is invalid")
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (r HTTPRegistry) FetchPackage(ctx context.Context, pluginID, version string) (string, func(), error) {
	entries, err := r.Available(ctx, pluginID)
	if err != nil {
		return "", func() {}, err
	}
	var selected *RegistryEntry
	for index := range entries {
		if entries[index].Version == version {
			selected = &entries[index]
			break
		}
	}
	if selected == nil {
		return "", func() {}, fmt.Errorf("plugin %s version %s is not in registry", pluginID, version)
	}
	base, _ := r.baseURL()
	packageURL := *base
	packageURL.Path = path.Join(packageURL.Path, selected.Path)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, packageURL.String(), nil)
	if err != nil {
		return "", func() {}, err
	}
	response, err := r.clientFor(base).Do(request)
	if err != nil {
		return "", func() {}, fmt.Errorf("download plugin package: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", func() {}, fmt.Errorf("plugin package returned %s", response.Status)
	}
	maxBytes := r.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 64 << 20
	}
	tempDir, err := os.MkdirTemp("", "alcor-plugin-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(tempDir) }
	archivePath := filepath.Join(tempDir, "package.zip")
	archive, err := os.OpenFile(archivePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		cleanup()
		return "", func() {}, err
	}
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(archive, hash), io.LimitReader(response.Body, maxBytes+1))
	closeErr := archive.Close()
	if copyErr != nil || closeErr != nil || written > maxBytes {
		cleanup()
		return "", func() {}, fmt.Errorf("plugin package exceeds limit or could not be saved")
	}
	if hex.EncodeToString(hash.Sum(nil)) != strings.ToLower(selected.SHA256) {
		cleanup()
		return "", func() {}, fmt.Errorf("registry package checksum mismatch")
	}
	packageDir := filepath.Join(tempDir, "package")
	if err := extractPluginArchive(archivePath, packageDir); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return packageDir, cleanup, nil
}

func (r HTTPRegistry) baseURL() (*url.URL, error) {
	base, err := url.Parse(r.BaseURL)
	insecureScheme := base.Scheme != "https" && (!r.AllowHTTP || base.Scheme != "http")
	if err != nil || base.Host == "" || insecureScheme {
		return nil, fmt.Errorf("registry URL must use HTTPS")
	}
	base.RawQuery, base.Fragment = "", ""
	return base, nil
}
func (r HTTPRegistry) clientFor(base *url.URL) *http.Client {
	client := *http.DefaultClient
	if r.Client != nil {
		client = *r.Client
	}
	client.CheckRedirect = func(request *http.Request, _ []*http.Request) error {
		if request.URL.Scheme != base.Scheme || !strings.EqualFold(request.URL.Host, base.Host) {
			return fmt.Errorf("registry redirect left trusted origin")
		}
		return nil
	}
	return &client
}
func validRegistryPath(value string) bool {
	return value != "" && !strings.HasPrefix(value, "/") && path.Clean(value) == value && !strings.HasPrefix(value, "../")
}

func extractPluginArchive(archivePath, destination string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open plugin archive: %w", err)
	}
	defer reader.Close()
	allowed := map[string]bool{manifestFilename: true, wasmFilename: true, checksumFilename: true, signatureFilename: true, "README.md": true}
	if err := os.MkdirAll(destination, 0o700); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, file := range reader.File {
		if !allowed[file.Name] || file.FileInfo().IsDir() || file.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("plugin archive contains invalid path %q", file.Name)
		}
		if seen[file.Name] {
			return fmt.Errorf("plugin archive contains duplicate %q", file.Name)
		}
		seen[file.Name] = true
		if file.UncompressedSize64 > 64<<20 {
			return fmt.Errorf("plugin archive member is too large")
		}
		input, err := file.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(input, 64<<20+1))
		_ = input.Close()
		if err != nil || len(data) > 64<<20 {
			return fmt.Errorf("read plugin archive member %q", file.Name)
		}
		if err := os.WriteFile(filepath.Join(destination, file.Name), data, 0o600); err != nil {
			return err
		}
	}
	for _, required := range []string{manifestFilename, wasmFilename, checksumFilename, signatureFilename} {
		if !seen[required] {
			return fmt.Errorf("plugin archive is missing %s", required)
		}
	}
	return nil
}

func SelectUpdate(current, policy string, entries []RegistryEntry) (RegistryEntry, bool) {
	currentVersion, err := ParseVersion(current)
	if err != nil || policy == UpdateManual {
		return RegistryEntry{}, false
	}
	var selected RegistryEntry
	found := false
	for _, entry := range entries {
		version, err := ParseVersion(entry.Version)
		if err != nil || compareVersion(version, currentVersion) <= 0 {
			continue
		}
		if policy == UpdatePatch && (version.Major != currentVersion.Major || version.Minor != currentVersion.Minor) {
			continue
		}
		if policy == UpdateMinor && version.Major != currentVersion.Major {
			continue
		}
		if !found {
			selected, found = entry, true
			continue
		}
		selectedVersion, _ := ParseVersion(selected.Version)
		if compareVersion(version, selectedVersion) > 0 {
			selected = entry
		}
	}
	return selected, found
}
