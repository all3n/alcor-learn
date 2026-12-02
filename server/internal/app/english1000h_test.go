package app_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/app"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/english1000h"
)

type stub1000hLLM struct{}

func (stub1000hLLM) CompleteJSON(_ context.Context, _ config.LLMProviderConfig, _, _ string, _ any) (string, error) {
	return `{"written_english":"We reviewed the sprint backlog this morning.","spoken_english":"We went over our sprint tasks this morning.","key_phrases":[{"term":"go over","phonetic":"/ɡoʊ ˈoʊvər/","meaning":"仔细梳理","example":"Let's go over the plan together."}]}`, nil
}

func TestEnglish1000hHTTPAndFamilyPermissions(t *testing.T) {
	t.Setenv("ALCOR_SERVER_MODE", "test")
	cfg, err := config.Load("")
	require.NoError(t, err)
	cfg.Database.DSN = ":memory:"
	cfg.Database.LogLevel = "silent"
	cfg.Auth.AllowRegister = true
	cfg.Bootstrap.AdminPassword = "admin-pass-123"
	cfg.Server.ServeWeb = false
	cfg.Content.SyncTimeout = 50 * time.Millisecond
	cfg.Content.Lease = time.Second
	cfg.LLMDefault = "fixture/chat"
	cfg.Providers = map[string]config.LLMProviderConfig{
		"fixture": {Name: "fixture", BaseURL: "https://example.invalid", Model: "chat", APIKey: "secret"},
	}

	vendorDir := t.TempDir()
	cfg.Datasets.VendorDir = vendorDir

	repoRoot := filepath.Join(vendorDir, filepath.FromSlash(english1000h.VendorRepo))
	lessonPath := "1000-hours/sounds-of-american-english/3.1.1-ə.md"
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "1000-hours/sounds-of-american-english"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "1000-hours/public/images"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "1000-hours/public/audios"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(repoRoot, "book"), 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, filepath.FromSlash(lessonPath)), []byte(
		"# 3.1.1. <span class=\"pho\">ə</span>\n\n![mouth](/images/mouth.svg)\n\nabout <span class=\"pho alt\">əˈbaʊt</span><span class=\"speak-word-inline\" data-audio-us-male=\"/audios/about-us.mp3\"></span>",
	), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "book/chapter1.md"), []byte("# 第一章 起点\n内容"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "1000-hours/public/images/mouth.svg"), []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(repoRoot, "1000-hours/public/audios/about-us.mp3"), []byte("ID3-ABOUT-MP3"), 0o644))

	db, err := database.Open(cfg.Database)
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())

	a := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)), app.WithEnglish1000hLLM(stub1000hLLM{}))
	require.NoError(t, a.Bootstrap(context.Background()))
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(func() { srv.Close(); _ = database.Close(db) })

	h := &harness{t: t, srv: srv, db: db}

	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "mom_e1000", "password": "mom-pass-123"}).Status)
	mom := h.login("mom_e1000", "mom-pass-123")
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "aunt_e1000", "password": "aunt-pass-123"}).Status)
	aunt := h.login("aunt_e1000", "aunt-pass-123")

	r := h.do("POST", "/family/children", mom, map[string]any{
		"username": "kid_e1000", "display_name": "朵朵", "relation_label": "妈妈",
		"age": 12, "learner_stage": "middle", "grade_or_title": "初一",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	kidID := decode[idOnly](t, r).ID

	r = h.do("POST", "/family/shares", mom, map[string]any{
		"target_user_id": kidID, "permission": "viewer", "default_relation_label": "阿姨",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	shareTok := decode[struct {
		Token string `json:"token"`
	}](t, r).Token
	require.Equal(t, http.StatusOK, h.do("POST", "/family/shares/accept", aunt, map[string]any{"token": shareTok, "relation_label": "阿姨"}).Status)

	// 1. Overview & Lesson detail + viewer read access
	r = h.doActAs("GET", "/language/1000h/overview", aunt, kidID, nil)
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	ov := decode[struct {
		Installed bool `json:"installed"`
		Summary   struct {
			TotalLessons int `json:"total_lessons"`
		} `json:"summary"`
	}](t, r)
	assert.True(t, ov.Installed)
	assert.Equal(t, 2, ov.Summary.TotalLessons)

	r = h.doActAs("GET", "/language/1000h/lesson?path="+url.QueryEscape(lessonPath), aunt, kidID, nil)
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	ld := decode[struct {
		Title           string `json:"title"`
		ContentMarkdown string `json:"content_markdown"`
	}](t, r)
	assert.Equal(t, "3.1.1. ə", ld.Title)
	assert.Contains(t, ld.ContentMarkdown, "alcor-audio://1000-hours/public/audios/about-us.mp3")

	// 2. Range streaming for MP3 asset (even in viewer perspective)
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/language/1000h/asset?path="+url.QueryEscape("1000-hours/public/audios/about-us.mp3"), nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+aunt)
	req.Header.Set("X-Act-As-User", fmt.Sprintf("%d", kidID))
	req.Header.Set("Range", "bytes=0-2")
	assetRes, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer assetRes.Body.Close()
	assert.Equal(t, http.StatusPartialContent, assetRes.StatusCode)
	assert.Equal(t, "audio/mpeg", assetRes.Header.Get("Content-Type"))
	chunk, _ := io.ReadAll(assetRes.Body)
	assert.Equal(t, "ID3", string(chunk))

	// Viewer cannot mutate progress, rewrite, or add vocab
	assert.Equal(t, http.StatusForbidden, h.doActAs("PUT", "/language/1000h/lesson-progress", aunt, kidID, map[string]any{"lesson_path": lessonPath, "add_minutes": 10}).Status)
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/language/1000h/drills/rewrite", aunt, kidID, map[string]any{"chinese_draft": "今天天气真好，我想出去散步。"}).Status)
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/language/1000h/vocab/quick-add", aunt, kidID, map[string]any{"term": "go over", "meaning": "梳理"}).Status)

	// 3. Guardian writes lesson progress, rewrites with AI, creates & checks in drill
	r = h.doActAs("PUT", "/language/1000h/lesson-progress", mom, kidID, map[string]any{
		"lesson_path": lessonPath, "completed": true, "add_minutes": 20, "log_to_learning": true,
	})
	require.Equal(t, http.StatusOK, r.Status, r.Error)

	r = h.doActAs("POST", "/language/1000h/drills/rewrite", mom, kidID, map[string]any{
		"chinese_draft": "我们今天早上梳理了迭代任务。",
	})
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	rw := decode[struct {
		SpokenEnglish string `json:"spoken_english"`
		KeyPhrases    []struct {
			Term     string `json:"term"`
			Meaning  string `json:"meaning"`
			Phonetic string `json:"phonetic"`
		} `json:"key_phrases"`
	}](t, r)
	require.NotEmpty(t, rw.SpokenEnglish)
	require.Len(t, rw.KeyPhrases, 1)

	r = h.doActAs("POST", "/language/1000h/drills", mom, kidID, map[string]any{
		"title": "晨会跟读", "chinese_draft": "我们今天早上梳理了迭代任务。", "spoken_english": rw.SpokenEnglish,
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	drillID := decode[idOnly](t, r).ID

	r = h.doActAs("POST", fmt.Sprintf("/language/1000h/drills/%d/checkin", drillID), mom, kidID, map[string]any{
		"duration_minutes": 40, "shadow_count": 6, "mark_completed": true,
	})
	require.Equal(t, http.StatusOK, r.Status, r.Error)

	// 4. Quick add phrase to kid's English vocabulary (auto-initializes en profile)
	r = h.doActAs("POST", "/language/1000h/vocab/quick-add", mom, kidID, map[string]any{
		"term": rw.KeyPhrases[0].Term, "meaning": rw.KeyPhrases[0].Meaning, "phonetic": rw.KeyPhrases[0].Phonetic,
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)

	vocabList := decode[struct {
		Items []struct {
			Term string   `json:"term"`
			Tags []string `json:"tags"`
		} `json:"items"`
	}](t, h.doActAs("GET", "/language/vocab?language_code=en&tag=1000小时", mom, kidID, nil))
	require.Len(t, vocabList.Items, 1)
	assert.Equal(t, "go over", vocabList.Items[0].Term)

	// 5. Verify learning logs accumulated (1 reading + 1 practice = 2 logs)
	logsRes := decode[struct {
		Total int `json:"total"`
	}](t, h.doActAs("GET", "/learning/logs", mom, kidID, nil))
	assert.Equal(t, 2, logsRes.Total)
}
