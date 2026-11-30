package learning

import (
	"context"
	"strings"
	"time"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// LogInput creates or replaces a learning log.
type LogInput struct {
	Title           string     `json:"title" binding:"required,max=128"`
	Type            string     `json:"type" binding:"required,oneof=reading video course practice project other"`
	DurationMinutes int        `json:"duration_minutes" binding:"min=0,max=1440"`
	StudiedAt       *time.Time `json:"studied_at"`
	Content         string     `json:"content" binding:"max=65535"`
	ResourceURL     string     `json:"resource_url" binding:"omitempty,url,max=512"`
	PointIDs        []uint64   `json:"point_ids" binding:"max=50"`
}

// ListQuery lists logs.
type ListQuery struct {
	httpx.PageQuery
	Type    string     `form:"type" binding:"omitempty,oneof=reading video course practice project other"`
	PointID uint64     `form:"point_id"`
	From    *time.Time `form:"from" time_format:"2006-01-02"`
	To      *time.Time `form:"to" time_format:"2006-01-02"`
	Keyword string     `form:"keyword" binding:"omitempty,max=64"`
	UserID  uint64     `form:"user_id"` // admin listing only
}

// Service is the learning use-case API. ownerID scopes every call: a
// user can only see and change their own logs.
type Service interface {
	Create(ctx context.Context, ownerID uint64, in LogInput) (LogDTO, error)
	Update(ctx context.Context, ownerID, id uint64, in LogInput) (LogDTO, error)
	Delete(ctx context.Context, ownerID, id uint64) error
	Get(ctx context.Context, ownerID, id uint64) (LogDTO, error)
	// List: ownerID 0 lists all users (admin); otherwise q.UserID is ignored.
	List(ctx context.Context, ownerID uint64, q ListQuery) ([]LogDTO, int64, error)
	Heatmap(ctx context.Context, userID uint64, days int) ([]DailyMinutes, error)
	Summary(ctx context.Context, userID uint64) (Summary, error)
	TotalLogs(ctx context.Context) (int64, error)
}

type service struct {
	repo   Repository
	points PointValidator
	tx     database.Transactor
	now    func() time.Time
	loc    *time.Location
}

// NewService returns the learning Service. Day boundaries use loc.
func NewService(repo Repository, points PointValidator, tx database.Transactor, loc *time.Location) Service {
	if loc == nil {
		loc = time.Local
	}
	return &service{repo: repo, points: points, tx: tx, now: time.Now, loc: loc}
}

func (s *service) Create(ctx context.Context, ownerID uint64, in LogInput) (LogDTO, error) {
	var out LogDTO
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		ids := dedupe(in.PointIDs)
		if err := s.points.EnsurePointsExist(ctx, ids); err != nil {
			return err
		}
		l := &Log{UserID: ownerID}
		s.apply(l, in)
		if err := s.repo.Create(ctx, l); err != nil {
			return err
		}
		if err := s.repo.ReplacePoints(ctx, l.ID, ids); err != nil {
			return err
		}
		out = toDTO(*l, ids)
		return nil
	})
	return out, err
}

func (s *service) Update(ctx context.Context, ownerID, id uint64, in LogInput) (LogDTO, error) {
	var out LogDTO
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		l, err := s.owned(ctx, ownerID, id)
		if err != nil {
			return err
		}
		ids := dedupe(in.PointIDs)
		if err := s.points.EnsurePointsExist(ctx, ids); err != nil {
			return err
		}
		s.apply(l, in)
		if err := s.repo.Save(ctx, l); err != nil {
			return err
		}
		if err := s.repo.ReplacePoints(ctx, l.ID, ids); err != nil {
			return err
		}
		out = toDTO(*l, ids)
		return nil
	})
	return out, err
}

func (s *service) Delete(ctx context.Context, ownerID, id uint64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.owned(ctx, ownerID, id); err != nil {
			return err
		}
		return s.repo.Delete(ctx, id)
	})
}

func (s *service) Get(ctx context.Context, ownerID, id uint64) (LogDTO, error) {
	l, err := s.owned(ctx, ownerID, id)
	if err != nil {
		return LogDTO{}, err
	}
	ids, err := s.repo.PointIDs(ctx, []uint64{id})
	if err != nil {
		return LogDTO{}, err
	}
	return toDTO(*l, ids[id]), nil
}

func (s *service) List(ctx context.Context, ownerID uint64, q ListQuery) ([]LogDTO, int64, error) {
	f := ListFilter{UserID: ownerID, Type: q.Type, PointID: q.PointID, Keyword: strings.TrimSpace(q.Keyword)}
	if ownerID == 0 {
		f.UserID = q.UserID
	}
	if q.From != nil {
		from := dayStart(*q.From, s.loc).UTC()
		f.From = &from
	}
	if q.To != nil {
		to := dayStart(*q.To, s.loc).AddDate(0, 0, 1).UTC() // inclusive end date
		f.To = &to
	}
	logs, total, err := s.repo.List(ctx, f, q.PageQuery)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]uint64, 0, len(logs))
	for _, l := range logs {
		ids = append(ids, l.ID)
	}
	points, err := s.repo.PointIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	return httpx.MapSlice(logs, func(l Log) LogDTO { return toDTO(l, points[l.ID]) }), total, nil
}

// owned loads a log and hides other users' logs as not-found.
func (s *service) owned(ctx context.Context, ownerID, id uint64) (*Log, error) {
	l, err := s.repo.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if l.UserID != ownerID {
		return nil, ErrLogNotFound
	}
	return l, nil
}

func (s *service) apply(l *Log, in LogInput) {
	l.Title = strings.TrimSpace(in.Title)
	l.Type = in.Type
	l.DurationMinutes = in.DurationMinutes
	l.Content = in.Content
	l.ResourceURL = strings.TrimSpace(in.ResourceURL)
	// Persist UTC: SQLite stores times as text, so range queries are only
	// correct when every value shares one offset.
	if in.StudiedAt != nil {
		l.StudiedAt = in.StudiedAt.UTC()
	} else if l.StudiedAt.IsZero() {
		l.StudiedAt = s.now().UTC()
	}
}

// MaxHeatmapDays bounds the heatmap window.
const MaxHeatmapDays = 366

// ErrBadRange is returned for invalid heatmap windows.
var ErrBadRange = errs.ErrBadRequest.WithMessage("days 必须在 1 到 366 之间")

// Heatmap aggregates minutes per local day for the last `days` days
// (including today). Aggregation happens in Go, not SQL, so it is identical
// on every database and respects the configured time zone.
func (s *service) Heatmap(ctx context.Context, userID uint64, days int) ([]DailyMinutes, error) {
	if days < 1 || days > MaxHeatmapDays {
		return nil, ErrBadRange
	}
	today := dayStart(s.now(), s.loc)
	from := today.AddDate(0, 0, -(days - 1))
	entries, err := s.repo.TimeEntries(ctx, userID, from.UTC())
	if err != nil {
		return nil, err
	}
	return bucketByDay(entries, from, days, s.loc), nil
}

func (s *service) Summary(ctx context.Context, userID uint64) (Summary, error) {
	var sum Summary
	var err error
	if sum.TotalLogs, sum.TotalMinutes, err = s.repo.Totals(ctx, userID); err != nil {
		return sum, err
	}
	// A streak can be longer than the window; one year is a pragmatic cap.
	cells, err := s.Heatmap(ctx, userID, MaxHeatmapDays)
	if err != nil {
		return sum, err
	}
	sum.StreakDays = streak(cells)
	for i := len(cells) - 1; i >= 0 && i >= len(cells)-30; i-- {
		if cells[i].Count > 0 {
			sum.ActiveDays30d++
		}
		if i >= len(cells)-7 {
			sum.Minutes7d += cells[i].Minutes
		}
	}
	return sum, nil
}

func (s *service) TotalLogs(ctx context.Context) (int64, error) {
	n, _, err := s.repo.Totals(ctx, 0)
	return n, err
}

// bucketByDay returns exactly `days` cells starting at from.
func bucketByDay(entries []TimeEntry, from time.Time, days int, loc *time.Location) []DailyMinutes {
	cells := make([]DailyMinutes, days)
	index := make(map[string]int, days)
	for i := range cells {
		d := from.AddDate(0, 0, i).Format(time.DateOnly)
		cells[i].Date = d
		index[d] = i
	}
	for _, e := range entries {
		if i, ok := index[e.StudiedAt.In(loc).Format(time.DateOnly)]; ok {
			cells[i].Minutes += e.DurationMinutes
			cells[i].Count++
		}
	}
	return cells
}

// streak counts consecutive active days ending today, or ending yesterday
// if today has no activity yet (the streak is not broken until tomorrow).
func streak(cells []DailyMinutes) int {
	i := len(cells) - 1
	if i >= 0 && cells[i].Count == 0 {
		i--
	}
	n := 0
	for ; i >= 0 && cells[i].Count > 0; i-- {
		n++
	}
	return n
}

func dayStart(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func dedupe(ids []uint64) []uint64 {
	seen := make(map[uint64]bool, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id != 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
