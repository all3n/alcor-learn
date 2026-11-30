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
	service := NewService(NewRepository(db), database.NewTransactor(db), Verifier{Trust: TrustStore{"test-key": publicKey}, HostVersion: Version{Minor: 1}, ABI: "alcor-json-v1", Catalog: NewCatalog()}, t.TempDir())

	v1 := testManifest()
	v1.Version = "1.0.0"
	installed, err := service.InstallDirectory(ctx, writePackageManifest(t, privateKey, minimalSourceWASM(false), v1), true, 7, "")
	require.NoError(t, err)
	assert.True(t, installed.Enabled)
	assert.Equal(t, "1.0.0", installed.CurrentVersion)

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
