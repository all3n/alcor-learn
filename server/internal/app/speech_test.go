package app_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/modules/speech"
	"github.com/stretchr/testify/require"
)

type speechTransport struct{ next http.RoundTripper }

func (transport speechTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "texttospeech.googleapis.com" {
		return transport.next.RoundTrip(request)
	}
	body := `{"voices":[{"name":"fixture-en","languageCodes":["en-US"]}]}`
	if request.Method == "POST" {
		body = `{"audioContent":"` + base64.StdEncoding.EncodeToString([]byte("ID3fixture")) + `"}`
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

type localSpeechTransport struct {
	next    http.RoundTripper
	fixture *url.URL
}

func (transport localSpeechTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "texttospeech.googleapis.com" && request.URL.Host != "openapi.youdao.com" {
		return transport.next.RoundTrip(request)
	}
	local := request.Clone(request.Context())
	local.URL.Scheme = transport.fixture.Scheme
	local.URL.Host = transport.fixture.Host
	return transport.next.RoundTrip(local)
}

func TestSpeechLocalFixturesAndDatabaseRestart(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/v1/voices":
			require.Equal(t, "fixture-google-key", request.Header.Get("X-Goog-Api-Key"))
			writer.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(writer, `{"voices":[{"name":"fixture-en","languageCodes":["en-US"]}]}`)
		case "/v1/text:synthesize":
			require.Equal(t, "fixture-google-key", request.Header.Get("X-Goog-Api-Key"))
			writer.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(writer, `{"audioContent":"`+base64.StdEncoding.EncodeToString([]byte("ID3google-fixture"))+`"}`)
		case "/ttsapi":
			require.NoError(t, request.ParseForm())
			require.Equal(t, "fixture-youdao-key", request.Form.Get("appKey"))
			require.Equal(t, "exiaomei", request.Form.Get("voiceName"))
			require.Equal(t, "Привет", request.Form.Get("q"))
			require.Equal(t, "v3", request.Form.Get("signType"))
			writer.Header().Set("Content-Type", "audio/mp3")
			_, _ = io.WriteString(writer, "ID3youdao-fixture")
		default:
			http.NotFound(writer, request)
		}
	}))
	defer fixture.Close()
	fixtureURL, err := url.Parse(fixture.URL)
	require.NoError(t, err)
	previous := http.DefaultTransport
	http.DefaultTransport = localSpeechTransport{previous, fixtureURL}
	t.Cleanup(func() { http.DefaultTransport = previous })
	dsn := filepath.Join(t.TempDir(), "speech-acceptance.db")
	configure := func(cfg *config.Config) {
		cfg.Database.DSN = dsn
		cfg.Speech.Providers = map[string]config.SpeechProviderConfig{
			"google": {Type: "google", APIKey: "fixture-google-key"},
			"youdao": {Type: "youdao", AppKey: "fixture-youdao-key", AppSecret: "fixture-youdao-secret"},
		}
	}
	first := newConfiguredHarness(t, configure)
	token := first.login("admin", "admin-pass-123")
	for _, code := range []string{"en", "ru"} {
		require.Equal(t, 201, first.do("POST", "/language/profiles", token, map[string]any{"language_code": code}).Status)
		require.Equal(t, 200, first.do("GET", "/speech/providers?language_code="+code, token, nil).Status)
	}
	preferences := []speech.Preference{
		{LanguageCode: "en", Provider: "google", Locale: "en-US", Voice: "fixture-en", Rate: 1},
		{LanguageCode: "ru", Provider: "youdao", Locale: "ru-RU", Voice: "exiaomei", Rate: 0.8},
	}
	for index, preference := range preferences {
		require.Equal(t, 200, first.do("PUT", "/speech/preferences/"+preference.LanguageCode, token, preference).Status)
		text := []string{"Hello", "Привет"}[index]
		input := speech.Input{LanguageCode: preference.LanguageCode, Provider: preference.Provider, Locale: preference.Locale, Voice: preference.Voice, Rate: preference.Rate, Text: text}
		body, err := json.Marshal(input)
		require.NoError(t, err)
		request, err := http.NewRequest("POST", first.srv.URL+"/api/v1/speech/synthesize", bytes.NewReader(body))
		require.NoError(t, err)
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		audio, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		require.NoError(t, err)
		require.Equal(t, 200, response.StatusCode)
		require.Equal(t, "audio/mpeg", response.Header.Get("Content-Type"))
		require.Equal(t, "ID3"+preference.Provider+"-fixture", string(audio))
	}
	first.srv.Close()
	require.NoError(t, database.Close(first.db))
	restarted := newConfiguredHarness(t, configure)
	token = restarted.login("admin", "admin-pass-123")
	for _, preference := range preferences {
		saved := decode[speech.Preference](t, restarted.do("GET", "/speech/preferences/"+preference.LanguageCode, token, nil))
		require.Equal(t, preference.Provider, saved.Provider)
		require.Equal(t, preference.Voice, saved.Voice)
		require.Equal(t, preference.Rate, saved.Rate)
	}
}

func TestSpeechHTTPAndFamilyPermissions(t *testing.T) {
	previous := http.DefaultTransport
	http.DefaultTransport = speechTransport{previous}
	t.Cleanup(func() { http.DefaultTransport = previous })
	h := newConfiguredHarness(t, func(cfg *config.Config) {
		cfg.Speech.Providers = map[string]config.SpeechProviderConfig{"google": {Type: "google", APIKey: "private-fixture-key"}}
	})
	require.Equal(t, 401, h.do("GET", "/speech/providers?language_code=en", "", nil).Status)
	admin := h.login("admin", "admin-pass-123")
	child := decode[idOnly](t, h.do("POST", "/family/children", admin, map[string]any{"username": "speech-child", "display_name": "语音学习者"}))
	require.Equal(t, 201, h.doActAs("POST", "/language/profiles", admin, child.ID, map[string]any{"language_code": "en"}).Status)
	providers := h.doActAs("GET", "/speech/providers?language_code=en", admin, child.ID, nil)
	require.Equal(t, 200, providers.Status, providers.Error)
	require.Contains(t, string(providers.Data), "fixture-en")
	require.NotContains(t, string(providers.Data), "private-fixture-key")
	preference := map[string]any{"language_code": "en", "provider": "google", "locale": "en-US", "voice": "fixture-en", "rate": 0.8}
	for range 2 {
		require.Equal(t, 200, h.doActAs("PUT", "/speech/preferences/en", admin, child.ID, preference).Status)
	}
	saved := decode[speech.Preference](t, h.doActAs("GET", "/speech/preferences/en", admin, child.ID, nil))
	require.Equal(t, 0.8, saved.Rate)
	require.Equal(t, 404, h.do("GET", "/speech/preferences/en", admin, nil).Status)
	request, err := http.NewRequest("POST", h.srv.URL+"/api/v1/speech/synthesize", bytes.NewBufferString(`{"language_code":"en","provider":"google","locale":"en-US","voice":"fixture-en","rate":0.8,"text":"hello"}`))
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+admin)
	request.Header.Set("X-Act-As-User", strconv.FormatUint(child.ID, 10))
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.Equal(t, 200, response.StatusCode)
	require.Equal(t, "ID3fixture", string(data))
	require.Equal(t, "audio/mpeg", response.Header.Get("Content-Type"))
	require.Equal(t, "no-store", response.Header.Get("Cache-Control"))
	require.Equal(t, 201, h.do("POST", "/auth/register", "", map[string]string{"username": "speech-viewer", "password": "viewer-pass-123"}).Status)
	viewer := h.login("speech-viewer", "viewer-pass-123")
	share := decode[struct {
		Token string `json:"token"`
	}](t, h.do("POST", "/family/shares", admin, map[string]any{"target_user_id": child.ID, "permission": "viewer"}))
	require.Equal(t, 200, h.do("POST", "/family/shares/accept", viewer, map[string]string{"token": share.Token}).Status)
	require.Equal(t, 200, h.doActAs("GET", "/speech/preferences/en", viewer, child.ID, nil).Status)
	require.Equal(t, 403, h.doActAs("PUT", "/speech/preferences/en", viewer, child.ID, preference).Status)
	require.Equal(t, 403, h.doActAs("POST", "/speech/synthesize", viewer, child.ID, map[string]any{}).Status)
	var count int64
	require.NoError(t, h.db.Table("language_speech_preferences").Count(&count).Error)
	require.EqualValues(t, 1, count)
}
