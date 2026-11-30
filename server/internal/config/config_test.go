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
	t.Setenv("ALCOR_SERVER_MODE", "test")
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
	t.Setenv("ALCOR_SERVER_MODE", "test")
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

func TestSecretInterpolationAndLLMProviders(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	cfgPath := filepath.Join(dir, "config.yaml")
	secretPath := filepath.Join(dir, "config.secret")

	yamlContent := `
llm:
  default: "deepseek/deepseek-chat"
  deepseek:
    base_url: "https://api.deepseek.com/v1"
    api_key: '${env:TEST_DEEPSEEK_API_KEY}'
    models:
      - "deepseek-chat"
      - "deepseek-reasoner"
  openai:
    api_key: '${env:TEST_OPENAI_API_KEY}'
    model: "gpt-4o-mini"
`
	require.NoError(t, os.WriteFile(cfgPath, []byte(yamlContent), 0o600))

	// 1. Neither env nor config.secret has TEST_DEEPSEEK_API_KEY -> must fail immediately
	_, err := Load(cfgPath)
	require.Error(t, err)
	assert.ErrorContains(t, err, "missing required secret or environment variable: TEST_DEEPSEEK_API_KEY")

	// 2. Write config.secret -> should resolve from secret file
	require.NoError(t, os.WriteFile(secretPath, []byte("# comment\nTEST_DEEPSEEK_API_KEY=secret-from-file\nTEST_OPENAI_API_KEY=\"openai-from-file\"\n"), 0o600))
	cfg, err := Load(cfgPath)
	require.NoError(t, err)
	assert.Equal(t, "secret-from-file", cfg.Providers["deepseek"].APIKey)
	assert.Equal(t, "openai-from-file", cfg.Providers["openai"].APIKey)

	// 3. Environment variable takes precedence over config.secret
	t.Setenv("TEST_DEEPSEEK_API_KEY", "secret-from-env")
	cfg, err = Load(cfgPath)
	require.NoError(t, err)
	assert.Equal(t, "secret-from-env", cfg.Providers["deepseek"].APIKey)

	// 4. Models are formatted as provider/model
	models := cfg.AvailableModels()
	require.Len(t, models, 3)
	assert.Equal(t, "deepseek/deepseek-chat", models[0].ID)
	assert.Equal(t, "deepseek/deepseek-reasoner", models[1].ID)
	assert.Equal(t, "openai/gpt-4o-mini", models[2].ID)
	assert.Equal(t, "deepseek/deepseek-chat", cfg.DefaultModelID())
}
