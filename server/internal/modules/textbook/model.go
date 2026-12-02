// Package textbook manages ChinaTextbook catalog indexing, on-demand PDF caching
// (including automatic concatenation of split .pdf.N parts), local PDF uploads,
// reading progress/notes, and integration with Knowledge Domains and Learning Logs.
package textbook

import (
	"encoding/json"
	"strings"
	"time"
)

const (
	SourceChinaTextbook = "chinatextbook"
	SourceUpload        = "upload"

	ChinaTextbookRepo    = "TapXWorld/ChinaTextbook"
	ChinaTextbookRepoURL = "https://github.com/TapXWorld/ChinaTextbook"
	ChinaTextbookLicense = "公开整理教材仓库（仅限个人学习与家庭教育研究，版权归原教材出版社与原作者所有）"
	UploadRepoKey        = "local-upload"

	CacheStatusCached     = "cached"
	CacheStatusRemoteOnly = "remote_only"
	CacheStatusMissing    = "missing"
)

// Textbook is a persisted textbook entry in a learner's personal shelf.
type Textbook struct {
	ID             uint64     `gorm:"primaryKey"`
	UserID         uint64     `gorm:"index;uniqueIndex:uk_textbooks_user_source,priority:1"`
	SourceType     string     `gorm:"default:chinatextbook"`
	SourceRepo     string     `gorm:"uniqueIndex:uk_textbooks_user_source,priority:2"`
	SourcePath     string     `gorm:"uniqueIndex:uk_textbooks_user_source,priority:3"`
	PartPathsJSON  string     `gorm:""`
	Title          string     `gorm:""`
	Stage          string     `gorm:"index"`
	Subject        string     `gorm:"index"`
	Edition        string     `gorm:""`
	Grade          string     `gorm:""`
	LocalPath      string     `gorm:""`
	FileSizeBytes  int64      `gorm:""`
	PartCount      int        `gorm:""`
	CurrentPage    int        `gorm:""`
	TotalPages     int        `gorm:""`
	Notes          string     `gorm:""`
	Tags           string     `gorm:""`
	LinkedDomainID *uint64    `gorm:"index"`
	LastReadAt     *time.Time `gorm:""`
	CreatedAt      time.Time  `gorm:""`
	UpdatedAt      time.Time  `gorm:""`
}

// TableName pins the SQL table name.
func (Textbook) TableName() string { return "textbooks" }

// TextbookDTO is the API representation of a learner's textbook.
type TextbookDTO struct {
	ID               uint64     `json:"id"`
	UserID           uint64     `json:"user_id"`
	SourceType       string     `json:"source_type"`
	SourceRepo       string     `json:"source_repo"`
	SourcePath       string     `json:"source_path"`
	PartPaths        []string   `json:"part_paths"`
	Title            string     `json:"title"`
	Stage            string     `json:"stage"`
	Subject          string     `json:"subject"`
	Edition          string     `json:"edition"`
	Grade            string     `json:"grade"`
	LocalPath        string     `json:"local_path"`
	FileSizeBytes    int64      `json:"file_size_bytes"`
	PartCount        int        `json:"part_count"`
	CurrentPage      int        `json:"current_page"`
	TotalPages       int        `json:"total_pages"`
	Notes            string     `json:"notes"`
	Tags             []string   `json:"tags"`
	LinkedDomainID   *uint64    `json:"linked_domain_id"`
	LinkedDomainName string     `json:"linked_domain_name"`
	CacheStatus      string     `json:"cache_status"`
	IsCached         bool       `json:"is_cached"`
	LastReadAt       *time.Time `json:"last_read_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// CatalogBook represents a logical textbook in the TapXWorld/ChinaTextbook repository index.
type CatalogBook struct {
	SourcePath string   `json:"source_path"`
	Title      string   `json:"title"`
	Stage      string   `json:"stage"`
	Subject    string   `json:"subject"`
	Edition    string   `json:"edition"`
	Grade      string   `json:"grade"`
	PartCount  int      `json:"part_count"`
	PartPaths  []string `json:"part_paths"`
	SizeBytes  int64    `json:"size_bytes"`
}

// CatalogIndexFile is cached locally under data/vendor/TapXWorld/ChinaTextbook/.alcor-index.json.
type CatalogIndexFile struct {
	Repo      string        `json:"repo"`
	Branch    string        `json:"branch"`
	Source    string        `json:"source"`
	UpdatedAt time.Time     `json:"updated_at"`
	Books     []CatalogBook `json:"books"`
}

// CatalogEntryDTO enriches CatalogBook with local cache and user shelf status.
type CatalogEntryDTO struct {
	SourcePath  string   `json:"source_path"`
	Title       string   `json:"title"`
	Stage       string   `json:"stage"`
	Subject     string   `json:"subject"`
	Edition     string   `json:"edition"`
	Grade       string   `json:"grade"`
	PartCount   int      `json:"part_count"`
	PartPaths   []string `json:"part_paths"`
	SizeBytes   int64    `json:"size_bytes"`
	IsSplit     bool     `json:"is_split"`
	LocalCached bool     `json:"local_cached"`
	InShelf     bool     `json:"in_shelf"`
	ShelfBookID *uint64  `json:"shelf_book_id"`
}

// CatalogResponseDTO returns paginated ChinaTextbook entries and cascading filter facets.
type CatalogResponseDTO struct {
	Repo        string            `json:"repo"`
	RepoURL     string            `json:"repo_url"`
	License     string            `json:"license"`
	IndexReady  bool              `json:"index_ready"`
	IndexSource string            `json:"index_source"`
	UpdatedAt   *time.Time        `json:"updated_at"`
	TotalBooks  int               `json:"total_books"`
	SplitBooks  int               `json:"split_books"`
	CachedBooks int               `json:"cached_books"`
	Stages      []string          `json:"stages"`
	Subjects    []string          `json:"subjects"`
	Editions    []string          `json:"editions"`
	Items       []CatalogEntryDTO `json:"items"`
	Total       int64             `json:"total"`
	Page        int               `json:"page"`
	PageSize    int               `json:"page_size"`
}

// IndexSyncResultDTO summarizes the result of refreshing the ChinaTextbook metadata index.
type IndexSyncResultDTO struct {
	Repo           string    `json:"repo"`
	TotalBooks     int       `json:"total_books"`
	SplitBooks     int       `json:"split_books"`
	TotalSizeBytes int64     `json:"total_size_bytes"`
	UpdatedAt      time.Time `json:"updated_at"`
	Source         string    `json:"source"`
}

// CatalogFilter filters catalog entries.
type CatalogFilter struct {
	Stage      string
	Subject    string
	Edition    string
	Keyword    string
	CachedOnly bool
	Page       int
	PageSize   int
}

// ShelfFilter filters the user's textbook shelf.
type ShelfFilter struct {
	Stage      string
	Subject    string
	SourceType string
	Keyword    string
	CachedOnly bool
	Page       int
	PageSize   int
}

// ImportInput adds a ChinaTextbook entry to the learner's shelf and optionally downloads it immediately.
type ImportInput struct {
	SourcePath     string   `json:"source_path" binding:"required,max=512"`
	DownloadNow    *bool    `json:"download_now"`
	LinkedDomainID *uint64  `json:"linked_domain_id"`
	Tags           []string `json:"tags" binding:"max=20"`
	Notes          string   `json:"notes" binding:"max=4096"`
}

// UpdateInput updates reading progress, bookmark, notes, metadata or linked knowledge domain.
type UpdateInput struct {
	Title             *string   `json:"title" binding:"omitempty,max=255"`
	Stage             *string   `json:"stage" binding:"omitempty,max=64"`
	Subject           *string   `json:"subject" binding:"omitempty,max=64"`
	Edition           *string   `json:"edition" binding:"omitempty,max=128"`
	Grade             *string   `json:"grade" binding:"omitempty,max=64"`
	CurrentPage       *int      `json:"current_page" binding:"omitempty,min=1,max=50000"`
	TotalPages        *int      `json:"total_pages" binding:"omitempty,min=0,max=50000"`
	Notes             *string   `json:"notes" binding:"omitempty,max=16384"`
	Tags              *[]string `json:"tags" binding:"omitempty,max=20"`
	LinkedDomainID    *uint64   `json:"linked_domain_id"`
	ClearLinkedDomain bool      `json:"clear_linked_domain"`
	MarkRead          bool      `json:"mark_read"`
}

// LogStudyInput records a reading study log for a textbook.
type LogStudyInput struct {
	DurationMinutes int      `json:"duration_minutes" binding:"required,min=1,max=600"`
	CurrentPage     *int     `json:"current_page" binding:"omitempty,min=1,max=50000"`
	TotalPages      *int     `json:"total_pages" binding:"omitempty,min=0,max=50000"`
	Summary         string   `json:"summary" binding:"max=2048"`
	PointIDs        []uint64 `json:"point_ids" binding:"max=50"`
}

func parsePartPaths(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var parts []string
	if err := json.Unmarshal([]byte(raw), &parts); err != nil || parts == nil {
		return []string{}
	}
	return parts
}

func encodePartPaths(parts []string) string {
	if len(parts) == 0 {
		return "[]"
	}
	b, err := json.Marshal(parts)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func splitTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	seen := map[string]bool{}
	out := make([]string, 0, 8)
	for _, seg := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，'
	}) {
		s := strings.TrimSpace(seg)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func normalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return []string{}
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, item := range tags {
		for _, sub := range splitTags(item) {
			if len([]rune(sub)) > 32 {
				sub = string([]rune(sub)[:32])
			}
			if !seen[sub] {
				seen[sub] = true
				out = append(out, sub)
			}
		}
	}
	return out
}

func joinTags(tags []string) string {
	return strings.Join(normalizeTags(tags), ",")
}
