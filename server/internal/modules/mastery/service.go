package mastery

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// PointValidator is the port used to validate point references.
type PointValidator interface {
	EnsurePointsExist(ctx context.Context, ids []uint64) error
}

// AssessInput records one assessment.
type AssessInput struct {
	PointID    uint64     `json:"point_id" binding:"required"`
	Source     string     `json:"source" binding:"required,oneof=self quiz practice review"`
	Score      *float64   `json:"score" binding:"required,min=0,max=100"`
	Note       string     `json:"note" binding:"max=512"`
	AssessedAt *time.Time `json:"assessed_at"`
}

// AssessmentQuery lists assessment history.
type AssessmentQuery struct {
	httpx.PageQuery
	PointID uint64 `form:"point_id"`
}

// ListQuery lists mastery states.
type ListQuery struct {
	DueOnly bool `form:"due_only"`
}

// Service is the mastery use-case API.
type Service interface {
	Assess(ctx context.Context, userID uint64, in AssessInput) (DTO, error)
	History(ctx context.Context, userID uint64, q AssessmentQuery) ([]AssessmentDTO, int64, error)
	Get(ctx context.Context, userID, pointID uint64) (DTO, error)
	List(ctx context.Context, userID uint64, q ListQuery) ([]DTO, error)
	// EffectiveScores implements knowledge.MasteryProvider.
	EffectiveScores(ctx context.Context, userID uint64) (map[uint64]float64, error)
	TotalAssessments(ctx context.Context) (int64, error)
}

type service struct {
	repo   Repository
	points PointValidator
	tx     database.Transactor
	now    func() time.Time
}

// NewService returns the mastery Service.
func NewService(repo Repository, points PointValidator, tx database.Transactor) Service {
	return &service{repo: repo, points: points, tx: tx, now: time.Now}
}

// ErrFutureAssessment rejects assessments dated in the future.
var ErrFutureAssessment = errs.ErrValidation.WithMessage("评估时间不能晚于当前时间")

func (s *service) Assess(ctx context.Context, userID uint64, in AssessInput) (DTO, error) {
	now := s.now().UTC()
	at := now
	if in.AssessedAt != nil {
		at = in.AssessedAt.UTC()
		if at.After(now.Add(time.Minute)) {
			return DTO{}, ErrFutureAssessment
		}
	}
	var out DTO
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.points.EnsurePointsExist(ctx, []uint64{in.PointID}); err != nil {
			return err
		}
		a := &Assessment{UserID: userID, PointID: in.PointID, Source: in.Source, Score: *in.Score,
			Note: strings.TrimSpace(in.Note), AssessedAt: at}
		if err := s.repo.CreateAssessment(ctx, a); err != nil {
			return err
		}

		m, err := s.repo.FindMastery(ctx, userID, in.PointID)
		var prev *State
		switch {
		case err == nil:
			st := m.state()
			prev = &st
		case errors.Is(err, errs.ErrNotFound):
			m = &Mastery{UserID: userID, PointID: in.PointID}
		default:
			return err
		}
		next := Apply(prev, in.Source, *in.Score, at)
		m.Score, m.Stability, m.ReviewCount, m.LastAssessedAt = next.Score, next.Stability, next.ReviewCount, next.LastAssessedAt
		m.NextReviewAt = NextReview(next).UTC()
		if err := s.repo.SaveMastery(ctx, m); err != nil {
			return err
		}
		out = View(*m, now)
		return nil
	})
	return out, err
}

func (s *service) History(ctx context.Context, userID uint64, q AssessmentQuery) ([]AssessmentDTO, int64, error) {
	items, total, err := s.repo.ListAssessments(ctx, userID, q.PointID, q.PageQuery)
	if err != nil {
		return nil, 0, err
	}
	return httpx.MapSlice(items, toAssessmentDTO), total, nil
}

func (s *service) Get(ctx context.Context, userID, pointID uint64) (DTO, error) {
	m, err := s.repo.FindMastery(ctx, userID, pointID)
	if err != nil {
		return DTO{}, err
	}
	return View(*m, s.now()), nil
}

func (s *service) List(ctx context.Context, userID uint64, q ListQuery) ([]DTO, error) {
	ms, err := s.repo.ListMasteries(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]DTO, 0, len(ms))
	for _, m := range ms {
		v := View(m, now)
		if q.DueOnly && !v.Due {
			continue
		}
		out = append(out, v)
	}
	if q.DueOnly {
		// Most overdue first.
		sort.SliceStable(out, func(i, j int) bool { return out[i].NextReviewAt.Before(out[j].NextReviewAt) })
	}
	return out, nil
}

func (s *service) EffectiveScores(ctx context.Context, userID uint64) (map[uint64]float64, error) {
	ms, err := s.repo.ListMasteries(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make(map[uint64]float64, len(ms))
	for _, m := range ms {
		out[m.PointID] = Effective(m.state(), now)
	}
	return out, nil
}

func (s *service) TotalAssessments(ctx context.Context) (int64, error) {
	return s.repo.CountAssessments(ctx)
}
