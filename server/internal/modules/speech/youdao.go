package speech

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/config"
)

type Youdao struct {
	Client *http.Client
	Config config.SpeechProviderConfig
}

func youdaoSign(appKey, secret, text, salt, timestamp string) string {
	characters := []rune(text)
	input := text
	if len(characters) > 20 {
		input = string(characters[:10]) + strconv.Itoa(len(characters)) + string(characters[len(characters)-10:])
	}
	digest := sha256.Sum256([]byte(appKey + input + salt + timestamp + secret))
	return hex.EncodeToString(digest[:])
}

func (provider *Youdao) Voices(_ context.Context, code string) ([]Voice, error) {
	entries := provider.Config.Voices
	if len(entries) == 0 {
		entries = []config.SpeechVoiceConfig{{Name: "Noah", Locale: "en-US", Label: "Noah · 美式英语"}, {Name: "neale", Locale: "en-GB", Label: "neale · 英式英语"}, {Name: "exiaomei", Locale: "ru-RU", Label: "俄小美"}, {Name: "exiaoshuai", Locale: "ru-RU", Label: "俄小帅"}, {Name: "youxiaoqin", Locale: "zh-CN", Label: "有小沁"}}
	}
	voices := []Voice{}
	for _, voice := range entries {
		if matchesLanguage(code, voice.Locale) {
			voices = append(voices, Voice{voice.Name, voice.Locale, voice.Label})
		}
	}
	return voices, nil
}

func (provider *Youdao) Synthesize(ctx context.Context, input Input) (Audio, error) {
	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		return Audio{}, errUnavailable
	}
	salt := hex.EncodeToString(saltBytes)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	form := url.Values{"q": {input.Text}, "appKey": {provider.Config.AppKey}, "salt": {salt}, "curtime": {timestamp}, "signType": {"v3"}, "sign": {youdaoSign(provider.Config.AppKey, provider.Config.AppSecret, input.Text, salt, timestamp)}, "voiceName": {input.Voice}, "format": {"mp3"}, "speed": {strconv.FormatFloat(input.Rate, 'f', -1, 64)}}
	request, err := http.NewRequestWithContext(ctx, "POST", "https://openapi.youdao.com/ttsapi", strings.NewReader(form.Encode()))
	if err != nil {
		return Audio{}, errUnavailable
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := provider.Client.Do(request)
	if err != nil {
		return Audio{}, errUnavailable
	}
	if !isMP3(response.Header.Get("Content-Type")) {
		response.Body.Close()
		return Audio{}, errUnavailable
	}
	data, err := readResponse(response, maxAudio)
	if err != nil {
		return Audio{}, err
	}
	return Audio{data, "audio/mpeg"}, nil
}
