package ai

import (
	"context"
	"github.com/all3n/alcor-learn/server/internal/modules/dashboard"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/language"
	"github.com/all3n/alcor-learn/server/internal/modules/learning"
	"github.com/all3n/alcor-learn/server/internal/modules/mastery"
	"github.com/all3n/alcor-learn/server/internal/modules/user"
	"sort"
)

type ProfileReader interface {
	Get(context.Context, uint64) (*user.User, error)
}
type DashboardReader interface {
	Overview(context.Context, uint64) (*dashboard.Overview, error)
}
type LanguageReader interface {
	Overview(context.Context, uint64) ([]language.LanguageSummaryDTO, error)
	ListGrammar(context.Context, uint64, language.GrammarQuery) ([]language.GrammarTopicDTO, error)
}
type KnowledgeReader interface {
	GetPoint(context.Context, uint64) (*knowledge.Point, error)
}
type MasteryReader interface {
	List(context.Context, uint64, mastery.ListQuery) ([]mastery.DTO, error)
}
type LearnerProfile struct {
	DisplayName  string   `json:"display_name"`
	Age          *int     `json:"age"`
	LearnerStage string   `json:"learner_stage"`
	GradeOrTitle string   `json:"grade_or_title"`
	LearningGoal string   `json:"learning_goal"`
	FocusTopics  []string `json:"focus_topics"`
	Bio          string   `json:"bio"`
}
type NamedMastery struct {
	Title string `json:"title"`
	mastery.DTO
}
type Snapshot struct {
	Profile     LearnerProfile                `json:"profile"`
	Dashboard   *dashboard.Overview           `json:"dashboard"`
	Languages   []language.LanguageSummaryDTO `json:"languages"`
	WeakGrammar []language.GrammarTopicDTO    `json:"weak_grammar"`
	WeakPoints  []NamedMastery                `json:"weak_points"`
	DuePoints   []NamedMastery                `json:"due_points"`
}
type ContextBuilder struct {
	Users     ProfileReader
	Dashboard DashboardReader
	Languages LanguageReader
	Knowledge KnowledgeReader
	Mastery   MasteryReader
}

func (b ContextBuilder) Preview(ctx context.Context, userID uint64) (any, error) {
	account, err := b.Users.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	profile := user.ToDTO(*account)
	overview, err := b.Dashboard.Overview(ctx, userID)
	if err != nil {
		return nil, err
	}
	languages, err := b.Languages.Overview(ctx, userID)
	if err != nil {
		return nil, err
	}
	grammar, err := b.Languages.ListGrammar(ctx, userID, language.GrammarQuery{})
	if err != nil {
		return nil, err
	}
	snapshot := Snapshot{Profile: LearnerProfile{profile.DisplayName, profile.Age, profile.LearnerStage, profile.GradeOrTitle, profile.LearningGoal, profile.FocusTopics, profile.Bio}, Dashboard: overview, Languages: languages, WeakGrammar: []language.GrammarTopicDTO{}, WeakPoints: []NamedMastery{}, DuePoints: []NamedMastery{}}
	sort.Slice(grammar, func(first, second int) bool { return grammar[first].MasteryScore < grammar[second].MasteryScore })
	for _, topic := range grammar {
		if topic.MasteryScore < 80 && len(snapshot.WeakGrammar) < 20 {
			snapshot.WeakGrammar = append(snapshot.WeakGrammar, topic)
		}
	}
	states, err := b.Mastery.List(ctx, userID, mastery.ListQuery{})
	if err != nil {
		return nil, err
	}
	visible := map[uint64]bool{}
	for _, domain := range overview.Domains {
		visible[domain.DomainID] = true
	}
	sort.Slice(states, func(first, second int) bool { return states[first].EffectiveScore < states[second].EffectiveScore })
	for _, state := range states {
		if (state.EffectiveScore >= 60 || len(snapshot.WeakPoints) >= 20) && (!state.Due || len(snapshot.DuePoints) >= 20) {
			continue
		}
		point, err := b.Knowledge.GetPoint(ctx, state.PointID)
		if err != nil {
			return nil, err
		}
		if !visible[point.DomainID] {
			continue
		}
		named := NamedMastery{Title: point.Name, DTO: state}
		if state.EffectiveScore < 60 && len(snapshot.WeakPoints) < 20 {
			snapshot.WeakPoints = append(snapshot.WeakPoints, named)
		}
		if state.Due && len(snapshot.DuePoints) < 20 {
			snapshot.DuePoints = append(snapshot.DuePoints, named)
		}
	}
	return snapshot, nil
}

type LearningWriter struct{ Learning learning.Service }

func (writer LearningWriter) CreatePlanLog(ctx context.Context, userID uint64, item PlanItem) (uint64, error) {
	log, err := writer.Learning.Create(ctx, userID, learning.LogInput{Title: item.Title, Type: "practice", DurationMinutes: item.DurationMinutes, Content: "AI 学习计划任务"})
	return log.ID, err
}
