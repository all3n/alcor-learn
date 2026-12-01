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
