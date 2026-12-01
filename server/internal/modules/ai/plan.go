package ai

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
)

type PlanPoint struct {
	ID      uint64 `json:"id"`
	Name    string `json:"name"`
	Summary string `json:"summary,omitempty"`
}

type PlanSettings struct {
	Goal         string      `json:"goal"`
	Days         int         `json:"days"`
	DailyMinutes int         `json:"daily_minutes"`
	Points       []PlanPoint `json:"points"`
}

type PlanContext struct {
	Targets       []PlanPoint `json:"targets"`
	Prerequisites []PlanPoint `json:"prerequisites"`
}

type PlanReader interface {
	ReadPlan(context.Context, uint64, []uint64) (PlanContext, error)
}

func (a Artifact) PlanSettings() *PlanSettings {
	if a.PlanSettingsJSON == "" {
		return nil
	}
	var settings PlanSettings
	if json.Unmarshal([]byte(a.PlanSettingsJSON), &settings) != nil {
		return nil
	}
	return &settings
}

func normalizePlan(input *GenerateInput) error {
	if input.Kind != "study_plan" {
		input.Goal, input.PointIDs, input.DailyMinutes = "", nil, 0
		return nil
	}
	input.Goal = strings.TrimSpace(input.Goal)
	if utf8.RuneCountInString(input.Goal) > 512 || len(input.PointIDs) > 12 || (input.DailyMinutes != 0 && (input.DailyMinutes < 5 || input.DailyMinutes > 240)) {
		return errs.ErrBadRequest.WithMessage("学习目标、知识点数量或每日时长无效")
	}
	seen := map[uint64]bool{}
	ids := []uint64{}
	for _, id := range input.PointIDs {
		if id == 0 {
			return errs.ErrBadRequest
		}
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	input.PointIDs = ids
	return nil
}

func validatePlan(items []PlanItem, input GenerateInput, points PlanContext) error {
	allowed := map[uint64]bool{}
	for _, point := range points.Targets {
		allowed[point.ID] = true
	}
	for _, point := range points.Prerequisites {
		allowed[point.ID] = true
	}
	covered := map[uint64]bool{}
	days := map[int]int{}
	for index := range items {
		item := &items[index]
		if strings.TrimSpace(item.Title) == "" || utf8.RuneCountInString(item.Title) > 128 || item.Day < 1 || item.Day > input.Days || item.DurationMinutes < 1 || item.DurationMinutes > 480 {
			return errs.ErrInternal.WithMessage("模型计划任务无效，请重试")
		}
		if item.Action != "" && item.Action != "read" && item.Action != "explain" && item.Action != "practice" && item.Action != "review" {
			return errs.ErrInternal.WithMessage("模型计划学习动作无效，请重试")
		}
		if (len(input.PointIDs) > 0 && (item.PointID == 0 || item.Action == "")) || (item.PointID != 0 && !allowed[item.PointID]) {
			return errs.ErrInternal.WithMessage("模型计划引用了范围外的知识点，请重试")
		}
		days[item.Day] += item.DurationMinutes
		if input.DailyMinutes > 0 && days[item.Day] > input.DailyMinutes {
			return errs.ErrInternal.WithMessage("模型计划超出每日时间预算，请重试")
		}
		covered[item.PointID] = true
		item.Done, item.LearningLogID = false, 0
	}
	if len(days) != input.Days {
		return errs.ErrInternal.WithMessage("模型计划未覆盖全部天数，请重试")
	}
	for _, id := range input.PointIDs {
		if !covered[id] {
			return errs.ErrInternal.WithMessage("模型计划未覆盖所选知识点，请重试")
		}
	}
	return nil
}
