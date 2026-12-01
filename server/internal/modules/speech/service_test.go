package speech

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/stretchr/testify/require"
)

type profiles struct{}

func (profiles) FindProfile(_ context.Context, userID uint64, code string) (*language.Profile, error) {
	if userID == 99 {
		return nil, language.ErrProfileNotFound
	}
	return &language.Profile{}, nil
}

type fixtureProvider struct {
	calls   atomic.Int32
	gate    chan struct{}
	started chan struct{}
}

func (*fixtureProvider) Voices(_ context.Context, code string) ([]Voice, error) {
	locale := map[string]string{"en": "en-US", "ru": "ru-RU"}[code]
	return []Voice{{"fixture", locale, "Fixture"}}, nil
}
func (provider *fixtureProvider) Synthesize(ctx context.Context, _ Input) (Audio, error) {
	provider.calls.Add(1)
	if provider.started != nil {
		select {
		case provider.started <- struct{}{}:
		default:
		}
	}
	if provider.gate != nil {
		select {
		case <-provider.gate:
		case <-ctx.Done():
			return Audio{}, ctx.Err()
		}
	}
	return Audio{[]byte("ID3fixture"), "audio/mpeg"}, nil
}
func newSpeechTest(t *testing.T, provider Provider) *Service {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	return NewService(NewRepository(db), config.SpeechConfig{Providers: map[string]config.SpeechProviderConfig{"fixture": {Type: "google"}}}, profiles{}, map[string]Provider{"fixture": provider})
}
func TestPreferencesValidationAndUserIsolation(t *testing.T) {
	service := newSpeechTest(t, &fixtureProvider{})
	ctx := context.Background()
	preference, err := service.Preference(ctx, 1, "en")
	require.NoError(t, err)
	require.Equal(t, "browser", preference.Provider)
	for _, code := range []string{"en", "ru"} {
		locale := map[string]string{"en": "en-US", "ru": "ru-RU"}[code]
		_, err = service.SavePreference(ctx, 1, code, Preference{Provider: "fixture", Locale: locale, Voice: "fixture", Rate: 0.8})
		require.NoError(t, err)
	}
	_, err = service.SavePreference(ctx, 1, "en", Preference{Provider: "browser", Locale: "en-GB", Voice: "device", Rate: 1.2})
	require.NoError(t, err)
	preference, err = service.Preference(ctx, 1, "en")
	require.NoError(t, err)
	require.Equal(t, 1.2, preference.Rate)
	preference, err = service.Preference(ctx, 1, "ru")
	require.NoError(t, err)
	require.Equal(t, 0.8, preference.Rate)
	preference, err = service.Preference(ctx, 2, "en")
	require.NoError(t, err)
	require.Equal(t, "browser", preference.Provider)
	input := Input{LanguageCode: "en", Provider: "fixture", Locale: "en-US", Voice: "fixture", Rate: 1, Text: "hello"}
	for _, change := range []func(*Input){func(value *Input) { value.Text = strings.Repeat("字", 501) }, func(value *Input) { value.Rate = 3 }, func(value *Input) { value.Locale = "ru-RU" }, func(value *Input) { value.Voice = "fake" }, func(value *Input) { value.Provider = "browser" }} {
		invalid := input
		change(&invalid)
		_, err = service.Synthesize(ctx, 1, invalid)
		require.Error(t, err)
	}
	_, err = service.Synthesize(ctx, 99, input)
	require.ErrorIs(t, err, errs.ErrNotFound)
}
func TestAudioCacheDeduplicationExpiryAndBounds(t *testing.T) {
	provider := &fixtureProvider{gate: make(chan struct{}), started: make(chan struct{}, 1)}
	service := newSpeechTest(t, provider)
	input := Input{LanguageCode: "en", Provider: "fixture", Locale: "en-US", Voice: "fixture", Rate: 1, Text: "hello"}
	var workers sync.WaitGroup
	errors := make(chan error, 8)
	for range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			_, err := service.Synthesize(context.Background(), 1, input)
			errors <- err
		}()
	}
	<-provider.started
	close(provider.gate)
	workers.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	require.EqualValues(t, 1, provider.calls.Load())
	_, err := service.Synthesize(context.Background(), 2, input)
	require.NoError(t, err)
	require.EqualValues(t, 2, provider.calls.Load())
	service.mu.Lock()
	for key, entry := range service.cache {
		entry.expires = time.Now().Add(-time.Second)
		service.cache[key] = entry
	}
	service.mu.Unlock()
	_, err = service.Synthesize(context.Background(), 1, input)
	require.NoError(t, err)
	require.EqualValues(t, 3, provider.calls.Load())
	for index := range 130 {
		input.Text = fmt.Sprint(index)
		_, err = service.Synthesize(context.Background(), 1, input)
		require.NoError(t, err)
	}
	require.LessOrEqual(t, len(service.cache), 128)
	require.LessOrEqual(t, service.bytes, 64*1024*1024)
}
