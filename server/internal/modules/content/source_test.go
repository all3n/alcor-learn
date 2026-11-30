package content

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixtureFetcher struct {
	body        []byte
	contentType string
	requested   string
}

func (f *fixtureFetcher) Get(_ context.Context, rawURL string, _ int64, _ ...string) ([]byte, string, error) {
	f.requested = rawURL
	return f.body, f.contentType, nil
}

func TestFeedSourceParsesRSSAudioAndAtom(t *testing.T) {
	rss := []byte(`<?xml version="1.0"?><rss version="2.0"><channel><item><guid>bbc-1</guid><title>Learning English</title><description>Daily lesson</description><link>https://example.com/lesson#fragment</link><pubDate>Sun, 30 Nov 2026 10:00:00 +0000</pubDate><author>BBC</author><category>english</category><enclosure url="https://example.com/audio.mp3" type="audio/mpeg" /></item></channel></rss>`)
	fetcher := &fixtureFetcher{body: rss, contentType: "application/rss+xml"}
	source := NewFeedSource(fetcher)
	config := json.RawMessage(`{"url":"https://example.com/rss","language":"en"}`)
	output, err := source.Fetch(context.Background(), FetchInput{Config: config, Limit: 10})
	require.NoError(t, err)
	require.Len(t, output.Items, 1)
	assert.Equal(t, "bbc-1", output.Items[0].ExternalID)
	assert.Equal(t, "audio", output.Items[0].ContentType)
	assert.Equal(t, "https://example.com/lesson", output.Items[0].URL)
	assert.Equal(t, []string{"BBC"}, output.Items[0].Authors)

	atom := []byte(`<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><entry><id>paper-1</id><title> New Paper </title><summary>Abstract</summary><published>2026-11-30T09:00:00Z</published><link rel="alternate" href="https://arxiv.org/abs/1"/><author><name>Alice</name></author><category term="cs.LG"/></entry></feed>`)
	items, err := parseFeed(atom, FeedConfig{Language: "en", ContentType: "paper"})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "paper", items[0].ContentType)
	assert.Equal(t, []string{"cs.LG"}, items[0].Tags)
}

func TestArxivBuildsWhitelistedQuery(t *testing.T) {
	fetcher := &fixtureFetcher{body: []byte(`<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"></feed>`), contentType: "application/atom+xml"}
	source := NewArxivSource(fetcher)
	config := json.RawMessage(`{"categories":["cs.LG","cs.AI"],"keywords":"agents","max_results":20}`)
	_, err := source.Fetch(context.Background(), FetchInput{Config: config})
	require.NoError(t, err)
	assert.Contains(t, fetcher.requested, "max_results=20")
	assert.Contains(t, fetcher.requested, "search_query=")
	assert.Error(t, source.Validate(context.Background(), json.RawMessage(`{"categories":["bad"],"max_results":20}`)))
}

type staticResolver struct{ addresses []net.IPAddr }

func (r staticResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return r.addresses, nil
}

func TestPublicAddressValidation(t *testing.T) {
	_, err := resolvePublic(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}}, "example.test")
	assert.ErrorContains(t, err, "private IP")
	_, err = resolvePublic(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP("169.254.169.254")}}}, "metadata.test")
	assert.ErrorContains(t, err, "private IP")
	ips, err := resolvePublic(context.Background(), staticResolver{addresses: []net.IPAddr{{IP: net.ParseIP("1.1.1.1")}}}, "example.test")
	require.NoError(t, err)
	assert.Equal(t, "1.1.1.1", ips[0].String())
}

func TestStableExternalIDAndContentHash(t *testing.T) {
	item := SourceItem{Title: "x", URL: "https://EXAMPLE.com/a#x", PublishedAt: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)}
	assert.Equal(t, StableExternalID(item), StableExternalID(item))
	assert.NotEmpty(t, ContentHash(item))
}

type fakeInvoker struct{ output []byte }

func (f fakeInvoker) Invoke(context.Context, string, string, string, []byte) ([]byte, error) {
	return f.output, nil
}

func TestWASMSourceNormalizesOutput(t *testing.T) {
	raw := []byte(`{"items":[{"title":" Item ","url":"https://EXAMPLE.com/a#x","published_at":"2026-11-30T00:00:00Z"}]}`)
	source, err := NewRegistry(fakeInvoker{output: raw}).Source("org.example.dynamic")
	require.NoError(t, err)
	output, err := source.Fetch(context.Background(), FetchInput{Config: json.RawMessage(`{}`)})
	require.NoError(t, err)
	assert.Equal(t, "Item", output.Items[0].Title)
	assert.Equal(t, "https://example.com/a", output.Items[0].URL)
}
