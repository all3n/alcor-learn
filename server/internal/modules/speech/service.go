package speech

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

type ProfileReader interface {
	FindProfile(context.Context, uint64, string) (*language.Profile, error)
}
type cachedAudio struct {
	audio   Audio
	expires time.Time
	touched uint64
}
type voiceEntry struct {
	voices  []Voice
	expires time.Time
}
type flight struct {
	done  chan struct{}
	audio Audio
	err   error
}

type Service struct {
	repo      *Repository
	profiles  ProfileReader
	cfg       config.SpeechConfig
	providers map[string]Provider
	mu        sync.Mutex
	voices    map[string]voiceEntry
	cache     map[[32]byte]cachedAudio
	flights   map[[32]byte]*flight
	bytes     int
	sequence  uint64
	slots     chan struct{}
}

func NewService(repo *Repository, cfg config.SpeechConfig, profiles ProfileReader, providers map[string]Provider) *Service {
	return &Service{repo: repo, profiles: profiles, cfg: cfg, providers: providers, voices: map[string]voiceEntry{}, cache: map[[32]byte]cachedAudio{}, flights: map[[32]byte]*flight{}, slots: make(chan struct{}, 4)}
}

func (service *Service) profile(ctx context.Context, userID uint64, code string) error {
	if code != strings.ToLower(strings.TrimSpace(code)) || len(code) > 16 || !localePattern.MatchString(code) {
		return errs.ErrBadRequest
	}
	_, err := service.profiles.FindProfile(ctx, userID, code)
	return err
}

func (service *Service) voiceList(ctx context.Context, id, code string) ([]Voice, error) {
	key := id + ":" + code
	service.mu.Lock()
	cached, ok := service.voices[key]
	service.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.voices, nil
	}
	provider := service.providers[id]
	if provider == nil {
		return nil, errUnavailable
	}
	voices, err := provider.Voices(ctx, code)
	if err != nil {
		return nil, errUnavailable
	}
	service.mu.Lock()
	if len(service.voices) >= 128 {
		service.voices = map[string]voiceEntry{}
	}
	service.voices[key] = voiceEntry{voices, time.Now().Add(10 * time.Minute)}
	service.mu.Unlock()
	return voices, nil
}

func (service *Service) Providers(ctx context.Context, userID uint64, code string) ([]Descriptor, error) {
	if err := service.profile(ctx, userID, code); err != nil {
		return nil, err
	}
	entries := map[string]string{"google": "Google Cloud TTS", "youdao": "网易有道智云"}
	for id, entry := range service.cfg.Providers {
		entries[id] = entry.Label
		if entries[id] == "" {
			entries[id] = id
		}
	}
	ids := []string{}
	for id := range entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := []Descriptor{{ID: "browser", Label: "浏览器语音", Available: true, Message: "音色由当前设备提供，可能使用系统在线语音服务", Voices: []Voice{}}}
	for _, id := range ids {
		descriptor := Descriptor{ID: id, Label: entries[id], Message: "尚未配置官方凭据", Voices: []Voice{}}
		if service.providers[id] != nil {
			voices, err := service.voiceList(ctx, id, code)
			if err != nil {
				descriptor.Message = errUnavailable.Error()
			} else if len(voices) == 0 {
				descriptor.Message = "此渠道暂无该语言的可用音色"
			} else {
				descriptor.Available, descriptor.Message, descriptor.Voices = true, "点击播放将向此渠道发送当前文本", voices
			}
		}
		result = append(result, descriptor)
	}
	return result, nil
}

func (service *Service) Preference(ctx context.Context, userID uint64, code string) (*Preference, error) {
	if err := service.profile(ctx, userID, code); err != nil {
		return nil, err
	}
	preference, err := service.repo.Get(ctx, userID, code)
	if err != nil || preference != nil {
		return preference, err
	}
	locale := code
	if defaults := map[string]string{"en": "en-US", "ru": "ru-RU", "zh": "zh-CN", "ja": "ja-JP", "fr": "fr-FR", "de": "de-DE", "es": "es-ES"}; defaults[code] != "" {
		locale = defaults[code]
	}
	return &Preference{LanguageCode: code, Provider: "browser", Locale: locale, Rate: 1}, nil
}

func (service *Service) validate(ctx context.Context, preference Preference, allowBrowser bool) error {
	if math.IsNaN(preference.Rate) || preference.Rate < 0.5 || preference.Rate > 2 || len(preference.Provider) > 64 || len(preference.Voice) > 192 || !matchesLanguage(preference.LanguageCode, preference.Locale) {
		return errs.ErrBadRequest.WithMessage("语言、音色或语速无效")
	}
	if preference.Provider == "browser" && allowBrowser {
		return nil
	}
	voices, err := service.voiceList(ctx, preference.Provider, preference.LanguageCode)
	if err != nil {
		return errs.ErrBadRequest.WithMessage("当前渠道不可用，请重新选择")
	}
	for _, voice := range voices {
		if voice.Name == preference.Voice && strings.EqualFold(voice.Locale, preference.Locale) {
			return nil
		}
	}
	return errs.ErrBadRequest.WithMessage("此渠道不支持所选语言或音色")
}

func (service *Service) SavePreference(ctx context.Context, userID uint64, code string, input Preference) (*Preference, error) {
	if err := service.profile(ctx, userID, code); err != nil {
		return nil, err
	}
	preference := Preference{UserID: userID, LanguageCode: code, Provider: input.Provider, Locale: input.Locale, Voice: input.Voice, Rate: input.Rate}
	if err := service.validate(ctx, preference, true); err != nil {
		return nil, err
	}
	if err := service.repo.Save(ctx, &preference); err != nil {
		return nil, err
	}
	return &preference, nil
}

func (service *Service) Synthesize(ctx context.Context, userID uint64, input Input) (Audio, error) {
	if err := service.profile(ctx, userID, input.LanguageCode); err != nil {
		return Audio{}, err
	}
	if strings.TrimSpace(input.Text) == "" || utf8.RuneCountInString(input.Text) > 500 || len(input.Text) > 2000 || input.Provider == "browser" {
		return Audio{}, errs.ErrBadRequest.WithMessage("文本最多 500 字且不超过 2000 UTF-8 字节；浏览器语音请在本机播放")
	}
	if err := service.validate(ctx, Preference{LanguageCode: input.LanguageCode, Provider: input.Provider, Locale: input.Locale, Voice: input.Voice, Rate: input.Rate}, false); err != nil {
		return Audio{}, err
	}
	encoded, _ := json.Marshal(struct {
		UserID uint64
		Input  Input
	}{userID, input})
	key := sha256.Sum256(encoded)
	service.mu.Lock()
	service.sequence++
	if cached, ok := service.cache[key]; ok && time.Now().Before(cached.expires) {
		cached.touched = service.sequence
		service.cache[key] = cached
		service.mu.Unlock()
		return cached.audio, nil
	}
	if pending := service.flights[key]; pending != nil {
		service.mu.Unlock()
		select {
		case <-ctx.Done():
			return Audio{}, ctx.Err()
		case <-pending.done:
			return pending.audio, pending.err
		}
	}
	pending := &flight{done: make(chan struct{})}
	service.flights[key] = pending
	service.mu.Unlock()
	select {
	case service.slots <- struct{}{}:
		callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		pending.audio, pending.err = service.providers[input.Provider].Synthesize(callCtx, input)
		cancel()
		<-service.slots
	default:
		pending.err = errs.ErrConflict.WithMessage("发音请求较多，请稍后重试")
	}
	if pending.err == nil && (len(pending.audio.Data) == 0 || len(pending.audio.Data) > maxAudio || !isMP3(pending.audio.MIME)) {
		pending.err = errUnavailable
	}
	if pending.err != nil && !errors.Is(pending.err, errs.ErrConflict) {
		pending.err = errs.ErrInternal.WithMessage("发音失败，请检查渠道配置、额度或稍后重试")
	}
	service.mu.Lock()
	if pending.err == nil {
		for cachedKey, entry := range service.cache {
			if time.Now().After(entry.expires) {
				delete(service.cache, cachedKey)
				service.bytes -= len(entry.audio.Data)
			}
		}
		if old, ok := service.cache[key]; ok {
			delete(service.cache, key)
			service.bytes -= len(old.audio.Data)
		}
		for len(service.cache) >= 128 || service.bytes+len(pending.audio.Data) > 64*1024*1024 {
			var oldest [32]byte
			touched := uint64(math.MaxUint64)
			for cachedKey, entry := range service.cache {
				if entry.touched < touched {
					oldest, touched = cachedKey, entry.touched
				}
			}
			service.bytes -= len(service.cache[oldest].audio.Data)
			delete(service.cache, oldest)
		}
		service.sequence++
		service.cache[key] = cachedAudio{pending.audio, time.Now().Add(15 * time.Minute), service.sequence}
		service.bytes += len(pending.audio.Data)
	}
	delete(service.flights, key)
	close(pending.done)
	service.mu.Unlock()
	return pending.audio, pending.err
}
