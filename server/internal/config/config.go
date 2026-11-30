// Package config loads application configuration from a YAML file and
// ALCOR_* environment variables (env wins). Every key has a default so the
// server can start with zero configuration in development.
package config

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// EnvPrefix is the prefix for environment overrides, e.g. ALCOR_DATABASE_DRIVER.
const EnvPrefix = "ALCOR"

// Config is the root configuration object.
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Auth      AuthConfig      `mapstructure:"auth"`
	Log       LogConfig       `mapstructure:"log"`
	Bootstrap BootstrapConfig `mapstructure:"bootstrap"`
	Plugins   PluginsConfig   `mapstructure:"plugins"`
	Content   ContentConfig   `mapstructure:"content"`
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
	v.SetDefault("server.write_timeout", 30*time.Second)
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
}

// Load reads configuration. path may be empty, in which case only defaults
// and environment variables apply.
func Load(path string) (*Config, error) {
	v := viper.New()
	setDefaults(v)
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate rejects configurations that would be unsafe or unusable.
func (c *Config) Validate() error {
	var errs []error
	switch c.Server.Mode {
	case "debug", "release", "test":
	default:
		errs = append(errs, fmt.Errorf("server.mode must be debug|release|test, got %q", c.Server.Mode))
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
