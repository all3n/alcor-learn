package content

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var xmlUnmarshal = xml.Unmarshal

var arxivCategory = regexp.MustCompile(`^[a-z-]+\.[A-Z]{2}$`)

type ArxivSource struct {
	fetcher  Fetcher
	endpoint string
}

func NewArxivSource(fetcher Fetcher) *ArxivSource {
	return &ArxivSource{fetcher: fetcher, endpoint: "https://export.arxiv.org/api/query"}
}

type ArxivConfig struct {
	Categories []string `json:"categories"`
	Keywords   string   `json:"keywords"`
	MaxResults int      `json:"max_results"`
}

func (s *ArxivSource) Validate(_ context.Context, raw json.RawMessage) error {
	var config ArxivConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		return fmt.Errorf("decode arXiv config: %w", err)
	}
	if len(config.Categories) == 0 || len(config.Categories) > 10 {
		return fmt.Errorf("categories must contain 1 to 10 values")
	}
	for _, category := range config.Categories {
		if !arxivCategory.MatchString(category) {
			return fmt.Errorf("invalid arXiv category %q", category)
		}
	}
	if config.MaxResults < 1 || config.MaxResults > 100 {
		return fmt.Errorf("max_results must be between 1 and 100")
	}
	return nil
}

func (s *ArxivSource) Fetch(ctx context.Context, input FetchInput) (FetchOutput, error) {
	if err := s.Validate(ctx, input.Config); err != nil {
		return FetchOutput{}, err
	}
	var config ArxivConfig
	_ = json.Unmarshal(input.Config, &config)
	parts := make([]string, 0, len(config.Categories)+1)
	for _, category := range config.Categories {
		parts = append(parts, "cat:"+category)
	}
	query := "(" + strings.Join(parts, " OR ") + ")"
	if strings.TrimSpace(config.Keywords) != "" {
		query += " AND all:\"" + strings.ReplaceAll(strings.TrimSpace(config.Keywords), "\"", "") + "\""
	}
	values := url.Values{"search_query": {query}, "start": {"0"}, "max_results": {strconv.Itoa(config.MaxResults)}, "sortBy": {"submittedDate"}, "sortOrder": {"descending"}}
	data, _, err := s.fetcher.Get(ctx, s.endpoint+"?"+values.Encode(), 4<<20, "application/atom+xml", "application/xml")
	if err != nil {
		return FetchOutput{}, err
	}
	var document atomDocument
	if err := xmlUnmarshal(data, &document); err != nil {
		return FetchOutput{}, fmt.Errorf("parse arXiv Atom: %w", err)
	}
	items := atomItems(document.Entries, FeedConfig{Language: "en", ContentType: "paper"})
	return FetchOutput{Items: items}, nil
}
