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

func TestSpeechProviderConfiguration(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "test")
	t.Setenv("SPEECH_FIXTURE_KEY", "private-fixture")
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("speech:\n  providers:\n    google:\n      type: google\n      api_key: '${env:SPEECH_FIXTURE_KEY}'\n    youdao:\n      type: youdao\n      voices:\n        - {name: exiaomei, locale: ru-RU, label: 俄小美}\n"), 0600))
	cfg, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, "private-fixture", cfg.Speech.Providers["google"].APIKey)
	require.Equal(t, "ru-RU", cfg.Speech.Providers["youdao"].Voices[0].Locale)
	cfg.Speech.Providers["browser"] = SpeechProviderConfig{Type: "unknown", APIKey: "private-fixture"}
	err = cfg.Validate()
	require.Error(t, err)
	require.NotContains(t, err.Error(), "private-fixture")
}

func TestLoadFileAndEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("server:\n  addr: \":9000\"\ndatabase:\n  driver: mysql\n  dsn: x\n"), 0o600))
	t.Setenv("ALCOR_DATABASE_DRIVER", "postgres")

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, ":9000", cfg.Server.Addr)
	assert.Equal(t, "postgres", cfg.Database.Driver, "env must override file")
}

func TestValidateRejectsDefaultSecretInRelease(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ALCOR_SERVER_MODE", "release")
	_, err := Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "jwt_secret")
}

func TestSecretsAreLiteralYAMLValuesAndErrorsAreSafe(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	path := filepath.Join(dir, "config.yaml")
	secret := "token'\nserver:\n  mode: release\n# injected"
	t.Setenv("FIXTURE_LITERAL_KEY", secret)
	require.NoError(t, os.WriteFile(path, []byte("llm:\n  deepseek:\n    api_key: '${env:FIXTURE_LITERAL_KEY}'\n"), 0600))
	cfg, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, secret, cfg.Providers["deepseek"].APIKey)
	require.Equal(t, "debug", cfg.Server.Mode)
	require.NoError(t, os.WriteFile(path, []byte("server:\n  write_timeout: '${env:FIXTURE_LITERAL_KEY}'\n"), 0600))
	_, err = Load(path)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "token")
	_, err = InterpolateSecrets([]byte("'${env:FIXTURE_LITERAL_KEY}': value\n"), nil)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "token")
}

func TestDefaultUserConfigDiscoveryAndSecretFallback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("ALCOR_SERVER_MODE", "debug")
	t.Setenv("FIXTURE_USER_KEY", "")
	configDir := filepath.Join(dir, DefaultUserConfigDirRel)
	require.NoError(t, os.MkdirAll(configDir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.secret"), []byte("export FIXTURE_USER_KEY='fixture-only'\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte("server:\n  addr: ':18995'\nllm:\n  deepseek:\n    api_key: '${env:FIXTURE_USER_KEY}'\n"), 0600))
	cfg, err := Load("")
	require.NoError(t, err)
	require.Equal(t, ":18995", cfg.Server.Addr)
	require.Equal(t, "fixture-only", cfg.Providers["deepseek"].APIKey)
	explicitDir := t.TempDir()
	explicitPath := filepath.Join(explicitDir, "config.yaml")
	require.NoError(t, os.WriteFile(explicitPath, []byte("llm:\n  deepseek:\n    api_key: '${env:FIXTURE_USER_KEY}'\n"), 0600))
	cfg, err = Load(explicitPath)
	require.NoError(t, err)
	require.Equal(t, "fixture-only", cfg.Providers["deepseek"].APIKey)
	require.NoError(t, os.WriteFile(filepath.Join(explicitDir, "config.secret"), []byte("FIXTURE_USER_KEY=sibling-only\n"), 0600))
	cfg, err = Load(explicitPath)
	require.NoError(t, err)
	require.Equal(t, "sibling-only", cfg.Providers["deepseek"].APIKey)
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

func TestDatasetsVendorDirConfigAndResolution(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "test")
	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, "data/vendor", cfg.Datasets.VendorDir)

	t.Setenv("ALCOR_DATASETS_VENDOR_DIR", "/tmp/custom-vendor")
	cfg, err = Load("")
	require.NoError(t, err)
	assert.Equal(t, "/tmp/custom-vendor", cfg.Datasets.VendorDir)
	assert.Equal(t, "/tmp/custom-vendor", ResolveVendorDir(cfg.Datasets.VendorDir))

	// Simulate running from server/ subdirectory when ../data/vendor exists
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "data", "vendor"), 0o755))
	sub := filepath.Join(root, "server")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(sub))
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	assert.Equal(t, filepath.Join("..", "data", "vendor"), ResolveVendorDir("data/vendor"))
}
