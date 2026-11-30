package plugins

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
)

func TestServiceInstallUpgradeRollbackAndUninstall(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	service := NewService(NewRepository(db), database.NewTransactor(db), Verifier{Trust: TrustStore{"test-key": publicKey}, HostVersion: Version{Minor: 1}, ABI: "alcor-json-v1", Catalog: NewCatalog()}, t.TempDir(), true)

	v1 := testManifest()
	v1.Version = "1.0.0"
	v1Directory := writePackageManifest(t, privateKey, minimalSourceWASM(false), v1)
	disabled := NewService(NewRepository(db), database.NewTransactor(db), Verifier{Trust: TrustStore{"test-key": publicKey}, HostVersion: Version{Minor: 1}, ABI: "alcor-json-v1", Catalog: NewCatalog()}, t.TempDir(), false)
	_, err = disabled.InstallDirectory(ctx, v1Directory, true, 7, "")
	assert.ErrorContains(t, err, "动态插件功能已关闭")
	installed, err := service.InstallDirectory(ctx, v1Directory, true, 7, "")
	require.NoError(t, err)
	assert.True(t, installed.Enabled)
	assert.Equal(t, "1.0.0", installed.CurrentVersion)
	staticV1 := testManifest()
	staticV1.ID = "org.alcor.static-source"
	staticV1.Version = "1.0.0"
	_, err = service.InstallDirectory(ctx, writePackageManifest(t, privateKey, staticSourceWASM(), staticV1), true, 7, "")
	require.NoError(t, err)
	output, err := service.Invoke(ctx, staticV1.ID, SourceV1, "fetch", []byte(`{"limit":1}`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"items":[]}`, string(output))

	v2 := testManifest()
	v2.Version = "1.1.0"
	installed, err = service.InstallDirectory(ctx, writePackageManifest(t, privateKey, minimalSourceWASM(false), v2), true, 7, "")
	require.NoError(t, err)
	assert.Equal(t, "1.1.0", installed.CurrentVersion)
	assert.Equal(t, "1.0.0", installed.PreviousVersion)

	installed, err = service.Rollback(ctx, v1.ID, 7)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", installed.CurrentVersion)
	assert.Equal(t, "1.1.0", installed.PreviousVersion)

	v3 := testManifest()
	v3.Version = "1.2.0"
	installed, err = service.InstallDirectory(ctx, writePackageManifest(t, privateKey, minimalSourceWASM(false), v3), false, 7, "")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", installed.CurrentVersion, "unapproved install must not activate")
	installed, err = service.Approve(ctx, v3.ID, v3.Version, 7)
	require.NoError(t, err)
	assert.Equal(t, "1.2.0", installed.CurrentVersion)

	_, err = service.SetUpdatePolicy(ctx, v1.ID, "major")
	assert.Error(t, err)
	installed, err = service.SetUpdatePolicy(ctx, v1.ID, UpdateMinor)
	require.NoError(t, err)
	assert.Equal(t, UpdateMinor, installed.UpdatePolicy)

	now := time.Now().UTC()
	require.NoError(t, db.Table("content_channels").Create(map[string]any{"name": "test", "slug": "test", "topic": "x", "plugin_id": v1.ID, "capability_version": SourceV1, "enabled": false, "schedule_minutes": 60, "config_json": "{}", "created_at": now, "updated_at": now}).Error)
	assert.Error(t, service.Uninstall(ctx, v1.ID, 7))
	require.NoError(t, db.Exec("DELETE FROM content_channels").Error)
	require.NoError(t, service.Uninstall(ctx, v1.ID, 7))
	_, err = service.Get(ctx, v1.ID)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func staticSourceWASM() []byte {
	header := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	types := []byte{0x01, 0x11, 0x03, 0x60, 0x01, 0x7f, 0x01, 0x7f, 0x60, 0x02, 0x7f, 0x7f, 0x01, 0x7e, 0x60, 0x02, 0x7f, 0x7f, 0x00}
	functions := []byte{0x03, 0x05, 0x04, 0x00, 0x02, 0x01, 0x01}
	memory := []byte{0x05, 0x03, 0x01, 0x00, 0x01}
	exports := []byte{0x07, 0x2f, 0x05, 0x06, 'm', 'e', 'm', 'o', 'r', 'y', 0x02, 0x00, 0x05, 'a', 'l', 'l', 'o', 'c', 0x00, 0x00, 0x07, 'd', 'e', 'a', 'l', 'l', 'o', 'c', 0x00, 0x01, 0x08, 'v', 'a', 'l', 'i', 'd', 'a', 't', 'e', 0x00, 0x02, 0x05, 'f', 'e', 't', 'c', 'h', 0x00, 0x03}
	codePayload := []byte{0x04, 0x05, 0x00, 0x41, 0x80, 0x08, 0x0b, 0x02, 0x00, 0x0b, 0x04, 0x00, 0x42, 0x00, 0x0b, 0x04, 0x00, 0x42, 0x0c, 0x0b}
	code := append([]byte{0x0a, byte(len(codePayload))}, codePayload...)
	data := []byte{0x0b, 0x12, 0x01, 0x00, 0x41, 0x00, 0x0b, 0x0c, '{', '"', 'i', 't', 'e', 'm', 's', '"', ':', '[', ']', '}'}
	return append(append(append(append(append(append(header, types...), functions...), memory...), exports...), code...), data...)
}

func TestHTTPRegistryDownloadsVerifiedRelativePackage(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	dir := writePackage(t, privateKey, minimalSourceWASM(false))
	archive := zipPackage(t, dir)
	digest := sha256.Sum256(archive)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.json":
			_ = json.NewEncoder(w).Encode(RegistryIndex{Plugins: []RegistryEntry{{PluginID: testManifest().ID, Version: "1.0.0", Path: "fixture.zip", SHA256: hex.EncodeToString(digest[:])}}})
		case "/fixture.zip":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	registry := HTTPRegistry{BaseURL: server.URL, AllowHTTP: true}
	downloaded, cleanup, err := registry.FetchPackage(context.Background(), testManifest().ID, "1.0.0")
	require.NoError(t, err)
	defer cleanup()
	_, err = os.Stat(filepath.Join(downloaded, manifestFilename))
	require.NoError(t, err)
}

func TestSelectUpdateRespectsPolicy(t *testing.T) {
	entries := []RegistryEntry{{Version: "1.0.1"}, {Version: "1.2.0"}, {Version: "2.0.0"}}
	entry, ok := SelectUpdate("1.0.0", UpdatePatch, entries)
	assert.True(t, ok)
	assert.Equal(t, "1.0.1", entry.Version)
	entry, ok = SelectUpdate("1.0.0", UpdateMinor, entries)
	assert.True(t, ok)
	assert.Equal(t, "1.2.0", entry.Version)
	_, ok = SelectUpdate("1.0.0", UpdateManual, entries)
	assert.False(t, ok)
}

func TestPermissionsExpanded(t *testing.T) {
	base := testManifest().Permissions
	same := base
	assert.False(t, permissionsExpanded(base, same))
	expanded := base
	expanded.NetworkDomains = []string{"news.example.com"}
	assert.True(t, permissionsExpanded(base, expanded))
	expanded = base
	expanded.Budget.MemoryMiB++
	assert.True(t, permissionsExpanded(base, expanded))
}

func zipPackage(t *testing.T, dir string) []byte {
	t.Helper()
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, name := range []string{manifestFilename, wasmFilename, checksumFilename, signatureFilename} {
		entry, err := writer.Create(name)
		require.NoError(t, err)
		input, err := os.Open(filepath.Join(dir, name))
		require.NoError(t, err)
		_, err = io.Copy(entry, input)
		_ = input.Close()
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return output.Bytes()
}
