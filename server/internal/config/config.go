// Package config loads application configuration from a YAML file (defaulting
// to ~/.config/alcor-learn/config.yaml when present), resolves ${env:KEY}
// placeholders from environment variables or ~/.config/alcor-learn/config.secret,
// and applies ALCOR_* environment overrides.
package config

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// EnvPrefix is the prefix for environment overrides, e.g. ALCOR_DATABASE_DRIVER.
const EnvPrefix = "ALCOR"

// DefaultUserConfigDirRel is the relative path under the user's home directory.
const DefaultUserConfigDirRel = ".config/alcor-learn"

// Config is the root configuration object.
type Config struct {
	Server     ServerConfig                 `mapstructure:"server"`
	Database   DatabaseConfig               `mapstructure:"database"`
	Auth       AuthConfig                   `mapstructure:"auth"`
	Log        LogConfig                    `mapstructure:"log"`
	Bootstrap  BootstrapConfig              `mapstructure:"bootstrap"`
	Plugins    PluginsConfig                `mapstructure:"plugins"`
	Content    ContentConfig                `mapstructure:"content"`
	Datasets   DatasetsConfig               `mapstructure:"datasets"`
	Speech     SpeechConfig                 `mapstructure:"speech"`
	LLM        map[string]any               `mapstructure:"llm"`
	Providers  map[string]LLMProviderConfig `mapstructure:"-"`
	LLMDefault string                       `mapstructure:"-"`
	LLMTimeout time.Duration                `mapstructure:"-"`
}

type DatasetsConfig struct {
	VendorDir string `mapstructure:"vendor_dir"`
}

type SpeechConfig struct {
	Providers map[string]SpeechProviderConfig `mapstructure:"providers"`
}

type SpeechVoiceConfig struct {
	Name   string `mapstructure:"name" json:"name"`
	Locale string `mapstructure:"locale" json:"locale"`
	Label  string `mapstructure:"label" json:"label"`
}

type SpeechProviderConfig struct {
	Type        string              `mapstructure:"type"`
	Label       string              `mapstructure:"label"`
	APIKey      string              `mapstructure:"api_key" json:"-"`
	AccessToken string              `mapstructure:"access_token" json:"-"`
	AppKey      string              `mapstructure:"app_key" json:"-"`
	AppSecret   string              `mapstructure:"app_secret" json:"-"`
	Voices      []SpeechVoiceConfig `mapstructure:"voices"`
}

// LLMProviderConfig configures one LLM provider (first-level key under llm:).
type LLMProviderConfig struct {
	Name    string   `json:"name"`
	BaseURL string   `json:"base_url"`
	APIKey  string   `json:"-"` // never serialized to JSON or logs
	Model   string   `json:"model"`
	Models  []string `json:"models"`
}

// LLMModelDescriptor describes an available provider/model option for the UI.
type LLMModelDescriptor struct {
	ID       string `json:"id"`       // "provider/model"
	Provider string `json:"provider"` // e.g. "deepseek"
	Model    string `json:"model"`    // e.g. "deepseek-chat"
}

// AvailableModels returns all configured models formatted as "provider/model".
func (c *Config) AvailableModels() []LLMModelDescriptor {
	if len(c.Providers) == 0 {
		return []LLMModelDescriptor{}
	}
	names := make([]string, 0, len(c.Providers))
	for k := range c.Providers {
		names = append(names, k)
	}
	sort.Strings(names)
	var out []LLMModelDescriptor
	seen := map[string]bool{}
	for _, pName := range names {
		p := c.Providers[pName]
		var models []string
		if p.Model != "" {
			models = append(models, p.Model)
		}
		models = append(models, p.Models...)
		for _, m := range models {
			m = strings.TrimSpace(m)
			if m == "" {
				continue
			}
			full := pName + "/" + m
			if seen[full] {
				continue
			}
			seen[full] = true
			out = append(out, LLMModelDescriptor{
				ID:       full,
				Provider: pName,
				Model:    m,
			})
		}
	}
	return out
}

// DefaultModelID returns the default "provider/model" ID.
func (c *Config) DefaultModelID() string {
	models := c.AvailableModels()
	if len(models) == 0 {
		return ""
	}
	if c.LLMDefault != "" {
		for _, m := range models {
			if m.ID == c.LLMDefault {
				return m.ID
			}
		}
		// If LLMDefault was specified as just a provider name, pick its first model.
		for _, m := range models {
			if m.Provider == c.LLMDefault {
				return m.ID
			}
		}
	}
	return models[0].ID
}

// ResolveModel looks up the provider config and model name for a "provider/model" ID (or default if empty).
func (c *Config) ResolveModel(modelID string) (LLMProviderConfig, string, string, error) {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		modelID = c.DefaultModelID()
	}
	if modelID == "" {
		return LLMProviderConfig{}, "", "", errors.New("未配置任何可用的 AI 模型 (请在 config.yaml 的 llm 下配置 provider)")
	}
	parts := strings.SplitN(modelID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return LLMProviderConfig{}, "", "", fmt.Errorf("模型标识格式应为 provider/model: %q", modelID)
	}
	prov, ok := c.Providers[parts[0]]
	if !ok {
		return LLMProviderConfig{}, "", "", fmt.Errorf("未找到 AI Provider %q", parts[0])
	}
	return prov, parts[1], parts[0] + "/" + parts[1], nil
}

// ServerConfig controls the HTTP server.
type ServerConfig struct {
	Addr            string        `mapstructure:"addr"`
	Mode            string        `mapstructure:"mode"` // debug | release | test
	ServeWeb        bool          `mapstructure:"serve_web"`
	CORSOrigins     []string      `mapstructure:"cors_origins"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

// DatabaseConfig selects the database driver and connection pool.
type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"` // sqlite | mysql | postgres
	DSN             string        `mapstructure:"dsn"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	AutoMigrate     bool          `mapstructure:"auto_migrate"`
	LogLevel        string        `mapstructure:"log_level"` // silent | error | warn | info
}

// AuthConfig controls token issuing and self-registration.
type AuthConfig struct {
	JWTSecret     string        `mapstructure:"jwt_secret"`
	TokenTTL      time.Duration `mapstructure:"token_ttl"`
	AllowRegister bool          `mapstructure:"allow_register"`
}

// LogConfig controls the structured logger.
type LogConfig struct {
	Level  string `mapstructure:"level"`  // debug | info | warn | error
	Format string `mapstructure:"format"` // text | json
}

// BootstrapConfig creates the first admin when the users table is empty.
type BootstrapConfig struct {
	AdminUsername string `mapstructure:"admin_username"`
	AdminPassword string `mapstructure:"admin_password"`
	AdminEmail    string `mapstructure:"admin_email"`
}

// PluginsConfig controls signed dynamic plugin storage and trust roots.
type PluginsConfig struct {
	Enabled        bool              `mapstructure:"enabled"`
	Directory      string            `mapstructure:"directory"`
	HostVersion    string            `mapstructure:"host_version"`
	ABI            string            `mapstructure:"abi"`
	TrustedKeys    map[string]string `mapstructure:"trusted_keys"`
	Registries     map[string]string `mapstructure:"registries"`
	UpdateInterval time.Duration     `mapstructure:"update_interval"`
}

type ContentConfig struct {
	Enabled      bool          `mapstructure:"enabled"`
	ScanInterval time.Duration `mapstructure:"scan_interval"`
	Concurrency  int           `mapstructure:"concurrency"`
	SyncTimeout  time.Duration `mapstructure:"sync_timeout"`
	Lease        time.Duration `mapstructure:"lease"`
}

// DefaultDevSecret is only acceptable outside release mode.
const DefaultDevSecret = "alcor-dev-secret-change-me"

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.addr", ":8080")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("server.serve_web", true)
	v.SetDefault("server.cors_origins", []string{})
	v.SetDefault("server.read_timeout", 15*time.Second)
	v.SetDefault("server.write_timeout", 120*time.Second)
	v.SetDefault("server.shutdown_timeout", 10*time.Second)

	v.SetDefault("database.driver", "sqlite")
	v.SetDefault("database.dsn", "data/alcor.db")
	v.SetDefault("database.max_open_conns", 10)
	v.SetDefault("database.max_idle_conns", 5)
	v.SetDefault("database.conn_max_lifetime", time.Hour)
	v.SetDefault("database.auto_migrate", true)
	v.SetDefault("database.log_level", "warn")

	v.SetDefault("auth.jwt_secret", DefaultDevSecret)
	v.SetDefault("auth.token_ttl", 72*time.Hour)
	v.SetDefault("auth.allow_register", false)

	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")

	v.SetDefault("bootstrap.admin_username", "admin")
	v.SetDefault("bootstrap.admin_password", "")
	v.SetDefault("bootstrap.admin_email", "")

	v.SetDefault("plugins.enabled", true)
	v.SetDefault("plugins.directory", "data/plugins")
	v.SetDefault("plugins.host_version", "0.1.0")
	v.SetDefault("plugins.abi", "alcor-json-v1")
	v.SetDefault("plugins.trusted_keys", map[string]string{})
	v.SetDefault("plugins.registries", map[string]string{})
	v.SetDefault("plugins.update_interval", 6*time.Hour)
	v.SetDefault("content.enabled", true)
	v.SetDefault("content.scan_interval", time.Minute)
	v.SetDefault("content.concurrency", 2)
	v.SetDefault("content.sync_timeout", 30*time.Second)
	v.SetDefault("content.lease", 2*time.Minute)
	v.SetDefault("datasets.vendor_dir", "data/vendor")
	v.SetDefault("llm", map[string]any{})
}

var envPlaceholderPattern = regexp.MustCompile(`\$\{env:([A-Za-z0-9_]+)\}`)

// DefaultUserConfigPath returns ~/.config/alcor-learn/config.yaml if it exists.
func DefaultUserConfigPath() string {
	if os.Getenv("ALCOR_SERVER_MODE") == "test" {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	candidate := filepath.Join(home, DefaultUserConfigDirRel, "config.yaml")
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}

// ParseSecretFile reads KEY=VALUE lines from secretPath. If the file does not
// exist, an empty map is returned without error. Secret values are NEVER logged
// or included in error messages.
func ParseSecretFile(secretPath string) (map[string]string, error) {
	out := map[string]string{}
	if secretPath == "" {
		return out, nil
	}
	f, err := os.Open(secretPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out, nil
		}
		return nil, fmt.Errorf("open secret file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if key != "" {
			out[key] = val
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read secret file: %w", err)
	}
	return out, nil
}

// InterpolateSecrets replaces all ${env:KEY} placeholders in raw YAML bytes.
// Environment variable KEY takes precedence; if unset/empty, secrets[KEY] is used;
// if still missing/empty, an error naming only KEY is returned immediately.
func InterpolateSecrets(raw []byte, secrets map[string]string) ([]byte, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(raw, &document); err != nil {
		return nil, errors.New("invalid YAML configuration")
	}
	var missing []string
	invalidKey := false
	seenMissing := map[string]bool{}
	replace := func(match []byte) []byte {
		sub := envPlaceholderPattern.FindSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		key := string(sub[1])
		if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
			return []byte(val)
		}
		if secrets != nil {
			if val, ok := secrets[key]; ok && strings.TrimSpace(val) != "" {
				return []byte(val)
			}
		}
		if !seenMissing[key] {
			seenMissing[key] = true
			missing = append(missing, key)
		}
		return match
	}
	var walk func(*yaml.Node)
	walk = func(node *yaml.Node) {
		if node.Kind == yaml.MappingNode {
			for index := 0; index < len(node.Content); index += 2 {
				if envPlaceholderPattern.MatchString(node.Content[index].Value) {
					invalidKey = true
				}
				walk(node.Content[index+1])
			}
			return
		}
		if node.Kind == yaml.ScalarNode && node.Tag == "!!str" {
			node.Value = string(envPlaceholderPattern.ReplaceAllFunc([]byte(node.Value), replace))
		}
		for _, child := range node.Content {
			walk(child)
		}
	}
	walk(&document)
	if invalidKey {
		return nil, errors.New("secret placeholders are only allowed in configuration values")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required secret or environment variable: %s", strings.Join(missing, ", "))
	}
	return yaml.Marshal(&document)
}

func resolveSecretFiles(configPath string) (map[string]string, error) {
	merged := map[string]string{}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		defaultSecret := filepath.Join(home, DefaultUserConfigDirRel, "config.secret")
		m, err := ParseSecretFile(defaultSecret)
		if err != nil {
			return nil, err
		}
		for k, v := range m {
			merged[k] = v
		}
	}
	if configPath != "" {
		siblingSecret := filepath.Join(filepath.Dir(configPath), "config.secret")
		m, err := ParseSecretFile(siblingSecret)
		if err != nil {
			return nil, err
		}
		for k, v := range m {
			merged[k] = v
		}
	}
	return merged, nil
}

// Load reads configuration. If path is empty, ~/.config/alcor-learn/config.yaml
// is used when present (outside test mode).
func Load(path string) (*Config, error) {
	v := viper.New()
	setDefaults(v)
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if path == "" {
		path = DefaultUserConfigPath()
	}

	if path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}
		secrets := map[string]string{}
		needsSecrets := false
		for _, match := range envPlaceholderPattern.FindAllSubmatch(raw, -1) {
			if strings.TrimSpace(os.Getenv(string(match[1]))) == "" {
				needsSecrets = true
			}
		}
		if needsSecrets {
			secrets, err = resolveSecretFiles(path)
			if err != nil {
				return nil, err
			}
		}
		interpolated, err := InterpolateSecrets(raw, secrets)
		if err != nil {
			return nil, fmt.Errorf("config %q: %w", path, err)
		}
		v.SetConfigType("yaml")
		if err := v.ReadConfig(bytes.NewReader(interpolated)); err != nil {
			return nil, errors.New("invalid configuration structure")
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, errors.New("invalid configuration field type")
	}
	cfg.parseLLMProviders()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

var defaultProviderBaseURLs = map[string]string{
	"deepseek":    "https://api.deepseek.com/v1",
	"openai":      "https://api.openai.com/v1",
	"siliconflow": "https://api.siliconflow.cn/v1",
	"moonshot":    "https://api.moonshot.cn/v1",
	"dashscope":   "https://dashscope.aliyuncs.com/compatible-mode/v1",
}

var defaultProviderModels = map[string]string{
	"deepseek": "deepseek-chat",
	"openai":   "gpt-4o-mini",
}

func (c *Config) parseLLMProviders() {
	c.Providers = map[string]LLMProviderConfig{}
	c.LLMTimeout = 90 * time.Second
	if len(c.LLM) == 0 {
		return
	}
	extractMap := func(m map[string]any) {
		for rawKey, rawVal := range m {
			key := strings.TrimSpace(rawKey)
			switch strings.ToLower(key) {
			case "default", "default_model", "active", "model":
				if s, ok := rawVal.(string); ok {
					c.LLMDefault = strings.TrimSpace(s)
				}
				continue
			case "timeout":
				if s, ok := rawVal.(string); ok {
					if d, err := time.ParseDuration(s); err == nil && d > 0 {
						c.LLMTimeout = d
					}
				}
				continue
			}
			sub, ok := rawVal.(map[string]any)
			if !ok {
				continue
			}
			c.parseOneProvider(key, sub)
		}
	}
	if nested, ok := c.LLM["providers"].(map[string]any); ok {
		extractMap(nested)
	}
	extractMap(c.LLM)
}

func (c *Config) parseOneProvider(name string, sub map[string]any) {
	if strings.EqualFold(name, "providers") {
		return
	}
	if enabled, ok := sub["enabled"].(bool); ok && !enabled {
		return
	}
	p := LLMProviderConfig{Name: name}
	for k, v := range sub {
		switch strings.ToLower(k) {
		case "base_url", "baseurl", "endpoint", "url", "api_base":
			if s, ok := v.(string); ok {
				p.BaseURL = strings.TrimSpace(s)
			}
		case "api_key", "apikey", "key", "token", "secret":
			if s, ok := v.(string); ok {
				p.APIKey = strings.TrimSpace(s)
			}
		case "model", "default_model":
			if s, ok := v.(string); ok {
				p.Model = strings.TrimSpace(s)
			}
		case "models":
			switch list := v.(type) {
			case []any:
				for _, item := range list {
					if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
						p.Models = append(p.Models, strings.TrimSpace(s))
					} else if mItem, ok := item.(map[string]any); ok {
						if id, ok := mItem["id"].(string); ok && strings.TrimSpace(id) != "" {
							p.Models = append(p.Models, strings.TrimSpace(id))
						} else if nm, ok := mItem["name"].(string); ok && strings.TrimSpace(nm) != "" {
							p.Models = append(p.Models, strings.TrimSpace(nm))
						}
					}
				}
			case []string:
				for _, s := range list {
					if strings.TrimSpace(s) != "" {
						p.Models = append(p.Models, strings.TrimSpace(s))
					}
				}
			case string:
				for _, s := range strings.Split(list, ",") {
					if strings.TrimSpace(s) != "" {
						p.Models = append(p.Models, strings.TrimSpace(s))
					}
				}
			}
		}
	}
	if p.BaseURL == "" {
		p.BaseURL = defaultProviderBaseURLs[strings.ToLower(name)]
	}
	if p.Model == "" && len(p.Models) == 0 {
		if defMod, ok := defaultProviderModels[strings.ToLower(name)]; ok {
			p.Model = defMod
		}
	}
	if p.Model != "" || len(p.Models) > 0 || p.APIKey != "" || p.BaseURL != "" {
		c.Providers[name] = p
	}
}

// Validate rejects configurations that would be unsafe or unusable.
func (c *Config) Validate() error {
	for id, provider := range c.Speech.Providers {
		if id == "browser" || !regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`).MatchString(id) || (provider.Type != "google" && provider.Type != "youdao") {
			return errors.New("speech provider id or type is invalid")
		}
		for _, voice := range provider.Voices {
			if voice.Name == "" || len(voice.Name) > 192 || !regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`).MatchString(voice.Locale) {
				return errors.New("speech voice name or locale is invalid")
			}
		}
	}
	var errs []error
	switch c.Server.Mode {
	case "debug", "release", "test":
	default:
		errs = append(errs, errors.New("server.mode must be debug|release|test"))
	}
	if c.Database.Driver == "" {
		errs = append(errs, errors.New("database.driver is required"))
	}
	if c.Database.DSN == "" {
		errs = append(errs, errors.New("database.dsn is required"))
	}
	if len(c.Auth.JWTSecret) < 16 {
		errs = append(errs, errors.New("auth.jwt_secret must be at least 16 characters"))
	}
	if c.Server.Mode == "release" && c.Auth.JWTSecret == DefaultDevSecret {
		errs = append(errs, errors.New("auth.jwt_secret must be changed in release mode"))
	}
	if c.Auth.TokenTTL <= 0 {
		errs = append(errs, errors.New("auth.token_ttl must be positive"))
	}
	if c.Plugins.Directory == "" {
		errs = append(errs, errors.New("plugins.directory is required"))
	}
	if c.Plugins.HostVersion == "" || c.Plugins.ABI == "" {
		errs = append(errs, errors.New("plugins.host_version and plugins.abi are required"))
	}
	for id, value := range c.Plugins.TrustedKeys {
		raw, err := base64.StdEncoding.DecodeString(value)
		if id == "" || err != nil || len(raw) != ed25519.PublicKeySize {
			errs = append(errs, fmt.Errorf("plugins.trusted_keys.%s must be a base64 Ed25519 public key", id))
		}
	}
	for name, rawURL := range c.Plugins.Registries {
		parsed, err := url.Parse(rawURL)
		if name == "" || err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			errs = append(errs, fmt.Errorf("plugins.registries.%s must be an HTTPS URL", name))
		}
	}
	if c.Plugins.UpdateInterval <= 0 {
		errs = append(errs, errors.New("plugins.update_interval must be positive"))
	}
	if c.Content.ScanInterval <= 0 || c.Content.Concurrency < 1 || c.Content.Concurrency > 32 || c.Content.SyncTimeout <= 0 || c.Content.Lease <= c.Content.SyncTimeout {
		errs = append(errs, errors.New("content timing/concurrency configuration is invalid"))
	}
	return errors.Join(errs...)
}

// ResolveVendorDir returns the effective local vendor directory path.
// When using the default relative "data/vendor" and running inside a subdirectory
// such as server/ (e.g. `./manager dev-server`), it falls back to "../data/vendor" if present.
func ResolveVendorDir(configured string) string {
	dir := strings.TrimSpace(configured)
	if dir == "" {
		dir = "data/vendor"
	}
	cleaned := filepath.Clean(dir)
	if cleaned == filepath.Clean("data/vendor") {
		if info, err := os.Stat(cleaned); err == nil && info.IsDir() {
			return cleaned
		}
		parent := filepath.Join("..", cleaned)
		if info, err := os.Stat(parent); err == nil && info.IsDir() {
			return parent
		}
	}
	return cleaned
}
