package study

import (
	"context"
	"encoding/json"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

type fixtureContext struct{}

func (fixtureContext) Build(_ context.Context, userID, pointID uint64) (*Snapshot, error) {
	if pointID != 1 {
		return nil, errs.ErrNotFound
	}
	age := 10
	return &Snapshot{Point: knowledge.PointDTO{ID: 1, Name: "分数", Content: "表示整体的一部分"}, Age: &age, Stage: "primary", Goal: "理解分数"}, nil
}

type fixtureGenerator struct {
	output string
	fail   bool
	wait   bool
	seen   string
}

func (generator *fixtureGenerator) CompleteJSON(ctx context.Context, _ config.LLMProviderConfig, _, _ string, input any) (string, error) {
	encoded, _ := json.Marshal(input)
	generator.seen = string(encoded)
	if generator.wait {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if generator.fail {
		return "", errs.ErrInternal
	}
	return generator.output, nil
}
func testService(t *testing.T) (*Service, *fixtureGenerator) {
	t.Helper()
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	cfg := &config.Config{Providers: map[string]config.LLMProviderConfig{"fixture": {Models: []string{"model"}}}, LLMDefault: "fixture/model", LLMTimeout: time.Second}
	generator := &fixtureGenerator{output: `{"title":"分数入门","content_markdown":"## 切蛋糕\n一半就是二分之一","diagram":{"title":"整体与部分","nodes":[{"id":"a","label":"蛋糕"},{"id":"b","label":"一半"}],"edges":[{"source":"a","target":"b","label":"均分"}]}}`}
	return NewService(NewRepository(db), database.NewTransactor(db), cfg, fixtureContext{}, nil, nil, generator), generator
}
func TestLessonGenerationHistoryAndInvalidOutput(t *testing.T) {
	svc, generator := testService(t)
	ctx := context.Background()
	lesson, err := svc.CreateLesson(ctx, 7, LessonInput{PointID: 1, Mode: "plain"})
	require.NoError(t, err)
	require.Equal(t, "fixture/model", lesson.Model)
	require.Len(t, lesson.Diagram.Nodes, 2)
	require.Contains(t, generator.seen, "表示整体的一部分")
	require.Contains(t, generator.seen, "primary")
	_, err = svc.GetLesson(ctx, 8, lesson.ID)
	require.ErrorIs(t, err, errs.ErrNotFound)
	for _, output := range []string{`not JSON`, `{"title":"坏图","content_markdown":"正文","diagram":{"nodes":[{"id":"a","label":"概念"}],"edges":[{"source":"a","target":"missing"}]}}`, `{"title":"","content_markdown":"正文"}`} {
		generator.output = output
		_, err = svc.CreateLesson(ctx, 7, LessonInput{PointID: 1, Mode: "plain"})
		require.Error(t, err)
	}
	items, total, err := svc.Lessons(ctx, 7, 1, httpx.PageQuery{})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, items, 1)
	_, err = svc.CreateLesson(ctx, 7, LessonInput{PointID: 2, Mode: "plain"})
	require.ErrorIs(t, err, errs.ErrNotFound)
	_, err = svc.CreateLesson(ctx, 7, LessonInput{PointID: 1, Mode: "unknown"})
	require.ErrorIs(t, err, errs.ErrBadRequest)
	_, err = svc.CreateLesson(ctx, 7, LessonInput{PointID: 1, Mode: "plain", Model: "unknown/model"})
	require.ErrorIs(t, err, errs.ErrBadRequest)
	generator.wait = true
	svc.cfg.LLMTimeout = time.Millisecond
	_, err = svc.CreateLesson(ctx, 7, LessonInput{PointID: 1, Mode: "plain"})
	require.ErrorIs(t, err, context.DeadlineExceeded)
	svc.cfg.Providers = nil
	_, err = svc.CreateLesson(ctx, 7, LessonInput{PointID: 1, Mode: "plain"})
	require.ErrorIs(t, err, errs.ErrBadRequest)
}

func TestDiagramWithNoEdgesHasArrayContract(t *testing.T) {
	svc, generator := testService(t)
	generator.output = `{"title":"单概念","content_markdown":"概念解释","diagram":{"title":"概念","nodes":[{"id":"a","label":"知识点"}]}}`
	lesson, err := svc.CreateLesson(context.Background(), 7, LessonInput{PointID: 1, Mode: "plain"})
	require.NoError(t, err)
	require.NotNil(t, lesson.Diagram.Edges)
	encoded, err := json.Marshal(lesson)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"edges":[]`)
}
