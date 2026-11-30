package config

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, "sqlite", cfg.Database.Driver)
	assert.Equal(t, ":8080", cfg.Server.Addr)
	assert.Equal(t, 72*time.Hour, cfg.Auth.TokenTTL)
}

func TestLoadFileAndEnvOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("server:\n  addr: \":9000\"\ndatabase:\n  driver: mysql\n  dsn: x\n"), 0o600))
	t.Setenv("ALCOR_DATABASE_DRIVER", "postgres")

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, ":9000", cfg.Server.Addr)
	assert.Equal(t, "postgres", cfg.Database.Driver, "env must override file")
}

func TestValidateRejectsDefaultSecretInRelease(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "release")
	_, err := Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "jwt_secret")
}

func TestPluginTrustAndRegistryValidation(t *testing.T) {
	publicKey, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	cfg, err := Load("")
	require.NoError(t, err)
	cfg.Plugins.TrustedKeys = map[string]string{"test": base64.StdEncoding.EncodeToString(publicKey)}
	cfg.Plugins.Registries = map[string]string{"official": "https://plugins.example.test"}
	require.NoError(t, cfg.Validate())
	cfg.Plugins.Registries["official"] = "http://plugins.example.test"
	err = cfg.Validate()
	assert.ErrorContains(t, err, "HTTPS")
}
