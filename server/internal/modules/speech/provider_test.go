package speech

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/stretchr/testify/require"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (transport roundTrip) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}
func response(body, contentType string) *http.Response {
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestOfficialProviderContracts(t *testing.T) {
	input := Input{LanguageCode: "en", Voice: "fixture-en", Locale: "en-US", Rate: 0.8, Text: "Hello world"}
	google := &Google{Config: config.SpeechProviderConfig{APIKey: "private-fixture"}, Client: safeClient(roundTrip(func(request *http.Request) (*http.Response, error) {
		require.Equal(t, "https", request.URL.Scheme)
		require.Equal(t, "texttospeech.googleapis.com", request.URL.Host)
		require.Equal(t, "private-fixture", request.Header.Get("X-Goog-Api-Key"))
		require.NotContains(t, request.URL.String(), "private-fixture")
		if request.Method == "GET" {
			return response(`{"voices":[{"name":"fixture-en","languageCodes":["en-US","en-GB"]},{"name":"fixture-ru","languageCodes":["ru-RU"]}]}`, "application/json"), nil
		}
		var payload struct {
			Input       map[string]string
			Voice       map[string]string
			AudioConfig map[string]any
		}
		require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
		require.Equal(t, input.Text, payload.Input["text"])
		require.Equal(t, "MP3", payload.AudioConfig["audioEncoding"])
		return response(`{"audioContent":"`+base64.StdEncoding.EncodeToString([]byte("ID3fixture"))+`"}`, "application/json"), nil
	}))}
	voices, err := google.Voices(context.Background(), "en")
	require.NoError(t, err)
	require.Len(t, voices, 2)
	audio, err := google.Synthesize(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, "ID3fixture", string(audio.Data))
	youdao := &Youdao{Config: config.SpeechProviderConfig{AppKey: "app", AppSecret: "private-fixture"}, Client: safeClient(roundTrip(func(request *http.Request) (*http.Response, error) {
		require.Equal(t, "openapi.youdao.com", request.URL.Host)
		require.Equal(t, "/ttsapi", request.URL.Path)
		require.NoError(t, request.ParseForm())
		require.Equal(t, "v3", request.Form.Get("signType"))
		require.Equal(t, "fixture-en", request.Form.Get("voiceName"))
		require.Equal(t, "0.8", request.Form.Get("speed"))
		expected := sha256.Sum256([]byte("app" + input.Text + request.Form.Get("salt") + request.Form.Get("curtime") + "private-fixture"))
		require.Equal(t, hex.EncodeToString(expected[:]), request.Form.Get("sign"))
		return response("ID3fixture", "audio/mp3"), nil
	}))}
	audio, err = youdao.Synthesize(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, "audio/mpeg", audio.MIME)
	voices, err = youdao.Voices(context.Background(), "ru")
	require.NoError(t, err)
	require.Len(t, voices, 2)
	text := "零一二三四五六七八九十甲乙丙丁戊己庚辛壬癸😀"
	expected := sha256.Sum256([]byte("app零一二三四五六七八九22乙丙丁戊己庚辛壬癸😀salt123secret"))
	require.Equal(t, hex.EncodeToString(expected[:]), youdaoSign("app", "secret", text, "salt", "123"))
}

func TestProviderFailuresAndRedirects(t *testing.T) {
	for _, scenario := range []string{"json-error", "oversize", "empty", "bad-base64", "redirect", "cancel"} {
		t.Run(scenario, func(t *testing.T) {
			calls := 0
			client := safeClient(roundTrip(func(request *http.Request) (*http.Response, error) {
				calls++
				switch scenario {
				case "json-error":
					return response(`{"errorCode":202,"secret":"private-fixture"}`, "application/json"), nil
				case "oversize":
					return response(strings.Repeat("x", maxAudio+1), "audio/mp3"), nil
				case "empty":
					return response("", "audio/mp3"), nil
				case "bad-base64":
					return response(`{"audioContent":"!"}`, "application/json"), nil
				case "redirect":
					result := response("redirect", "text/plain")
					result.StatusCode = 302
					result.Header.Set("Location", "https://untrusted.example/audio")
					return result, nil
				default:
					return nil, context.Canceled
				}
			}))
			var provider Provider = &Youdao{Client: client}
			if scenario == "bad-base64" {
				provider = &Google{Client: client}
			}
			_, err := provider.Synthesize(context.Background(), Input{Text: "hello", Rate: 1})
			require.Error(t, err)
			require.NotContains(t, err.Error(), "private-fixture")
			require.Equal(t, 1, calls)
		})
	}
}
