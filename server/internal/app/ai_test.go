package app_test

import (
	"encoding/json"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/modules/ai"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestTargetedAIPlanAPI(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		calls++
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		require.NoError(t, json.NewDecoder(request.Body).Decode(&body))
		require.Contains(t, body.Messages[1].Content, "掌握分数")
		require.Contains(t, body.Messages[1].Content, "等分摘要")
		require.NotContains(t, body.Messages[1].Content, "secret-image")
		var payload struct {
			Request ai.GenerateInput `json:"request"`
		}
		require.NoError(t, json.Unmarshal([]byte(body.Messages[1].Content), &payload))
		items := []ai.PlanItem{}
		for day := 1; day <= 7; day++ {
			items = append(items, ai.PlanItem{Title: "学习分数", Day: day, DurationMinutes: 20, PointID: payload.Request.PointIDs[0], Action: "practice"})
		}
		if payload.Request.Focus == "over-budget" {
			items[0].DurationMinutes++
		}
		content, _ := json.Marshal(map[string]any{"title": "分数计划", "content_markdown": "先理解后练习", "plan_items": items})
		_ = json.NewEncoder(writer).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(content)}}}})
	}))
	defer upstream.Close()
	h := newConfiguredHarness(t, func(cfg *config.Config) {
		cfg.Providers = map[string]config.LLMProviderConfig{"fixture": {BaseURL: upstream.URL, Models: []string{"model"}}}
		cfg.LLMDefault = "fixture/model"
	})
	admin := h.login("admin", "admin-pass-123")
	domain := decode[knowledge.DomainDTO](t, h.do("POST", "/knowledge/custom/domains", admin, map[string]any{"name": "计划领域"}))
	point := decode[knowledge.PointDTO](t, h.do("POST", "/knowledge/custom/points", admin, map[string]any{"domain_id": domain.ID, "name": "分数", "summary": "等分摘要", "images": []map[string]string{{"url": "https://example.test/secret-image", "alt": "示意图"}}}))
	input := map[string]any{"kind": "study_plan", "goal": "掌握分数", "days": 7, "daily_minutes": 20, "point_ids": []uint64{point.ID}}
	response := h.do("POST", "/ai/generate", admin, input)
	require.Equal(t, 201, response.Status, response.Error)
	plan := decode[ai.Artifact](t, response)
	path := "/ai/artifacts/" + strconv.FormatUint(plan.ID, 10)
	var dto struct {
		Settings ai.PlanSettings `json:"plan_settings"`
		Items    []ai.PlanItem   `json:"plan_items"`
	}
	require.NoError(t, json.Unmarshal(h.do("GET", path, admin, nil).Data, &dto))
	require.Equal(t, "掌握分数", dto.Settings.Goal)
	require.Equal(t, 20, dto.Settings.DailyMinutes)
	require.Equal(t, point.ID, dto.Items[0].PointID)
	for range 2 {
		require.Equal(t, 200, h.do("PUT", path+"/plan-items", admin, map[string]any{"index": 0, "done": true, "record_learning": true}).Status)
	}
	logs := h.do("GET", "/learning/logs", admin, nil)
	require.Equal(t, 200, logs.Status, logs.Error)
	require.Contains(t, string(logs.Data), `"point_ids":[`+strconv.FormatUint(point.ID, 10)+`]`)
	input["focus"] = "over-budget"
	require.Equal(t, 500, h.do("POST", "/ai/generate", admin, input).Status)
	require.Equal(t, 201, h.do("POST", "/auth/register", "", map[string]string{"username": "plan-outsider", "password": "viewer-pass-123"}).Status)
	outsider := h.login("plan-outsider", "viewer-pass-123")
	require.Equal(t, 404, h.do("POST", "/ai/generate", outsider, input).Status)
	require.Equal(t, 2, calls, "inaccessible target must not be sent to the model")
	require.NoError(t, h.db.Table("knowledge_domains").Where("id = ?", domain.ID).Update("owner_user_id", uint64(99999)).Error)
	require.Equal(t, 200, h.do("GET", path, admin, nil).Status)
	require.Equal(t, 200, h.do("PUT", path+"/plan-items", admin, map[string]any{"index": 1, "done": true, "record_learning": true}).Status)
	var links int64
	require.NoError(t, h.db.Table("learning_log_points").Count(&links).Error)
	require.EqualValues(t, 1, links)
}

func TestAIFamilyPerspectiveAndPlanActions(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		require.NoError(t, json.NewDecoder(request.Body).Decode(&body))
		if strings.Contains(body.Messages[1].Content, "adult-case") {
			require.Contains(t, body.Messages[1].Content, "adult")
			require.Contains(t, body.Messages[1].Content, "架构设计")
			require.Contains(t, body.Messages[1].Content, "effective_vocab_size")
			require.Contains(t, body.Messages[1].Content, `"language_code":"ru"`)
		} else {
			require.Contains(t, body.Messages[1].Content, "小宝")
			require.Contains(t, body.Messages[1].Content, "primary")
		}
		require.NotContains(t, body.Messages[1].Content, "password")
		items := []ai.PlanItem{}
		for day := 1; day <= 7; day++ {
			items = append(items, ai.PlanItem{Title: "英语小游戏", Day: day, DurationMinutes: 15})
		}
		content, _ := json.Marshal(map[string]any{"title": "小宝周计划", "content_markdown": "短时练习", "plan_items": items})
		require.NoError(t, json.NewEncoder(writer).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(content)}}}}))
	}))
	defer upstream.Close()
	h := newConfiguredHarness(t, func(cfg *config.Config) {
		cfg.Providers = map[string]config.LLMProviderConfig{"fixture": {BaseURL: upstream.URL, APIKey: "private-fixture", Models: []string{"model"}}}
		cfg.LLMDefault = "fixture/model"
	})
	require.Equal(t, 401, h.do("GET", "/ai/models", "", nil).Status)
	admin := h.login("admin", "admin-pass-123")
	models := h.do("GET", "/ai/models", admin, nil)
	require.Equal(t, 200, models.Status)
	require.Contains(t, string(models.Data), "fixture/model")
	require.NotContains(t, string(models.Data), "private-fixture")
	require.NotContains(t, string(models.Data), upstream.URL)
	childResponse := h.do("POST", "/family/children", admin, map[string]any{"username": "ai-child", "display_name": "小宝", "age": 9, "learner_stage": "primary", "learning_goal": "阅读"})
	require.Equal(t, 201, childResponse.Status, childResponse.Error)
	child := decode[idOnly](t, childResponse)
	preview := h.doActAs("GET", "/ai/context-preview", admin, child.ID, nil)
	require.Equal(t, 200, preview.Status, preview.Error)
	require.Contains(t, string(preview.Data), "小宝")
	require.NotContains(t, string(preview.Data), "email")
	generated := h.doActAs("POST", "/ai/generate", admin, child.ID, map[string]any{"kind": "study_plan", "days": 7})
	require.Equal(t, 201, generated.Status, generated.Error)
	artifact := decode[ai.Artifact](t, generated)
	ownList := h.do("GET", "/ai/artifacts", admin, nil)
	require.Equal(t, 200, ownList.Status)
	require.Contains(t, string(ownList.Data), `"total":0`)
	path := "/ai/artifacts/" + strconv.FormatUint(artifact.ID, 10)
	require.Equal(t, 201, h.do("POST", "/auth/register", "", map[string]string{"username": "ai-viewer", "password": "viewer-pass-123"}).Status)
	viewer := h.login("ai-viewer", "viewer-pass-123")
	shareResponse := h.do("POST", "/family/shares", admin, map[string]any{"target_user_id": child.ID, "permission": "viewer"})
	require.Equal(t, 201, shareResponse.Status, shareResponse.Error)
	share := decode[struct {
		Token string `json:"token"`
	}](t, shareResponse)
	require.Equal(t, 200, h.do("POST", "/family/shares/accept", viewer, map[string]string{"token": share.Token}).Status)
	require.Equal(t, 200, h.doActAs("GET", path, viewer, child.ID, nil).Status)
	require.Equal(t, 403, h.doActAs("POST", "/ai/generate", viewer, child.ID, map[string]any{"kind": "personal_report"}).Status)
	require.Equal(t, 403, h.doActAs("DELETE", path, viewer, child.ID, nil).Status)
	require.Equal(t, 403, h.doActAs("PUT", path+"/plan-items", viewer, child.ID, map[string]any{"index": 0, "done": true}).Status)
	require.Equal(t, 404, h.do("GET", path, admin, nil).Status)
	for range 2 {
		result := h.doActAs("PUT", path+"/plan-items", admin, child.ID, map[string]any{"index": 0, "done": true, "record_learning": true})
		require.Equal(t, 200, result.Status, result.Error)
	}
	var count int64
	require.NoError(t, h.db.Table("learning_logs").Where("user_id = ?", child.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.Equal(t, 422, h.doActAs("PUT", path+"/plan-items", admin, child.ID, map[string]any{"index": 0}).Status)
	require.Equal(t, 204, h.doActAs("DELETE", path, admin, child.ID, nil).Status)
	require.Equal(t, 404, h.doActAs("GET", path, admin, child.ID, nil).Status)
	require.Equal(t, 200, h.do("PUT", "/auth/profile", admin, map[string]any{"learner_stage": "adult", "learning_goal": "架构设计"}).Status)
	for _, template := range []string{"en_adult", "ru_foundation"} {
		require.Equal(t, 200, h.do("POST", "/language/templates/apply", admin, map[string]string{"template": template}).Status)
	}
	adult := h.do("POST", "/ai/generate", admin, map[string]any{"kind": "personal_report", "focus": "adult-case"})
	require.Equal(t, 201, adult.Status, adult.Error)
}
