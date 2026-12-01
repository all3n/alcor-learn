package study

import (
	"context"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/user"
)

type UserReader interface {
	Get(context.Context, uint64) (*user.User, error)
}
type ContextBuilder struct {
	Knowledge knowledge.Service
	Users     UserReader
}
type Neighbor struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	Summary  string `json:"summary"`
	Relation string `json:"relation"`
}
type Snapshot struct {
	Point     knowledge.PointDTO `json:"point"`
	Age       *int               `json:"age"`
	Stage     string             `json:"stage"`
	Goal      string             `json:"goal"`
	Neighbors []Neighbor         `json:"neighbors"`
}

func (builder ContextBuilder) Build(ctx context.Context, userID, pointID uint64) (*Snapshot, error) {
	point, err := knowledge.VisiblePoint(ctx, builder.Knowledge, userID, pointID)
	if err != nil {
		return nil, err
	}
	account, err := builder.Users.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	profile := user.ToDTO(*account)
	dto := knowledge.ToPointDTO(*point)
	dto.Images = []knowledge.PointImage{}
	snapshot := &Snapshot{Point: dto, Age: profile.Age, Stage: profile.LearnerStage, Goal: profile.LearningGoal, Neighbors: []Neighbor{}}
	relations, err := builder.Knowledge.ListRelations(ctx, knowledge.RelationQuery{PointID: pointID})
	if err != nil {
		return nil, err
	}
	for _, relation := range relations {
		if len(snapshot.Neighbors) >= 12 {
			break
		}
		otherID := relation.SourceID
		if otherID == pointID {
			otherID = relation.TargetID
		}
		other, readErr := knowledge.VisiblePoint(ctx, builder.Knowledge, userID, otherID)
		if readErr == nil {
			snapshot.Neighbors = append(snapshot.Neighbors, Neighbor{other.ID, other.Name, other.Summary, relation.Type})
		}
	}
	return snapshot, nil
}
