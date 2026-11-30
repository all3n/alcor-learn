package plugins

import "encoding/json"

import "time"

const (
	UpdateManual = "manual"
	UpdatePatch  = "patch"
	UpdateMinor  = "minor"
)

type Installation struct {
	PluginID        string    `gorm:"primaryKey;size:128" json:"plugin_id"`
	Enabled         bool      `json:"enabled"`
	CurrentVersion  string    `json:"current_version"`
	PreviousVersion string    `json:"previous_version"`
	UpdatePolicy    string    `json:"update_policy"`
	Registry        string    `json:"registry"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Installation) TableName() string { return "plugin_installations" }

type VersionRecord struct {
	PluginID    string    `gorm:"primaryKey;size:128" json:"plugin_id"`
	Version     string    `gorm:"primaryKey;size:32" json:"version"`
	Digest      string    `json:"digest"`
	Manifest    string    `gorm:"column:manifest" json:"-"`
	PackagePath string    `json:"-"`
	Health      string    `json:"health"`
	InstalledAt time.Time `json:"installed_at"`
}

func (VersionRecord) TableName() string { return "plugin_versions" }

type PermissionRecord struct {
	PluginID    string `gorm:"primaryKey;size:128"`
	Version     string `gorm:"primaryKey;size:32"`
	Declaration string `gorm:"column:declaration"`
	Approved    bool
	ApprovedBy  *uint64
	ApprovedAt  *time.Time
	CreatedAt   time.Time
}

func (PermissionRecord) TableName() string { return "plugin_permissions" }

type Operation struct {
	ID          uint64     `json:"id"`
	PluginID    string     `json:"plugin_id"`
	Action      string     `json:"action"`
	Status      string     `json:"status"`
	FromVersion string     `json:"from_version"`
	ToVersion   string     `json:"to_version"`
	Error       string     `json:"error,omitempty"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
}

func (Operation) TableName() string { return "plugin_operations" }

type InstallationDTO struct {
	Installation
	Name         string          `json:"name"`
	Capabilities []Capability    `json:"capabilities"`
	Permissions  Permissions     `json:"permissions"`
	Approved     bool            `json:"approved"`
	Digest       string          `json:"digest"`
	Health       string          `json:"health"`
	ConfigSchema json.RawMessage `json:"config_schema"`
}
