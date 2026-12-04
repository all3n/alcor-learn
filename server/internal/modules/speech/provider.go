package speech

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/config"
)

const maxAudio = 5 * 1024 * 1024

var errUnavailable = errors.New("发音渠道暂时不可用，请检查配置、额度或稍后重试")
var localePattern = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`)

type Provider interface {
	Voices(context.Context, string) ([]Voice, error)
	Synthesize(context.Context, Input) (Audio, error)
}

func baseLanguage(value string) string { return strings.Split(strings.ToLower(value), "-")[0] }
func matchesLanguage(code, locale string) bool {
	return localePattern.MatchString(locale) && baseLanguage(code) == baseLanguage(locale) && (!strings.Contains(code, "-") || strings.EqualFold(code, locale))
}

func safeClient(transport http.RoundTripper) *http.Client {
	return &http.Client{Transport: transport, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect denied") }}
}

func NewProviders(cfg config.SpeechConfig, transport http.RoundTripper) map[string]Provider {
	providers := map[string]Provider{}
	for id, entry := range cfg.Providers {
		switch entry.Type {
		case "google":
			if entry.APIKey != "" || entry.AccessToken != "" {
				providers[id] = &Google{Client: safeClient(transport), Config: entry}
			}
		case "youdao":
			if entry.AppKey != "" && entry.AppSecret != "" {
				providers[id] = &Youdao{Client: safeClient(transport), Config: entry}
			}
		}
	}
	return providers
}

func readResponse(response *http.Response, limit int64) ([]byte, error) {
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || len(data) == 0 || int64(len(data)) > limit {
		return nil, errUnavailable
	}
	return data, nil
}

func isMP3(value string) bool {
	mediaType, _, err := mime.ParseMediaType(value)
	return err == nil && (mediaType == "audio/mpeg" || mediaType == "audio/mp3")
}
