package content

import "time"

type Channel struct {
	ID                uint64     `json:"id"`
	Name              string     `json:"name"`
	Slug              string     `json:"slug"`
	Topic             string     `json:"topic"`
	PluginID          string     `json:"plugin_id"`
	CapabilityVersion string     `json:"capability_version"`
	Enabled           bool       `json:"enabled"`
	ScheduleMinutes   int        `json:"schedule_minutes"`
	ConfigJSON        string     `json:"config_json"`
	Cursor            string     `json:"-"`
	LastSyncedAt      *time.Time `json:"last_synced_at"`
	NextSyncAt        *time.Time `json:"next_sync_at"`
	LeaseOwner        string     `json:"-"`
	LeaseUntil        *time.Time `json:"-"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (Channel) TableName() string { return "content_channels" }

type Item struct {
	ID          uint64    `json:"id"`
	ChannelID   uint64    `json:"channel_id"`
	ExternalID  string    `json:"external_id"`
	ContentHash string    `json:"content_hash"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	URL         string    `json:"url"`
	AudioURL    string    `json:"audio_url,omitempty"`
	ImageURL    string    `json:"image_url,omitempty"`
	ContentType string    `json:"content_type"`
	Language    string    `json:"language"`
	AuthorsJSON string    `json:"-"`
	TagsJSON    string    `json:"-"`
	Authors     []string  `gorm:"-" json:"authors"`
	Tags        []string  `gorm:"-" json:"tags"`
	PublishedAt time.Time `json:"published_at"`
	FetchedAt   time.Time `json:"fetched_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Item) TableName() string { return "content_items" }

type SyncRun struct {
	ID           uint64     `json:"id"`
	ChannelID    uint64     `json:"channel_id"`
	Trigger      string     `json:"trigger"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	FetchedCount int        `json:"fetched_count"`
	CreatedCount int        `json:"created_count"`
	UpdatedCount int        `json:"updated_count"`
	ErrorCode    string     `json:"error_code,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

func (SyncRun) TableName() string { return "content_sync_runs" }
