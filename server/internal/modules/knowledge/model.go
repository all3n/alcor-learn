// Package knowledge manages the knowledge structure: domains, knowledge
// points (a tree via parent_id) and typed relations between points, and
// builds the knowledge graph overlaid with a user's mastery.
package knowledge

import (
	"encoding/json"
	"net/url"
	"strings"
	"time"
)

// Relation types. See specs/tasks/0001-project-initialization/design.md.
const (
	RelationPrerequisite = "prerequisite" // source must be learned before target (DAG)
	RelationRelated      = "related"      // loosely related, symmetric meaning
	RelationExtends      = "extends"      // target deepens / extends source
)

// Domain is a top-level knowledge area (e.g. "Go 语言", "分布式系统", or a user's custom subject like "语文", "数学").
type Domain struct {
	ID          uint64  `gorm:"primaryKey"`
	OwnerUserID *uint64 // nil = public/system domain; non-nil = user-scoped custom subject
	Name        string
	Description string
	Color       string
	SortOrder   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName pins the table name.
func (Domain) TableName() string { return "knowledge_domains" }

// Point is a single knowledge point.
type Point struct {
	ID         uint64 `gorm:"primaryKey"`
	DomainID   uint64
	ParentID   *uint64
	Name       string
	Summary    string
	Content    string
	ImagesJSON string
	Difficulty int
	Tags       string // comma separated; exposed as []string
	CreatedBy  uint64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TableName pins the table name.
func (Point) TableName() string { return "knowledge_points" }

// Relation is a directed, typed edge between two points.
type Relation struct {
	ID        uint64 `gorm:"primaryKey"`
	SourceID  uint64
	TargetID  uint64
	Type      string
	CreatedAt time.Time
}

// TableName pins the table name.
func (Relation) TableName() string { return "knowledge_relations" }

// DomainDTO is the API view of a Domain.
type DomainDTO struct {
	ID          uint64    `json:"id"`
	OwnerUserID *uint64   `json:"owner_user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	SortOrder   int       `json:"sort_order"`
	PointCount  int64     `json:"point_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PointDTO is the API view of a Point.
type PointDTO struct {
	ID         uint64       `json:"id"`
	DomainID   uint64       `json:"domain_id"`
	ParentID   *uint64      `json:"parent_id"`
	Name       string       `json:"name"`
	Summary    string       `json:"summary"`
	Content    string       `json:"content"`
	Images     []PointImage `json:"images"`
	Difficulty int          `json:"difficulty"`
	Tags       []string     `json:"tags"`
	CreatedBy  uint64       `json:"created_by"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// PointOption is a lightweight point used by selectors.
type PointOption struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	DomainID uint64 `json:"domain_id"`
}

// RelationDTO is the API view of a Relation.
type RelationDTO struct {
	ID        uint64    `json:"id"`
	SourceID  uint64    `json:"source_id"`
	TargetID  uint64    `json:"target_id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

// ToPointDTO maps a Point.
func ToPointDTO(p Point) PointDTO {
	images := []PointImage{}
	if p.ImagesJSON != "" {
		_ = json.Unmarshal([]byte(p.ImagesJSON), &images)
	}
	if images == nil {
		images = []PointImage{}
	}
	return PointDTO{
		ID: p.ID, DomainID: p.DomainID, ParentID: p.ParentID, Name: p.Name, Summary: p.Summary,
		Content: p.Content, Images: images, Difficulty: p.Difficulty, Tags: SplitTags(p.Tags), CreatedBy: p.CreatedBy,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

type PointImage struct {
	URL     string `json:"url"`
	Alt     string `json:"alt"`
	Caption string `json:"caption"`
	Source  string `json:"source"`
}

func ValidImages(images []PointImage) bool {
	if len(images) > 6 {
		return false
	}
	for _, image := range images {
		parsed, err := url.Parse(image.URL)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || len(image.URL) > 2048 || len(strings.TrimSpace(image.Alt)) == 0 || len(image.Alt) > 512 || len(image.Caption) > 1024 || len(image.Source) > 512 {
			return false
		}
	}
	return true
}

// ToRelationDTO maps a Relation.
func ToRelationDTO(r Relation) RelationDTO {
	return RelationDTO{ID: r.ID, SourceID: r.SourceID, TargetID: r.TargetID, Type: r.Type, CreatedAt: r.CreatedAt}
}

// SplitTags parses the stored tag string.
func SplitTags(s string) []string {
	out := []string{}
	for _, t := range strings.Split(s, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// JoinTags normalises and stores tags (trimmed, de-duplicated, no commas).
func JoinTags(tags []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(strings.ReplaceAll(t, ",", " "))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return strings.Join(out, ",")
}
