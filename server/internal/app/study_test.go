package app_test

import (
	"encoding/json"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/study"
	"github.com/all3n/alcor-learn/server/internal/modules/user"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestStudyPrivateKnowledgeAndFamilyPermissions(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var input struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		require.NoError(t, json.NewDecoder(request.Body).Decode(&input))
		require.Contains(t, input.Messages[1].Content, "私有知识正文")
		require.NotContains(t, input.Messages[1].Content, "secret-image")
		require.NotContains(t, input.Messages[1].Content, "password")
		_ = json.NewEncoder(writer).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": `{"title":"概念解读","content_markdown":"用一个例子解释","diagram":null}`}}}})
	}))
	defer upstream.Close()
	h := newConfiguredHarness(t, func(cfg *config.Config) {
		cfg.Providers = map[string]config.LLMProviderConfig{"fixture": {BaseURL: upstream.URL, Models: []string{"model"}}}
		cfg.LLMDefault = "fixture/model"
	})
	admin := h.login("admin", "admin-pass-123")
	domainResponse := h.do("POST", "/knowledge/custom/domains", admin, map[string]any{"name": "我的领域", "color": "#123456"})
	require.Equal(t, 201, domainResponse.Status, domainResponse.Error)
	domain := decode[knowledge.DomainDTO](t, domainResponse)
	pointResponse := h.do("POST", "/knowledge/custom/points", admin, map[string]any{"domain_id": domain.ID, "name": "私有概念", "content": "私有知识正文", "images": []map[string]string{{"url": "https://example.test/secret-image.png", "alt": "示意图"}}})
	require.Equal(t, 201, pointResponse.Status, pointResponse.Error)
	point := decode[knowledge.PointDTO](t, pointResponse)
	generated := h.do("POST", "/study/lessons", admin, map[string]any{"point_id": point.ID, "mode": "plain"})
	require.Equal(t, 201, generated.Status, generated.Error)
	lesson := decode[study.LessonDTO](t, generated)
	lessonPath := "/study/lessons/" + strconv.FormatUint(lesson.ID, 10)
	require.Equal(t, 201, h.do("POST", "/auth/register", "", map[string]string{"username": "study-viewer", "password": "viewer-pass-123"}).Status)
	viewer := h.login("study-viewer", "viewer-pass-123")
	require.Equal(t, 404, h.do("GET", "/knowledge/points/"+strconv.FormatUint(point.ID, 10), viewer, nil).Status)
	require.Equal(t, 404, h.do("POST", "/study/lessons", viewer, map[string]any{"point_id": point.ID, "mode": "plain"}).Status)
	require.Equal(t, 404, h.do("GET", lessonPath, viewer, nil).Status)
	me := decode[user.DTO](t, h.do("GET", "/auth/me", admin, nil))
	share := decode[struct {
		Token string `json:"token"`
	}](t, h.do("POST", "/family/shares", admin, map[string]any{"target_user_id": me.ID, "permission": "viewer"}))
	require.Equal(t, 200, h.do("POST", "/family/shares/accept", viewer, map[string]string{"token": share.Token}).Status)
	require.Equal(t, 200, h.doActAs("GET", lessonPath, viewer, me.ID, nil).Status)
	require.Equal(t, 403, h.doActAs("POST", "/study/lessons", viewer, me.ID, map[string]any{"point_id": point.ID, "mode": "plain"}).Status)
	invalid := h.do("POST", "/knowledge/custom/points", admin, map[string]any{"domain_id": domain.ID, "name": "危险配图", "images": []map[string]string{{"url": "javascript:alert(1)", "alt": "图片"}}})
	require.Equal(t, 400, invalid.Status, invalid.Error)
}

func TestStudyPracticeFamilyScoringAndIdempotentLearningLog(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		questions := []study.Question{{ID: "q1", Type: "single", Prompt: "二分之一是？", Options: []string{"一半", "三分之一"}, Answer: "0", Explanation: "两等份取一份"}, {ID: "q2", Type: "boolean", Prompt: "分数可以表示部分。", Options: []string{}, Answer: "true", Explanation: "整体与部分"}, {ID: "q3", Type: "short", Prompt: "举例。", Options: []string{}, Answer: "半块蛋糕", Explanation: "均分两份"}}
		content, _ := json.Marshal(map[string]any{"title": "分数练习", "questions": questions})
		_ = json.NewEncoder(writer).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(content)}}}})
	}))
	defer upstream.Close()
	h := newConfiguredHarness(t, func(cfg *config.Config) {
		cfg.Providers = map[string]config.LLMProviderConfig{"fixture": {BaseURL: upstream.URL, Models: []string{"model"}}}
		cfg.LLMDefault = "fixture/model"
	})
	admin := h.login("admin", "admin-pass-123")
	childResponse := h.do("POST", "/family/children", admin, map[string]any{"username": "study-child", "display_name": "学习宝宝", "age": 10, "learner_stage": "primary"})
	require.Equal(t, 201, childResponse.Status, childResponse.Error)
	child := decode[idOnly](t, childResponse)
	domain := decode[knowledge.DomainDTO](t, h.doActAs("POST", "/knowledge/custom/domains", admin, child.ID, map[string]any{"name": "数学学习", "color": "#123456"}))
	point := decode[knowledge.PointDTO](t, h.doActAs("POST", "/knowledge/custom/points", admin, child.ID, map[string]any{"domain_id": domain.ID, "name": "分数", "content": "分数表示整体的一部分"}))
	generated := h.doActAs("POST", "/study/practices", admin, child.ID, map[string]any{"point_id": point.ID, "difficulty": "basic", "count": 3})
	require.Equal(t, 201, generated.Status, generated.Error)
	require.NotContains(t, string(generated.Data), `"answer"`)
	require.NotContains(t, string(generated.Data), `"explanation"`)
	practice := decode[study.PracticeDTO](t, generated)
	path := "/study/practices/" + strconv.FormatUint(practice.ID, 10)
	require.Equal(t, 404, h.do("GET", path, admin, nil).Status)
	input := map[string]any{"idempotency_key": "first-submit-key", "answers": map[string]string{"q1": "1", "q2": "true", "q3": "一块蛋糕平均分两份"}}
	submitted := h.doActAs("POST", path+"/attempts", admin, child.ID, input)
	require.Equal(t, 201, submitted.Status, submitted.Error)
	attempt := decode[study.AttemptDTO](t, submitted)
	require.Equal(t, 1, attempt.Correct)
	require.Equal(t, 2, attempt.ObjectiveCount)
	require.Nil(t, attempt.Results[2].Correct)
	attemptPath := "/study/attempts/" + strconv.FormatUint(attempt.ID, 10)
	require.Equal(t, 200, h.doActAs("PUT", attemptPath+"/self-assessment", admin, child.ID, map[string]any{"assessments": map[string]string{"q3": "review"}}).Status)
	for range 2 {
		require.Equal(t, 201, h.doActAs("POST", path+"/attempts", admin, child.ID, input).Status)
		response := h.doActAs("POST", attemptPath+"/learning-log", admin, child.ID, map[string]any{"duration_minutes": 20})
		require.Equal(t, 200, response.Status, response.Error)
		require.NotZero(t, decode[study.AttemptDTO](t, response).LearningLogID)
	}
	var count int64
	require.NoError(t, h.db.Table("learning_logs").Where("user_id = ?", child.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.NoError(t, h.db.Table("study_attempts").Where("user_id = ?", child.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.NoError(t, h.db.Table("user_masteries").Where("user_id = ?", child.ID).Count(&count).Error)
	require.Zero(t, count)
	require.Equal(t, 201, h.do("POST", "/auth/register", "", map[string]string{"username": "practice-viewer", "password": "viewer-pass-123"}).Status)
	viewer := h.login("practice-viewer", "viewer-pass-123")
	share := decode[struct {
		Token string `json:"token"`
	}](t, h.do("POST", "/family/shares", admin, map[string]any{"target_user_id": child.ID, "permission": "viewer"}))
	require.Equal(t, 200, h.do("POST", "/family/shares/accept", viewer, map[string]string{"token": share.Token}).Status)
	require.Equal(t, 200, h.doActAs("GET", path+"/attempts", viewer, child.ID, nil).Status)
	for _, action := range []struct {
		method, path string
		input        any
	}{{"POST", path + "/attempts", input}, {"PUT", attemptPath + "/self-assessment", map[string]any{"assessments": map[string]string{"q3": "understood"}}}, {"POST", attemptPath + "/learning-log", map[string]any{"duration_minutes": 20}}} {
		require.Equal(t, 403, h.doActAs(action.method, action.path, viewer, child.ID, action.input).Status)
	}
	otherDomainResponse := h.do("POST", "/knowledge/custom/domains", viewer, map[string]any{"name": "其他人的领域", "color": "#345678"})
	require.Equal(t, 201, otherDomainResponse.Status, otherDomainResponse.Error)
	otherDomain := decode[knowledge.DomainDTO](t, otherDomainResponse)
	pointPath := "/admin/knowledge/points/" + strconv.FormatUint(point.ID, 10)
	require.Equal(t, 200, h.do("PUT", pointPath, admin, map[string]any{"domain_id": otherDomain.ID, "name": "分数", "content": "分数表示部分"}).Status)
	require.Equal(t, 404, h.doActAs("GET", path, admin, child.ID, nil).Status)
	list := h.doActAs("GET", "/study/practices", admin, child.ID, nil)
	require.Equal(t, 200, list.Status, list.Error)
	require.Contains(t, string(list.Data), `"total":0`)
	require.Equal(t, 200, h.do("PUT", pointPath, admin, map[string]any{"domain_id": domain.ID, "name": "分数", "content": "分数表示部分"}).Status)
	require.Equal(t, 204, h.doActAs("DELETE", "/knowledge/custom/points/"+strconv.FormatUint(point.ID, 10), admin, child.ID, nil).Status)
	require.Equal(t, 200, h.doActAs("GET", path, admin, child.ID, nil).Status)
	input["idempotency_key"] = "second-submit-key"
	secondResponse := h.doActAs("POST", path+"/attempts", admin, child.ID, input)
	require.Equal(t, 201, secondResponse.Status, secondResponse.Error)
	secondAttempt := decode[study.AttemptDTO](t, secondResponse)
	recordResponse := h.doActAs("POST", "/study/attempts/"+strconv.FormatUint(secondAttempt.ID, 10)+"/learning-log", admin, child.ID, map[string]any{"duration_minutes": 10})
	require.Equal(t, 200, recordResponse.Status, recordResponse.Error)
}
