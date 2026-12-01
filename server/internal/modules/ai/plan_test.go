package ai

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/migration"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/stretchr/testify/require"
)

func weekItems() []PlanItem {
	items := []PlanItem{}
	for day := 1; day <= 7; day++ {
		items = append(items, PlanItem{Title: "理解分数", Day: day, DurationMinutes: 10, PointID: 1, Action: "explain", Done: true, LearningLogID: 999})
	}
	return items
}

func TestPlanConstraints(t *testing.T) {
	input := GenerateInput{Kind: "study_plan", Days: 7, DailyMinutes: 20, PointIDs: []uint64{1}}
	points := PlanContext{Targets: []PlanPoint{{ID: 1, Name: "分数"}}, Prerequisites: []PlanPoint{{ID: 2, Name: "等分"}}}
	for _, scenario := range []struct {
		name   string
		change func(*GenerateInput, *[]PlanItem)
	}{
		{"daily total", func(_ *GenerateInput, items *[]PlanItem) {
			*items = append(*items, PlanItem{Title: "练习", Day: 1, DurationMinutes: 11, PointID: 1, Action: "practice"})
		}},
		{"outside scope", func(_ *GenerateInput, items *[]PlanItem) { (*items)[0].PointID = 999 }},
		{"missing id", func(_ *GenerateInput, items *[]PlanItem) { (*items)[0].PointID = 0 }},
		{"missing action", func(_ *GenerateInput, items *[]PlanItem) { (*items)[0].Action = "" }},
		{"unknown action", func(_ *GenerateInput, items *[]PlanItem) { (*items)[0].Action = "https://example.test" }},
		{"missing day", func(_ *GenerateInput, items *[]PlanItem) { *items = (*items)[1:] }},
		{"missing target", func(in *GenerateInput, _ *[]PlanItem) { in.PointIDs = []uint64{1, 2} }},
		{"invalid duration", func(_ *GenerateInput, items *[]PlanItem) { (*items)[0].DurationMinutes = -1 }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			copyInput, items := input, weekItems()
			scenario.change(&copyInput, &items)
			require.Error(t, validatePlan(items, copyInput, points))
		})
	}
	items := weekItems()
	require.NoError(t, validatePlan(items, input, points))
	require.False(t, items[0].Done)
	require.Zero(t, items[0].LearningLogID)
	items = weekItems()
	for index := range items {
		items[index].PointID, items[index].Action, items[index].DurationMinutes = 0, "", 480
	}
	require.NoError(t, validatePlan(items, GenerateInput{Kind: "study_plan", Days: 7}, PlanContext{}))
	for _, invalid := range []GenerateInput{{Kind: "study_plan", DailyMinutes: 4}, {Kind: "study_plan", DailyMinutes: 241}, {Kind: "study_plan", PointIDs: []uint64{0}}, {Kind: "study_plan", PointIDs: make([]uint64, 13)}} {
		require.Error(t, normalizePlan(&invalid))
	}
	deduped := GenerateInput{Kind: "study_plan", PointIDs: []uint64{1, 1, 2}}
	require.NoError(t, normalizePlan(&deduped))
	require.Equal(t, []uint64{1, 2}, deduped.PointIDs)
}

type fixturePlans struct{}

func (fixturePlans) ReadPlan(context.Context, uint64, []uint64) (PlanContext, error) {
	return PlanContext{Targets: []PlanPoint{{ID: 1, Name: "分数"}}}, nil
}

type planGenerator struct{ items []PlanItem }

func (generator *planGenerator) Generate(_ context.Context, _ config.LLMProviderConfig, _ string, snapshot any, input GenerateInput) (string, error) {
	encoded, _ := json.Marshal(map[string]any{"title": "分数周计划", "content_markdown": "先理解再巩固", "plan_items": generator.items})
	return string(encoded), nil
}

func TestTargetedPlanPersistenceAndFailureIsolation(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:", LogLevel: "silent"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })
	require.NoError(t, migration.New(db).Up())
	cfg := &config.Config{Providers: map[string]config.LLMProviderConfig{"fixture": {Models: []string{"model"}}}, LLMDefault: "fixture/model"}
	generator := &planGenerator{items: weekItems()}
	svc := NewService(NewRepository(db), database.NewTransactor(db), cfg, testContext{}, &testLogs{}, generator, fixturePlans{})
	input := GenerateInput{Kind: "study_plan", Days: 7, Goal: "掌握分数", DailyMinutes: 20, PointIDs: []uint64{1}}
	artifact, err := svc.Generate(context.Background(), 42, input)
	require.NoError(t, err)
	saved, err := svc.Get(context.Background(), 42, artifact.ID)
	require.NoError(t, err)
	require.Equal(t, "掌握分数", saved.PlanSettings().Goal)
	require.Equal(t, 20, saved.PlanSettings().DailyMinutes)
	require.Equal(t, "分数", saved.PlanSettings().Points[0].Name)
	generator.items[0].DurationMinutes = 21
	_, err = svc.Generate(context.Background(), 42, input)
	require.Error(t, err)
	_, total, err := svc.List(context.Background(), 42, "study_plan", httpx.PageQuery{})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
}
