package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/app"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
)

// harness is a full in-process server on an in-memory SQLite database.
type harness struct {
	t   *testing.T
	srv *httptest.Server
	db  *gorm.DB
}

func newHarness(t *testing.T) *harness {
	return newConfiguredHarness(t, nil)
}

func newConfiguredHarness(t *testing.T, configure func(*config.Config)) *harness {
	t.Helper()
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
	if configure != nil {
		configure(cfg)
	}

	db, err := database.Open(cfg.Database)
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	a := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, a.Bootstrap(context.Background()))
	srv := httptest.NewServer(a.Handler())
	t.Cleanup(func() { srv.Close(); _ = database.Close(db) })
	return &harness{t: t, srv: srv, db: db}
}

type resp struct {
	Status int
	Data   json.RawMessage `json:"data"`
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (h *harness) do(method, path, token string, body any) resp {
	return h.doActAs(method, path, token, 0, body)
}

func (h *harness) doActAs(method, path, token string, actAsUserID uint64, body any) resp {
	h.t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(h.t, err)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, h.srv.URL+"/api/v1"+path, rd)
	require.NoError(h.t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if actAsUserID != 0 {
		req.Header.Set("X-Act-As-User", fmt.Sprintf("%d", actAsUserID))
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(h.t, err)
	defer res.Body.Close()
	var out resp
	raw, _ := io.ReadAll(res.Body)
	if len(raw) > 0 {
		require.NoError(h.t, json.Unmarshal(raw, &out), string(raw))
	}
	out.Status = res.StatusCode
	return out
}

func decode[T any](t *testing.T, r resp) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(r.Data, &v), string(r.Data))
	return v
}

type idOnly struct {
	ID uint64 `json:"id"`
}

func (h *harness) login(user, pass string) string {
	r := h.do("POST", "/auth/login", "", map[string]string{"username": user, "password": pass})
	require.Equal(h.t, http.StatusOK, r.Status, r.Error)
	return decode[struct {
		AccessToken string `json:"access_token"`
	}](h.t, r).AccessToken
}

func TestAuthAndRBAC(t *testing.T) {
	h := newHarness(t)

	assert.Equal(t, http.StatusUnauthorized, h.do("GET", "/auth/me", "", nil).Status)
	r := h.do("POST", "/auth/login", "", map[string]string{"username": "admin", "password": "wrong-pass"})
	assert.Equal(t, http.StatusUnauthorized, r.Status)

	admin := h.login("admin", "admin-pass-123")
	me := decode[struct{ Role string }](t, h.do("GET", "/auth/me", admin, nil))
	assert.Equal(t, "admin", me.Role)

	r = h.do("POST", "/auth/register", "", map[string]string{"username": "bob", "password": "bob-pass-123"})
	require.Equal(t, http.StatusCreated, r.Status)
	bob := h.login("bob", "bob-pass-123")
	assert.Equal(t, http.StatusForbidden, h.do("GET", "/admin/users", bob, nil).Status)

	r = h.do("POST", "/auth/register", "", map[string]string{"username": "bob", "password": "bob-pass-123"})
	assert.Equal(t, http.StatusConflict, r.Status)

	r = h.do("POST", "/auth/register", "", map[string]string{"username": "x"})
	assert.Equal(t, http.StatusUnprocessableEntity, r.Status)
	assert.Equal(t, "validation_failed", r.Error.Code)

	// Disabling bob revokes his existing token immediately.
	users := decode[struct {
		Items []struct {
			ID       uint64
			Username string
		}
	}](t, h.do("GET", "/admin/users", admin, nil))
	var bobID uint64
	for _, u := range users.Items {
		if u.Username == "bob" {
			bobID = u.ID
		}
	}
	require.NotZero(t, bobID)
	r = h.do("PUT", fmt.Sprintf("/admin/users/%d", bobID), admin, map[string]string{"status": "disabled"})
	require.Equal(t, http.StatusOK, r.Status)
	assert.Equal(t, http.StatusForbidden, h.do("GET", "/auth/me", bob, nil).Status)

	// The last admin cannot be demoted.
	adminID := decode[idOnly](t, h.do("GET", "/auth/me", admin, nil)).ID
	r = h.do("PUT", fmt.Sprintf("/admin/users/%d", adminID), admin, map[string]string{"role": "learner"})
	assert.Equal(t, http.StatusConflict, r.Status)
}

func TestLearningFlow(t *testing.T) {
	h := newHarness(t)
	admin := h.login("admin", "admin-pass-123")

	d := decode[idOnly](t, h.do("POST", "/admin/knowledge/domains", admin, map[string]any{"name": "Go", "color": "#00ADD8"}))
	mk := func(name string, parent *uint64) uint64 {
		r := h.do("POST", "/admin/knowledge/points", admin, map[string]any{
			"domain_id": d.ID, "name": name, "parent_id": parent, "tags": []string{"go", "core"}})
		require.Equal(t, http.StatusCreated, r.Status, r.Error)
		return decode[idOnly](t, r).ID
	}
	a := mk("基础", nil)
	b := mk("并发", &a)
	c := mk("Context", &b)

	// Prerequisite DAG with cycle protection.
	for _, e := range [][2]uint64{{a, b}, {b, c}} {
		r := h.do("POST", "/admin/knowledge/relations", admin, map[string]any{"source_id": e[0], "target_id": e[1], "type": "prerequisite"})
		require.Equal(t, http.StatusCreated, r.Status, r.Error)
	}
	r := h.do("POST", "/admin/knowledge/relations", admin, map[string]any{"source_id": c, "target_id": a, "type": "prerequisite"})
	assert.Equal(t, http.StatusUnprocessableEntity, r.Status)

	// Domain with points cannot be deleted.
	assert.Equal(t, http.StatusConflict, h.do("DELETE", fmt.Sprintf("/admin/knowledge/domains/%d", d.ID), admin, nil).Status)

	// Tag filter matches whole tags only.
	pts := decode[struct{ Total int }](t, h.do("GET", "/knowledge/points?tag=core", admin, nil))
	assert.Equal(t, 3, pts.Total)
	pts = decode[struct{ Total int }](t, h.do("GET", "/knowledge/points?tag=cor", admin, nil))
	assert.Equal(t, 0, pts.Total)

	// Learning log referencing points.
	yesterday := time.Now().Add(-24 * time.Hour)
	r = h.do("POST", "/learning/logs", admin, map[string]any{
		"title": "读 Go 并发", "type": "reading", "duration_minutes": 45, "studied_at": yesterday, "point_ids": []uint64{b, c, b}})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	log := decode[struct {
		PointIDs []uint64 `json:"point_ids"`
	}](t, r)
	assert.ElementsMatch(t, []uint64{b, c}, log.PointIDs)

	r = h.do("POST", "/learning/logs", admin, map[string]any{"title": "x", "type": "reading", "point_ids": []uint64{9999}})
	assert.Equal(t, http.StatusNotFound, r.Status)

	day := yesterday.Format(time.DateOnly)
	logs := decode[struct{ Total int }](t, h.do("GET", "/learning/logs?from="+day+"&to="+day, admin, nil))
	assert.Equal(t, 1, logs.Total)

	// Assessment → mastery → graph overlay → dashboard.
	r = h.do("POST", "/mastery/assessments", admin, map[string]any{"point_id": b, "source": "quiz", "score": 85})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	m := decode[struct {
		Level int     `json:"level"`
		Score float64 `json:"score"`
	}](t, r)
	assert.Equal(t, 4, m.Level)
	assert.Equal(t, 85.0, m.Score)

	r = h.do("POST", "/mastery/assessments", admin, map[string]any{"point_id": b, "source": "quiz", "score": 0})
	require.Equal(t, http.StatusCreated, r.Status, "score 0 is valid")

	g := decode[struct {
		Nodes []struct {
			ID      uint64   `json:"id"`
			Mastery *float64 `json:"mastery"`
		} `json:"nodes"`
		Links []struct{ Type string } `json:"links"`
	}](t, h.do("GET", "/knowledge/graph", admin, nil))
	assert.Len(t, g.Nodes, 3)
	assert.Len(t, g.Links, 4, "2 contains + 2 prerequisite")
	for _, n := range g.Nodes {
		assert.Equal(t, n.ID == b, n.Mastery != nil)
	}

	ov := decode[struct {
		TotalPoints   int `json:"total_points"`
		TrackedPoints int `json:"tracked_points"`
		Learning      struct {
			TotalMinutes int `json:"total_minutes"`
		} `json:"learning"`
	}](t, h.do("GET", "/dashboard/overview", admin, nil))
	assert.Equal(t, 3, ov.TotalPoints)
	assert.Equal(t, 1, ov.TrackedPoints)
	assert.Equal(t, 45, ov.Learning.TotalMinutes)

	stats := decode[struct{ Points, Assessments int }](t, h.do("GET", "/admin/stats", admin, nil))
	assert.Equal(t, 3, stats.Points)
	assert.Equal(t, 2, stats.Assessments)

	// Deleting a point cascades to relations, mastery and log links.
	require.Equal(t, http.StatusNoContent, h.do("DELETE", fmt.Sprintf("/admin/knowledge/points/%d", b), admin, nil).Status)
	rels := decode[[]idOnly](t, h.do("GET", "/knowledge/relations", admin, nil))
	assert.Empty(t, rels)
	ms := decode[[]idOnly](t, h.do("GET", "/mastery", admin, nil))
	assert.Empty(t, ms)
}

func TestPluginsAndContentAPI(t *testing.T) {
	h := newHarness(t)
	admin := h.login("admin", "admin-pass-123")
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "learner", "password": "learner-pass-123"}).Status)
	learner := h.login("learner", "learner-pass-123")
	assert.Equal(t, http.StatusForbidden, h.do("GET", "/admin/plugins", learner, nil).Status)
	assert.Equal(t, http.StatusOK, h.do("GET", "/admin/plugins", admin, nil).Status)

	channelResponse := h.do("POST", "/admin/content/channels", admin, map[string]any{
		"name": "Latest papers", "slug": "latest-papers", "topic": "algorithm", "plugin_id": "builtin.arxiv",
		"schedule_minutes": 60, "enabled": true, "config": map[string]any{"categories": []string{"cs.LG"}, "max_results": 10},
	})
	require.Equal(t, http.StatusCreated, channelResponse.Status, channelResponse.Error)
	channel := decode[idOnly](t, channelResponse)
	assert.Equal(t, http.StatusOK, h.do("GET", "/content/channels", learner, nil).Status)
	assert.Equal(t, http.StatusForbidden, h.do("GET", "/admin/content/channels", learner, nil).Status)

	now := time.Now().UTC()
	require.NoError(t, h.db.Table("content_items").Create(map[string]any{
		"channel_id": channel.ID, "external_id": "fixture-paper", "content_hash": "hash", "title": "Fixture paper", "summary": "Useful abstract",
		"url": "https://example.com/paper", "content_type": "paper", "language": "en", "authors_json": `["Alice"]`, "tags_json": `["cs.LG"]`,
		"published_at": now, "fetched_at": now, "created_at": now, "updated_at": now,
	}).Error)
	items := decode[struct {
		Items []idOnly
		Total int64
	}](t, h.do("GET", "/content/items?topic=algorithm", learner, nil))
	require.EqualValues(t, 1, items.Total)
	require.Len(t, items.Items, 1)
	createdLog := h.do("POST", fmt.Sprintf("/content/items/%d/create-log", items.Items[0].ID), learner, map[string]any{"duration_minutes": 15, "point_ids": []uint64{}})
	require.Equal(t, http.StatusCreated, createdLog.Status, createdLog.Error)
	logs := decode[struct{ Total int64 }](t, h.do("GET", "/learning/logs", learner, nil))
	assert.EqualValues(t, 1, logs.Total)

	syncResponse := h.do("POST", fmt.Sprintf("/admin/content/channels/%d/sync", channel.ID), admin, nil)
	assert.Equal(t, http.StatusAccepted, syncResponse.Status)
	require.Eventually(t, func() bool {
		runs := decode[[]struct{ Status string }](t, h.do("GET", fmt.Sprintf("/admin/content/sync-runs?channel_id=%d", channel.ID), admin, nil))
		return len(runs) > 0 && runs[0].Status != "running"
	}, 2*time.Second, 25*time.Millisecond)
}

func TestLogsAreOwnerScoped(t *testing.T) {
	h := newHarness(t)
	admin := h.login("admin", "admin-pass-123")
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{"username": "eve", "password": "eve-pass-123"}).Status)
	eve := h.login("eve", "eve-pass-123")

	id := decode[idOnly](t, h.do("POST", "/learning/logs", admin, map[string]any{"title": "mine", "type": "other"})).ID
	assert.Equal(t, http.StatusNotFound, h.do("GET", fmt.Sprintf("/learning/logs/%d", id), eve, nil).Status)
	assert.Equal(t, http.StatusNotFound, h.do("DELETE", fmt.Sprintf("/learning/logs/%d", id), eve, nil).Status)
	all := decode[struct{ Total int }](t, h.do("GET", "/admin/learning/logs", admin, nil))
	assert.Equal(t, 1, all.Total)
}

func TestFamilySharingPerspectiveAndCustomSubjectsAPI(t *testing.T) {
	h := newHarness(t)

	// 1. Register parent and grandma accounts.
	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{
		"username": "mom_chen", "password": "mom-pass-123", "display_name": "陈妈妈",
	}).Status)
	mom := h.login("mom_chen", "mom-pass-123")

	require.Equal(t, http.StatusCreated, h.do("POST", "/auth/register", "", map[string]string{
		"username": "grandpa_chen", "password": "grandpa-pass-123", "display_name": "陈爷爷",
	}).Status)
	grandpa := h.login("grandpa_chen", "grandpa-pass-123")

	// 2. Mom updates her own adult profile and applies adult_career template.
	r := h.do("PUT", "/auth/profile", mom, map[string]any{
		"age": 34, "learner_stage": "adult", "grade_or_title": "数据工程师",
		"learning_goal": "提升工作工程架构与专业英语", "focus_topics": []string{"algorithm", "english"},
	})
	require.Equal(t, http.StatusOK, r.Status, r.Error)

	r = h.do("POST", "/knowledge/templates/apply", mom, map[string]any{"template": "adult_career"})
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	momDomains := decode[[]struct{ Name string }](t, r)
	assert.Len(t, momDomains, 3)

	// 3. Mom creates child account (Xiaobao, 8 years old, primary school).
	r = h.do("POST", "/family/children", mom, map[string]any{
		"username": "xiaobao", "display_name": "小宝", "relation_label": "妈妈",
		"age": 8, "learner_stage": "primary", "grade_or_title": "小学二年级",
		"learning_goal": "快乐学习英语、数学和语文", "focus_topics": []string{"english", "math", "chinese"},
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	child := decode[struct {
		ID          uint64 `json:"id"`
		DisplayName string `json:"display_name"`
		Age         int    `json:"age"`
	}](t, r)
	assert.Equal(t, 8, child.Age)

	// 4. Mom switches into child perspective (X-Act-As-User) and initializes child_k12 subjects + custom subject.
	meAsChild := decode[struct {
		ID          uint64 `json:"id"`
		DisplayName string `json:"display_name"`
	}](t, h.doActAs("GET", "/auth/me", mom, child.ID, nil))
	assert.Equal(t, child.ID, meAsChild.ID)
	assert.Equal(t, "小宝", meAsChild.DisplayName)

	r = h.doActAs("POST", "/knowledge/templates/apply", mom, child.ID, map[string]any{"template": "child_k12"})
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	childDomains := decode[[]struct {
		ID   uint64 `json:"id"`
		Name string `json:"name"`
	}](t, r)
	assert.Len(t, childDomains, 3, "child has 英语/数学/语文 without mom's adult domains")

	// Mom creates a learning log for child in child perspective.
	r = h.doActAs("POST", "/learning/logs", mom, child.ID, map[string]any{
		"title": "英语绘本跟读 20 分钟", "type": "reading", "duration_minutes": 20,
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)

	// Mom's own logs remain 0, child's logs are 1.
	momLogs := decode[struct{ Total int }](t, h.do("GET", "/learning/logs", mom, nil))
	assert.Equal(t, 0, momLogs.Total)
	childLogs := decode[struct{ Total int }](t, h.doActAs("GET", "/learning/logs", mom, child.ID, nil))
	assert.Equal(t, 1, childLogs.Total)

	// 5. Grandpa cannot access child perspective before authorization.
	assert.Equal(t, http.StatusForbidden, h.doActAs("GET", "/dashboard/overview", grandpa, child.ID, nil).Status)

	// Mom generates a read-only viewer share link for child.
	r = h.do("POST", "/family/shares", mom, map[string]any{
		"target_user_id": child.ID, "permission": "viewer", "default_relation_label": "爷爷",
	})
	require.Equal(t, http.StatusCreated, r.Status, r.Error)
	share := decode[struct {
		ID    uint64 `json:"id"`
		Token string `json:"token"`
	}](t, r)

	// Grandpa previews and accepts the share link.
	preview := h.do("GET", "/family/shares/preview/"+share.Token, grandpa, nil)
	require.Equal(t, http.StatusOK, preview.Status)
	accept := h.do("POST", "/family/shares/accept", grandpa, map[string]any{
		"token": share.Token, "relation_label": "爷爷",
	})
	require.Equal(t, http.StatusOK, accept.Status, accept.Error)

	// Grandpa can now view child's overview, graph, and learning logs in child perspective.
	assert.Equal(t, http.StatusOK, h.doActAs("GET", "/dashboard/overview", grandpa, child.ID, nil).Status)
	assert.Equal(t, http.StatusOK, h.doActAs("GET", "/knowledge/graph", grandpa, child.ID, nil).Status)
	gChildLogs := decode[struct{ Total int }](t, h.doActAs("GET", "/learning/logs", grandpa, child.ID, nil))
	assert.Equal(t, 1, gChildLogs.Total)

	// Grandpa (viewer) is forbidden from writing learning logs or modifying child profile.
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/learning/logs", grandpa, child.ID, map[string]any{
		"title": "越权写入", "type": "other",
	}).Status)
	assert.Equal(t, http.StatusForbidden, h.doActAs("PUT", "/auth/profile", grandpa, child.ID, map[string]any{
		"display_name": "被篡改",
	}).Status)

	// 6. Language learning (English & Russian) with family perspective isolation.
	r = h.do("POST", "/language/templates/apply", mom, map[string]any{"template": "en_adult"})
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	r = h.do("POST", "/language/templates/apply", mom, map[string]any{"template": "ru_foundation"})
	require.Equal(t, http.StatusOK, r.Status, r.Error)

	momLangs := decode[[]struct {
		Profile struct {
			LanguageCode string `json:"language_code"`
		} `json:"profile"`
		Metrics struct {
			EffectiveVocabSize int     `json:"effective_vocab_size"`
			GrammarTotal       int     `json:"grammar_total"`
			AvgGrammarScore    float64 `json:"avg_grammar_score"`
		} `json:"metrics"`
	}](t, h.do("GET", "/language/overview", mom, nil))
	assert.Len(t, momLangs, 2)

	// Child perspective initializes en_kid template
	r = h.doActAs("POST", "/language/templates/apply", mom, child.ID, map[string]any{"template": "en_kid"})
	require.Equal(t, http.StatusOK, r.Status, r.Error)
	childLangs := decode[[]struct {
		Profile struct {
			LanguageCode string `json:"language_code"`
		} `json:"profile"`
	}](t, h.doActAs("GET", "/language/overview", grandpa, child.ID, nil))
	assert.Len(t, childLangs, 1)
	assert.Equal(t, "en", childLangs[0].Profile.LanguageCode)

	// Viewer (grandpa) cannot add vocabulary in child perspective
	assert.Equal(t, http.StatusForbidden, h.doActAs("POST", "/language/vocab", grandpa, child.ID, map[string]any{
		"language_code": "en", "term": "forbidden", "meaning": "禁止",
	}).Status)
}
