package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type pluginInstallationV2 struct {
	PluginID        string    `gorm:"size:128;primaryKey"`
	Enabled         bool      `gorm:"not null;default:false;index"`
	CurrentVersion  string    `gorm:"size:32"`
	PreviousVersion string    `gorm:"size:32"`
	UpdatePolicy    string    `gorm:"size:16;not null;default:manual"`
	Registry        string    `gorm:"size:128"`
	CreatedAt       time.Time `gorm:"not null"`
	UpdatedAt       time.Time `gorm:"not null"`
}

func (pluginInstallationV2) TableName() string { return "plugin_installations" }

type pluginVersionV2 struct {
	PluginID    string    `gorm:"size:128;primaryKey"`
	Version     string    `gorm:"size:32;primaryKey"`
	Digest      string    `gorm:"size:64;not null"`
	Manifest    string    `gorm:"type:text;not null"`
	PackagePath string    `gorm:"size:512;not null"`
	Health      string    `gorm:"size:16;not null;default:installed"`
	InstalledAt time.Time `gorm:"not null"`
}

func (pluginVersionV2) TableName() string { return "plugin_versions" }

type pluginPermissionV2 struct {
	PluginID    string  `gorm:"size:128;primaryKey"`
	Version     string  `gorm:"size:32;primaryKey"`
	Declaration string  `gorm:"type:text;not null"`
	Approved    bool    `gorm:"not null;default:false"`
	ApprovedBy  *uint64 `gorm:"index"`
	ApprovedAt  *time.Time
	CreatedAt   time.Time `gorm:"not null"`
}

func (pluginPermissionV2) TableName() string { return "plugin_permissions" }

type pluginOperationV2 struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	PluginID    string    `gorm:"size:128;not null;index:idx_plugin_operation_time,priority:1"`
	Action      string    `gorm:"size:24;not null"`
	Status      string    `gorm:"size:16;not null"`
	FromVersion string    `gorm:"size:32"`
	ToVersion   string    `gorm:"size:32"`
	Error       string    `gorm:"size:1024"`
	StartedAt   time.Time `gorm:"not null;index:idx_plugin_operation_time,priority:2"`
	FinishedAt  *time.Time
}

func (pluginOperationV2) TableName() string { return "plugin_operations" }

type contentChannelV2 struct {
	ID                uint64 `gorm:"primaryKey;autoIncrement"`
	Name              string `gorm:"size:128;not null"`
	Slug              string `gorm:"size:128;not null;uniqueIndex"`
	Topic             string `gorm:"size:64;index"`
	PluginID          string `gorm:"size:128;not null;index"`
	CapabilityVersion string `gorm:"size:32;not null"`
	Enabled           bool   `gorm:"not null;default:false;index"`
	ScheduleMinutes   int    `gorm:"not null;default:60"`
	ConfigJSON        string `gorm:"type:text;not null"`
	Cursor            string `gorm:"type:text"`
	LastSyncedAt      *time.Time
	NextSyncAt        *time.Time `gorm:"index"`
	LeaseOwner        string     `gorm:"size:128"`
	LeaseUntil        *time.Time `gorm:"index"`
	CreatedAt         time.Time  `gorm:"not null"`
	UpdatedAt         time.Time  `gorm:"not null"`
}

func (contentChannelV2) TableName() string { return "content_channels" }

type contentItemV2 struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	ChannelID   uint64    `gorm:"not null;uniqueIndex:uk_content_external,priority:1;index:idx_content_publish,priority:1"`
	ExternalID  string    `gorm:"size:512;not null;uniqueIndex:uk_content_external,priority:2"`
	ContentHash string    `gorm:"size:64;not null;index"`
	Title       string    `gorm:"size:512;not null"`
	Summary     string    `gorm:"type:text"`
	URL         string    `gorm:"size:2048;not null"`
	AudioURL    string    `gorm:"size:2048"`
	ImageURL    string    `gorm:"size:2048"`
	ContentType string    `gorm:"size:32;not null;index"`
	Language    string    `gorm:"size:16;index"`
	AuthorsJSON string    `gorm:"type:text;not null"`
	TagsJSON    string    `gorm:"type:text;not null"`
	PublishedAt time.Time `gorm:"not null;index:idx_content_publish,priority:2"`
	FetchedAt   time.Time `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

func (contentItemV2) TableName() string { return "content_items" }

type contentSyncRunV2 struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement"`
	ChannelID    uint64    `gorm:"not null;index:idx_sync_channel_time,priority:1"`
	Trigger      string    `gorm:"size:16;not null"`
	Status       string    `gorm:"size:16;not null;index"`
	StartedAt    time.Time `gorm:"not null;index:idx_sync_channel_time,priority:2"`
	FinishedAt   *time.Time
	FetchedCount int    `gorm:"not null;default:0"`
	CreatedCount int    `gorm:"not null;default:0"`
	UpdatedCount int    `gorm:"not null;default:0"`
	ErrorCode    string `gorm:"size:64"`
	ErrorMessage string `gorm:"size:1024"`
}

func (contentSyncRunV2) TableName() string { return "content_sync_runs" }

var pluginContentTablesV2 = []any{
	&pluginInstallationV2{}, &pluginVersionV2{}, &pluginPermissionV2{}, &pluginOperationV2{},
	&contentChannelV2{}, &contentItemV2{}, &contentSyncRunV2{},
}

func m20261130_0002PluginsContent() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261130_0002_plugins_content",
		Migrate: func(tx *gorm.DB) error {
			for _, table := range pluginContentTablesV2 {
				if err := tx.Migrator().CreateTable(table); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			for index := len(pluginContentTablesV2) - 1; index >= 0; index-- {
				if err := tx.Migrator().DropTable(pluginContentTablesV2[index]); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
