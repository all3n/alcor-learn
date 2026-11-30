package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	BuiltinFeed  = "builtin.feed"
	BuiltinArxiv = "builtin.arxiv"
	SourceV1     = "source/v1"
)

type FetchInput struct {
	Config json.RawMessage `json:"config"`
	Cursor string          `json:"cursor,omitempty"`
	Limit  int             `json:"limit"`
}

type FetchOutput struct {
	Items      []SourceItem `json:"items"`
	NextCursor string       `json:"next_cursor,omitempty"`
}

type SourceItem struct {
	ExternalID  string    `json:"external_id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	URL         string    `json:"url"`
	AudioURL    string    `json:"audio_url,omitempty"`
	ImageURL    string    `json:"image_url,omitempty"`
	ContentType string    `json:"content_type"`
	Language    string    `json:"language"`
	Authors     []string  `json:"authors"`
	Tags        []string  `json:"tags"`
	PublishedAt time.Time `json:"published_at"`
}

type Source interface {
	Validate(context.Context, json.RawMessage) error
	Fetch(context.Context, FetchInput) (FetchOutput, error)
}

type PluginInvoker interface {
	Invoke(context.Context, string, string, string, []byte) ([]byte, error)
}

type Registry struct {
	builtins map[string]Source
	plugins  PluginInvoker
}

func NewRegistry(invoker PluginInvoker, builtins ...map[string]Source) *Registry {
	registered := map[string]Source{}
	if len(builtins) > 0 {
		for id, source := range builtins[0] {
			registered[id] = source
		}
	}
	return &Registry{builtins: registered, plugins: invoker}
}

func (r *Registry) Source(pluginID string) (Source, error) {
	if source, ok := r.builtins[pluginID]; ok {
		return source, nil
	}
	if r.plugins == nil {
		return nil, fmt.Errorf("source plugin %q is unavailable", pluginID)
	}
	return wasmSource{id: pluginID, invoker: r.plugins}, nil
}

type wasmSource struct {
	id      string
	invoker PluginInvoker
}

func (s wasmSource) Validate(ctx context.Context, config json.RawMessage) error {
	input, _ := json.Marshal(map[string]json.RawMessage{"config": config})
	output, err := s.invoker.Invoke(ctx, s.id, SourceV1, "validate", input)
	if err != nil {
		return err
	}
	if len(output) == 0 {
		return nil
	}
	var result struct {
		Valid bool   `json:"valid"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return fmt.Errorf("decode plugin validation: %w", err)
	}
	if !result.Valid {
		return fmt.Errorf("plugin config: %s", result.Error)
	}
	return nil
}

func (s wasmSource) Fetch(ctx context.Context, input FetchInput) (FetchOutput, error) {
	raw, _ := json.Marshal(input)
	output, err := s.invoker.Invoke(ctx, s.id, SourceV1, "fetch", raw)
	if err != nil {
		return FetchOutput{}, err
	}
	var result FetchOutput
	if err := json.Unmarshal(output, &result); err != nil {
		return FetchOutput{}, fmt.Errorf("decode plugin fetch output: %w", err)
	}
	for index := range result.Items {
		normalizeSourceItem(&result.Items[index])
	}
	return result, nil
}

func normalizeSourceItem(item *SourceItem) {
	item.Title = strings.TrimSpace(item.Title)
	item.Summary = strings.TrimSpace(item.Summary)
	item.URL = normalizeURL(item.URL)
	item.AudioURL = normalizeURL(item.AudioURL)
	item.ImageURL = normalizeURL(item.ImageURL)
	item.Authors = uniqueStrings(item.Authors)
	item.Tags = uniqueStrings(item.Tags)
	if item.ContentType == "" {
		item.ContentType = "article"
	}
}

func StableExternalID(item SourceItem) string {
	if strings.TrimSpace(item.ExternalID) != "" {
		return strings.TrimSpace(item.ExternalID)
	}
	value := normalizeURL(item.URL) + "\x00" + item.PublishedAt.UTC().Format(time.RFC3339Nano)
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func ContentHash(item SourceItem) string {
	raw, _ := json.Marshal(item)
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

func normalizeURL(value string) string {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Host == "" {
		return strings.TrimSpace(value)
	}
	parsed.Fragment = ""
	parsed.Host = strings.ToLower(parsed.Host)
	return parsed.String()
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}
