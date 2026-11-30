package content

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type FeedSource struct{ fetcher Fetcher }

func NewFeedSource(fetcher Fetcher) *FeedSource { return &FeedSource{fetcher: fetcher} }

type FeedConfig struct {
	URL         string `json:"url"`
	Language    string `json:"language"`
	ContentType string `json:"content_type"`
}

func (s *FeedSource) Validate(_ context.Context, raw json.RawMessage) error {
	var config FeedConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		return fmt.Errorf("decode feed config: %w", err)
	}
	parsed, err := url.Parse(config.URL)
	if err != nil || validateHTTPSURL(parsed) != nil {
		return fmt.Errorf("feed url must be public HTTPS")
	}
	if config.ContentType != "" && config.ContentType != "article" && config.ContentType != "audio" && config.ContentType != "video" {
		return fmt.Errorf("unsupported content_type")
	}
	return nil
}

func (s *FeedSource) Fetch(ctx context.Context, input FetchInput) (FetchOutput, error) {
	if err := s.Validate(ctx, input.Config); err != nil {
		return FetchOutput{}, err
	}
	var config FeedConfig
	_ = json.Unmarshal(input.Config, &config)
	data, _, err := s.fetcher.Get(ctx, config.URL, 4<<20, "application/rss+xml", "application/atom+xml", "application/xml", "text/xml")
	if err != nil {
		return FetchOutput{}, err
	}
	items, err := parseFeed(data, config)
	if err != nil {
		return FetchOutput{}, err
	}
	limit := input.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if len(items) > limit {
		items = items[:limit]
	}
	return FetchOutput{Items: items}, nil
}

type rssDocument struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}
type rssItem struct {
	GUID        string `xml:"guid"`
	Title       string `xml:"title"`
	Description string `xml:"description"`
	Link        string `xml:"link"`
	PubDate     string `xml:"pubDate"`
	Enclosure   struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"enclosure"`
	Categories []string `xml:"category"`
	Author     string   `xml:"author"`
}
type atomDocument struct {
	Entries []atomEntry `xml:"entry"`
}
type atomEntry struct {
	ID        string `xml:"id"`
	Title     string `xml:"title"`
	Summary   string `xml:"summary"`
	Content   string `xml:"content"`
	Published string `xml:"published"`
	Updated   string `xml:"updated"`
	Links     []struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
		Type string `xml:"type,attr"`
	} `xml:"link"`
	Authors []struct {
		Name string `xml:"name"`
	} `xml:"author"`
	Categories []struct {
		Term string `xml:"term,attr"`
	} `xml:"category"`
}

func parseFeed(data []byte, config FeedConfig) ([]SourceItem, error) {
	var root struct{ XMLName xml.Name }
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse feed XML: %w", err)
	}
	if strings.EqualFold(root.XMLName.Local, "rss") {
		var document rssDocument
		if err := xml.Unmarshal(data, &document); err != nil {
			return nil, err
		}
		items := make([]SourceItem, 0, len(document.Channel.Items))
		for _, value := range document.Channel.Items {
			published, _ := parseFeedTime(value.PubDate)
			contentType := config.ContentType
			if contentType == "" {
				contentType = "article"
			}
			item := SourceItem{ExternalID: value.GUID, Title: value.Title, Summary: stripMarkup(value.Description), URL: value.Link, ContentType: contentType, Language: config.Language, PublishedAt: published, Authors: []string{value.Author}, Tags: value.Categories}
			if strings.HasPrefix(strings.ToLower(value.Enclosure.Type), "audio/") {
				item.AudioURL, item.ContentType = value.Enclosure.URL, "audio"
			}
			normalizeSourceItem(&item)
			item.ExternalID = StableExternalID(item)
			items = append(items, item)
		}
		return items, nil
	}
	if strings.EqualFold(root.XMLName.Local, "feed") {
		var document atomDocument
		if err := xml.Unmarshal(data, &document); err != nil {
			return nil, err
		}
		return atomItems(document.Entries, config), nil
	}
	return nil, fmt.Errorf("unsupported feed root %q", root.XMLName.Local)
}

func atomItems(entries []atomEntry, config FeedConfig) []SourceItem {
	items := make([]SourceItem, 0, len(entries))
	for _, value := range entries {
		published, _ := parseFeedTime(firstNonEmpty(value.Published, value.Updated))
		item := SourceItem{ExternalID: value.ID, Title: value.Title, Summary: stripMarkup(firstNonEmpty(value.Summary, value.Content)), ContentType: firstNonEmpty(config.ContentType, "article"), Language: config.Language, PublishedAt: published}
		for _, link := range value.Links {
			switch {
			case link.Rel == "enclosure" && strings.HasPrefix(link.Type, "audio/"):
				item.AudioURL, item.ContentType = link.Href, "audio"
			case link.Rel == "alternate" || link.Rel == "":
				if item.URL == "" {
					item.URL = link.Href
				}
			}
		}
		for _, author := range value.Authors {
			item.Authors = append(item.Authors, author.Name)
		}
		for _, category := range value.Categories {
			item.Tags = append(item.Tags, category.Term)
		}
		normalizeSourceItem(&item)
		item.ExternalID = StableExternalID(item)
		items = append(items, item)
	}
	return items
}

func parseFeedTime(value string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano, time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822} {
		if parsed, err := time.Parse(layout, strings.TrimSpace(value)); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported feed time %q", value)
}
func stripMarkup(value string) string {
	return strings.TrimSpace(strings.NewReplacer("<![CDATA[", "", "]]>", "", "<p>", "", "</p>", "", "\n", " ").Replace(value))
}
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
