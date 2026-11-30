// Package database opens a GORM connection for any registered driver.
//
// Drivers are pluggable: call Register to add a new dialect (e.g. sqlserver)
// without touching the rest of the code base.
package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/all3n/alcor-learn/server/internal/config"
)

// Driver describes how to build a dialector for a DSN.
type Driver struct {
	// Open builds the GORM dialector.
	Open func(dsn string) (gorm.Dialector, error)
	// SingleConn forces a single connection (SQLite: avoids SQLITE_BUSY and
	// keeps in-memory databases consistent).
	SingleConn bool
}

var (
	mu      sync.RWMutex
	drivers = map[string]Driver{}
)

// Register makes a driver available under name. It panics on duplicates so
// misconfiguration is caught at start-up.
func Register(name string, d Driver) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := drivers[name]; ok {
		panic("database: driver already registered: " + name)
	}
	drivers[name] = d
}

// Drivers returns the registered driver names, sorted.
func Drivers() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := make([]string, 0, len(drivers))
	for n := range drivers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func init() {
	Register("sqlite", Driver{Open: openSQLite, SingleConn: true})
	Register("mysql", Driver{Open: func(dsn string) (gorm.Dialector, error) { return mysql.Open(dsn), nil }})
	Register("postgres", Driver{Open: func(dsn string) (gorm.Dialector, error) { return postgres.Open(dsn), nil }})
}

// sqliteDefaultPragmas are applied unless the DSN already sets pragmas.
const sqliteDefaultPragmas = "_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"

func openSQLite(dsn string) (gorm.Dialector, error) {
	path := dsn
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	path = strings.TrimPrefix(path, "file:")
	if path != "" && !strings.Contains(path, ":memory:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
	}
	if !strings.Contains(dsn, "_pragma=") {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn += sep + sqliteDefaultPragmas
	}
	return sqlite.Open(dsn), nil
}

// Open connects to the configured database and applies pool settings.
func Open(cfg config.DatabaseConfig) (*gorm.DB, error) {
	mu.RLock()
	drv, ok := drivers[cfg.Driver]
	mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unsupported database driver %q (available: %s)", cfg.Driver, strings.Join(Drivers(), ", "))
	}
	dialector, err := drv.Open(cfg.DSN)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  parseLogLevel(cfg.LogLevel),
			IgnoreRecordNotFoundError: true, // not-found is a normal, handled outcome
		}),
		TranslateError: true,
		// Store every timestamp in UTC: SQLite keeps times as text, so mixed
		// offsets would break ordering and range queries.
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", cfg.Driver, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if drv.SingleConn {
		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(1)
	} else {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	return db, nil
}

// Close releases the underlying pool.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func parseLogLevel(s string) logger.LogLevel {
	switch strings.ToLower(s) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
