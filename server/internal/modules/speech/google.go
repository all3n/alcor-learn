package speech

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/all3n/alcor-learn/server/internal/config"
)

type Google struct {
	Client *http.Client
	Config config.SpeechProviderConfig
}

func (provider *Google) request(ctx context.Context, method, path string, data []byte) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, "https://texttospeech.googleapis.com/v1/"+path, bytes.NewReader(data))
	if err != nil {
		return nil, errUnavailable
	}
	request.Header.Set("Content-Type", "application/json")
	if provider.Config.APIKey != "" {
		request.Header.Set("X-Goog-Api-Key", provider.Config.APIKey)
	}
	if provider.Config.AccessToken != "" {
		request.Header.Set("Authorization", "Bearer "+provider.Config.AccessToken)
	}
	response, err := provider.Client.Do(request)
	if err != nil {
		return nil, errUnavailable
	}
	return response, nil
}

func (provider *Google) Voices(ctx context.Context, code string) ([]Voice, error) {
	response, err := provider.request(ctx, "GET", "voices?languageCode="+url.QueryEscape(code), nil)
	if err != nil {
		return nil, err
	}
	data, err := readResponse(response, 1024*1024)
	if err != nil {
		return nil, err
	}
	var result struct {
		Voices []struct {
			Name      string   `json:"name"`
			Languages []string `json:"languageCodes"`
		} `json:"voices"`
	}
	if json.Unmarshal(data, &result) != nil {
		return nil, errUnavailable
	}
	voices := []Voice{}
	for _, entry := range result.Voices {
		if entry.Name == "" || len(entry.Name) > 192 {
			continue
		}
		for _, locale := range entry.Languages {
			if matchesLanguage(code, locale) {
				voices = append(voices, Voice{entry.Name, locale, entry.Name})
			}
		}
	}
	return voices, nil
}

func (provider *Google) Synthesize(ctx context.Context, input Input) (Audio, error) {
	data, _ := json.Marshal(map[string]any{"input": map[string]string{"text": input.Text}, "voice": map[string]string{"languageCode": input.Locale, "name": input.Voice}, "audioConfig": map[string]any{"audioEncoding": "MP3", "speakingRate": input.Rate}})
	response, err := provider.request(ctx, "POST", "text:synthesize", data)
	if err != nil {
		return Audio{}, err
	}
	data, err = readResponse(response, 8*1024*1024)
	if err != nil {
		return Audio{}, err
	}
	var result struct {
		Content string `json:"audioContent"`
	}
	if json.Unmarshal(data, &result) != nil {
		return Audio{}, errUnavailable
	}
	audio, err := base64.StdEncoding.DecodeString(result.Content)
	if err != nil || len(audio) == 0 || len(audio) > maxAudio {
		return Audio{}, errUnavailable
	}
	return Audio{audio, "audio/mpeg"}, nil
}
