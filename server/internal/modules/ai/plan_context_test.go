package ai

import (
	"context"
	"testing"

	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/learning"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/stretchr/testify/require"
)

type planKnowledge struct {
	knowledge.Service
	hidden bool
}

func (source *planKnowledge) GetPoint(_ context.Context, id uint64) (*knowledge.Point, error) {
	if id == 99 {
		return nil, errs.ErrNotFound
	}
	domainID := uint64(1)
	if id == 3 || source.hidden {
		domainID = 2
	}
	return &knowledge.Point{ID: id, DomainID: domainID, Name: "分数", Summary: "等分", ImagesJSON: `[{"url":"secret-image"}]`}, nil
}
func (*planKnowledge) ListDomainsForUser(context.Context, uint64) ([]knowledge.DomainDTO, error) {
	return []knowledge.DomainDTO{{ID: 1}}, nil
}
func (*planKnowledge) ListRelations(context.Context, knowledge.RelationQuery) ([]knowledge.Relation, error) {
	return []knowledge.Relation{{SourceID: 2, TargetID: 1}, {SourceID: 3, TargetID: 1}}, nil
}

type planLearning struct {
	learning.Service
	input learning.LogInput
}

func (logs *planLearning) Create(_ context.Context, _ uint64, input learning.LogInput) (learning.LogDTO, error) {
	logs.input = input
	return learning.LogDTO{ID: 1}, nil
}

func TestPlanContextVisibilityAndRecordAssociation(t *testing.T) {
	source := &planKnowledge{}
	reader := KnowledgePlans{Knowledge: source}
	ctx := context.Background()
	points, err := reader.ReadPlan(ctx, 42, []uint64{1})
	require.NoError(t, err)
	require.Len(t, points.Targets, 1)
	require.Len(t, points.Prerequisites, 1)
	require.EqualValues(t, 2, points.Prerequisites[0].ID)
	_, err = reader.ReadPlan(ctx, 42, []uint64{3})
	require.ErrorIs(t, err, errs.ErrNotFound)
	logs := &planLearning{}
	writer := LearningWriter{Learning: logs, Knowledge: source}
	item := PlanItem{Title: "理解", PointID: 1, Action: "explain", DurationMinutes: 10}
	_, err = writer.CreatePlanLog(ctx, 42, item)
	require.NoError(t, err)
	require.Equal(t, []uint64{1}, logs.input.PointIDs)
	require.Equal(t, "reading", logs.input.Type)
	source.hidden = true
	_, err = writer.CreatePlanLog(ctx, 42, item)
	require.NoError(t, err)
	require.Empty(t, logs.input.PointIDs)
	item.PointID = 99
	_, err = writer.CreatePlanLog(ctx, 42, item)
	require.NoError(t, err)
	require.Empty(t, logs.input.PointIDs)
}
