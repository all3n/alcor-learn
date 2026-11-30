package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type testContext struct{}

func (testContext) Preview(_ context.Context, userID uint64) (any, error) {
	return map[string]any{"user_id": userID, "age": 9, "learner_stage": "primary", "learning_goal": "英语阅读"}, nil
}

type testLogs struct{ count int }

func (logs *testLogs) CreatePlanLog(context.Context, uint64, PlanItem) (uint64, error) {
	logs.count++
	return uint64(logs.count), nil
}

func TestGenerationLifecycleAndFailureIsolation(t *testing.T) {
	mode := "ok"
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, "/chat/completions", request.URL.Path)
		require.Equal(t, "Bearer fixture-secret", request.Header.Get("Authorization"))
		var input map[string]any
		require.NoError(t, json.NewDecoder(request.Body).Decode(&input))
		payload, _ := json.Marshal(input)
		require.Contains(t, string(payload), "英语阅读")
		require.Contains(t, string(payload), "primary")
		require.Contains(t, string(payload), "fixture-model")
		if mode == "error" {
			writer.WriteHeader(429)
			fmt.Fprint(writer, "fixture-secret")
			return
		}
		if mode == "empty" {
			fmt.Fprint(writer, `{"choices":[]}`)
			return
		}
		content := `{"title":"学习建议","content_markdown":"依据九岁儿童画像制定","plan_items":[]}`
		if mode == "plan" {
			items := []PlanItem{}
			for day := 1; day <= 7; day++ {
				items = append(items, PlanItem{Title: "英语练习", Day: day, DurationMinutes: 20, Done: true, LearningLogID: 999})
			}
			encoded, _ := json.Marshal(items)
			content = `{"title":"周计划","content_markdown":"每天练习","plan_items":` + string(encoded) + `}`
		}
		if mode == "invalid" {
			content = "not JSON"
		}
		require.NoError(t, json.NewEncoder(writer).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}, "finish_reason": "stop"}}}))
	}))
	defer upstream.Close()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	require.NoError(t, migration.New(db).Up())
	cfg := &config.Config{Providers: map[string]config.LLMProviderConfig{"fixture": {BaseURL: upstream.URL, APIKey: "fixture-secret", Models: []string{"fixture-model"}}}, LLMDefault: "fixture/fixture-model", LLMTimeout: time.Second}
	logs := &testLogs{}
	svc := NewService(NewRepository(db), database.NewTransactor(db), cfg, testContext{}, logs, Client{})
	ctx := context.Background()
	for _, kind := range []string{"personal_report", "language_coach", "custom_analysis"} {
		report, err := svc.Generate(ctx, 42, GenerateInput{Kind: kind})
		require.NoError(t, err)
		require.Equal(t, "fixture/fixture-model", report.ModelFullName)
		require.Contains(t, report.ProfileSnapshotJSON, "英语阅读")
		_, err = svc.Get(ctx, 43, report.ID)
		require.Error(t, err)
	}
	_, err = svc.Generate(ctx, 42, GenerateInput{Kind: "study_plan", Days: 7})
	require.Error(t, err)
	mode = "plan"
	plan, err := svc.Generate(ctx, 42, GenerateInput{Kind: "study_plan", Days: 7})
	require.NoError(t, err)
	for range 2 {
		plan, err = svc.UpdateItem(ctx, 42, plan.ID, 0, true, true)
		require.NoError(t, err)
	}
	require.Equal(t, 1, logs.count)
	var items []PlanItem
	require.NoError(t, json.Unmarshal([]byte(plan.PlanItemsJSON), &items))
	require.True(t, items[0].Done)
	require.Equal(t, uint64(1), items[0].LearningLogID)
	require.False(t, items[1].Done)
	require.Zero(t, items[1].LearningLogID)
	_, err = svc.UpdateItem(ctx, 43, plan.ID, 0, true, false)
	require.Error(t, err)
	_, err = svc.UpdateItem(ctx, 42, plan.ID, 100, true, false)
	require.Error(t, err)
	for _, failure := range []string{"error", "empty", "invalid"} {
		mode = failure
		_, err = svc.Generate(ctx, 42, GenerateInput{Kind: "personal_report"})
		require.Error(t, err)
		require.False(t, strings.Contains(err.Error(), "fixture-secret"))
	}
	_, total, err := svc.List(ctx, 42, "", httpx.PageQuery{})
	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Error(t, svc.Delete(ctx, 43, plan.ID))
	require.NoError(t, svc.Delete(ctx, 42, plan.ID))
	_, err = svc.Generate(ctx, 42, GenerateInput{Kind: "personal_report", Model: "other/model"})
	require.Error(t, err)
}

func TestClientCancellationAndResponseLimits(t *testing.T) {
	for _, mode := range []string{"cancel", "oversize", "truncated"} {
		t.Run(mode, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				_, _ = io.Copy(io.Discard, request.Body)
				switch mode {
				case "cancel":
					select {
					case <-request.Context().Done():
					case <-time.After(time.Second):
					}
				case "oversize":
					_, _ = writer.Write([]byte(strings.Repeat("x", 2*1024*1024+1)))
				case "truncated":
					_, _ = writer.Write([]byte(`{"choices":[{"message":{"content":"{}"},"finish_reason":"length"}]}`))
				}
			}))
			defer upstream.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			_, err := (Client{}).Generate(ctx, config.LLMProviderConfig{BaseURL: upstream.URL}, "model", map[string]any{}, GenerateInput{})
			require.Error(t, err)
		})
	}
}
