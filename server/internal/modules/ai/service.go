package ai

import (
	"context"
	"encoding/json"
	"github.com/all3n/alcor-learn/server/internal/config"
	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type ContextReader interface {
	Preview(context.Context, uint64) (any, error)
}
type LogWriter interface {
	CreatePlanLog(context.Context, uint64, PlanItem) (uint64, error)
}
type Service struct {
	repo      *Repository
	tx        database.Transactor
	cfg       *config.Config
	reader    ContextReader
	logs      LogWriter
	generator Generator
	slots     chan struct{}
	mutation  sync.Mutex
	plans     PlanReader
}

func NewService(repo *Repository, tx database.Transactor, cfg *config.Config, reader ContextReader, logs LogWriter, generator Generator, plans ...PlanReader) *Service {
	service := &Service{repo: repo, tx: tx, cfg: cfg, reader: reader, logs: logs, generator: generator, slots: make(chan struct{}, 4)}
	if len(plans) > 0 {
		service.plans = plans[0]
	}
	return service
}
func (s *Service) Models() any {
	return struct {
		Enabled bool                        `json:"enabled"`
		Default string                      `json:"default_model"`
		Models  []config.LLMModelDescriptor `json:"models"`
	}{len(s.cfg.AvailableModels()) > 0, s.cfg.DefaultModelID(), s.cfg.AvailableModels()}
}
func (s *Service) Preview(ctx context.Context, userID uint64) (any, error) {
	return s.reader.Preview(ctx, userID)
}
func validKind(kind string) bool {
	return kind == "personal_report" || kind == "study_plan" || kind == "language_coach" || kind == "custom_analysis"
}
func (s *Service) Generate(ctx context.Context, userID uint64, input GenerateInput) (*Artifact, error) {
	if !validKind(input.Kind) || len(input.Focus) > 2048 {
		return nil, errs.ErrBadRequest
	}
	if input.Days == 0 {
		input.Days = 7
	}
	if input.Days != 7 && input.Days != 14 && input.Days != 30 {
		return nil, errs.ErrBadRequest
	}
	if err := normalizePlan(&input); err != nil {
		return nil, err
	}
	if input.Model == "" {
		input.Model = s.cfg.DefaultModelID()
	}
	var selected *config.LLMModelDescriptor
	for _, model := range s.cfg.AvailableModels() {
		if model.ID == input.Model {
			copyModel := model
			selected = &copyModel
			break
		}
	}
	if selected == nil {
		return nil, errs.ErrBadRequest.WithMessage("请选择已配置的 provider/model")
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return nil, errs.ErrConflict.WithMessage("AI 正忙，请稍后重试")
	}
	timeout := s.cfg.LLMTimeout
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	snapshot, err := s.Preview(ctx, userID)
	if err != nil {
		return nil, err
	}
	points := PlanContext{Targets: []PlanPoint{}, Prerequisites: []PlanPoint{}}
	if len(input.PointIDs) > 0 {
		if s.plans == nil {
			return nil, errs.ErrBadRequest
		}
		points, err = s.plans.ReadPlan(ctx, userID, input.PointIDs)
		if err != nil {
			return nil, err
		}
		snapshot = struct {
			Learner   any         `json:"learner"`
			Knowledge PlanContext `json:"knowledge"`
		}{snapshot, points}
	}
	output, err := s.generator.Generate(ctx, s.cfg.Providers[selected.Provider], selected.Model, snapshot, input)
	if err != nil {
		return nil, err
	}
	var generated struct {
		Title   string     `json:"title"`
		Content string     `json:"content_markdown"`
		Items   []PlanItem `json:"plan_items"`
	}
	output = strings.TrimSpace(output)
	if strings.HasPrefix(output, "```") {
		output = strings.TrimPrefix(output, "```json")
		output = strings.TrimPrefix(output, "```")
		output = strings.TrimSuffix(output, "```")
	}
	if json.Unmarshal([]byte(output), &generated) != nil || strings.TrimSpace(generated.Title) == "" || utf8.RuneCountInString(generated.Title) > 256 || strings.TrimSpace(generated.Content) == "" || len(generated.Content) > 256*1024 || len(generated.Items) > 300 {
		return nil, errs.ErrInternal.WithMessage("模型输出不符合报告格式，请重试")
	}
	if generated.Items == nil {
		generated.Items = []PlanItem{}
	}
	if input.Kind == "study_plan" {
		if err := validatePlan(generated.Items, input, points); err != nil {
			return nil, err
		}
	} else {
		generated.Items = []PlanItem{}
	}
	snapshotJSON, _ := json.Marshal(snapshot)
	itemsJSON, _ := json.Marshal(generated.Items)
	artifact := &Artifact{UserID: userID, Kind: input.Kind, Title: generated.Title, Provider: selected.Provider, Model: selected.Model, ModelFullName: selected.ID, PromptFocus: input.Focus, ProfileSnapshotJSON: string(snapshotJSON), ContentMarkdown: generated.Content, PlanItemsJSON: string(itemsJSON)}
	if input.Kind == "study_plan" {
		settings, _ := json.Marshal(PlanSettings{Goal: input.Goal, Days: input.Days, DailyMinutes: input.DailyMinutes, Points: points.Targets})
		artifact.PlanSettingsJSON = string(settings)
	}
	if err = s.repo.Save(ctx, artifact); err != nil {
		return nil, err
	}
	return artifact, nil
}
func (s *Service) List(ctx context.Context, userID uint64, kind string, page httpx.PageQuery) ([]Artifact, int64, error) {
	if kind != "" && !validKind(kind) {
		return nil, 0, errs.ErrBadRequest
	}
	return s.repo.List(ctx, userID, kind, page)
}
func (s *Service) Get(ctx context.Context, userID, id uint64) (*Artifact, error) {
	return s.repo.Get(ctx, userID, id)
}
func (s *Service) Delete(ctx context.Context, userID, id uint64) error {
	s.mutation.Lock()
	defer s.mutation.Unlock()
	return s.repo.Delete(ctx, userID, id)
}
func (s *Service) UpdateItem(ctx context.Context, userID, id uint64, index int, done bool, record bool) (*Artifact, error) {
	s.mutation.Lock()
	defer s.mutation.Unlock()
	var artifact *Artifact
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		artifact, err = s.repo.GetForUpdate(ctx, userID, id)
		if err != nil {
			return err
		}
		var items []PlanItem
		if json.Unmarshal([]byte(artifact.PlanItemsJSON), &items) != nil {
			return errs.ErrInternal
		}
		if artifact.Kind != "study_plan" || index < 0 || index >= len(items) {
			return errs.ErrNotFound
		}
		item := &items[index]
		item.Done = done
		if record {
			item.Done = true
			if item.LearningLogID == 0 {
				item.LearningLogID, err = s.logs.CreatePlanLog(ctx, userID, *item)
				if err != nil {
					return err
				}
			}
		}
		encoded, _ := json.Marshal(items)
		artifact.PlanItemsJSON = string(encoded)
		return s.repo.Save(ctx, artifact)
	})
	return artifact, err
}
