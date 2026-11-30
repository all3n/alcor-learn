// Package dashboard is a read-only aggregation module: it composes the
// public services of knowledge, learning, mastery and user into the
// personal overview (前台首页) and admin statistics. It owns no tables.
package dashboard

import (
	"context"
	"math"
	"sort"

	"github.com/gin-gonic/gin"

	"github.com/all3n/alcor-learn/server/internal/middleware"
	"github.com/all3n/alcor-learn/server/internal/module"
	"github.com/all3n/alcor-learn/server/internal/modules/knowledge"
	"github.com/all3n/alcor-learn/server/internal/modules/learning"
	"github.com/all3n/alcor-learn/server/internal/modules/mastery"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
	"github.com/all3n/alcor-learn/server/internal/pkg/proficiency"
)

// Ports — the narrow slices of other modules this one reads.
type (
	KnowledgeReader interface {
		ListDomainsForUser(ctx context.Context, userID uint64) ([]knowledge.DomainDTO, error)
		PointDomains(ctx context.Context) (map[uint64]uint64, error)
		Stats(ctx context.Context) (knowledge.Stats, error)
	}
	LearningReader interface {
		Summary(ctx context.Context, userID uint64) (learning.Summary, error)
		List(ctx context.Context, ownerID uint64, q learning.ListQuery) ([]learning.LogDTO, int64, error)
		TotalLogs(ctx context.Context) (int64, error)
	}
	MasteryReader interface {
		List(ctx context.Context, userID uint64, q mastery.ListQuery) ([]mastery.DTO, error)
		TotalAssessments(ctx context.Context) (int64, error)
	}
	UserCounter interface {
		Count(ctx context.Context) (int64, error)
	}
)

// DomainMastery is one radar-chart axis.
type DomainMastery struct {
	DomainID      uint64  `json:"domain_id"`
	Name          string  `json:"name"`
	Color         string  `json:"color"`
	PointCount    int64   `json:"point_count"`
	TrackedCount  int     `json:"tracked_count"`
	AvgMastery    float64 `json:"avg_mastery"`    // over tracked points
	CoverageRatio float64 `json:"coverage_ratio"` // tracked / total
}

// Overview is the personal dashboard payload.
type Overview struct {
	TotalPoints       int64                     `json:"total_points"`
	TrackedPoints     int                       `json:"tracked_points"`
	MasteredPoints    int                       `json:"mastered_points"`
	AvgMastery        float64                   `json:"avg_mastery"`
	DueReviews        int                       `json:"due_reviews"`
	LevelDistribution map[proficiency.Level]int `json:"level_distribution"`
	Learning          learning.Summary          `json:"learning"`
	Domains           []DomainMastery           `json:"domains"`
	DueList           []mastery.DTO             `json:"due_list"`
	RecentLogs        []learning.LogDTO         `json:"recent_logs"`
}

// AdminStats is the admin dashboard payload.
type AdminStats struct {
	Users       int64 `json:"users"`
	Domains     int64 `json:"domains"`
	Points      int64 `json:"points"`
	Relations   int64 `json:"relations"`
	Logs        int64 `json:"logs"`
	Assessments int64 `json:"assessments"`
}

// Service composes the overview.
type Service struct {
	knowledge KnowledgeReader
	learning  LearningReader
	mastery   MasteryReader
	users     UserCounter
}

// NewService returns the dashboard Service.
func NewService(k KnowledgeReader, l LearningReader, m MasteryReader, u UserCounter) *Service {
	return &Service{knowledge: k, learning: l, mastery: m, users: u}
}

const (
	dueListSize    = 8
	recentLogsSize = 6
)

// Overview builds the personal overview for userID.
func (s *Service) Overview(ctx context.Context, userID uint64) (*Overview, error) {
	domains, err := s.knowledge.ListDomainsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	visibleDomain := make(map[uint64]bool, len(domains))
	var totalVisiblePoints int64
	for _, d := range domains {
		visibleDomain[d.ID] = true
		totalVisiblePoints += d.PointCount
	}
	pointDomain, err := s.knowledge.PointDomains(ctx)
	if err != nil {
		return nil, err
	}
	states, err := s.mastery.List(ctx, userID, mastery.ListQuery{})
	if err != nil {
		return nil, err
	}
	summary, err := s.learning.Summary(ctx, userID)
	if err != nil {
		return nil, err
	}
	recent, _, err := s.learning.List(ctx, userID, learning.ListQuery{PageQuery: httpx.PageQuery{PageSize: recentLogsSize}})
	if err != nil {
		return nil, err
	}

	ov := &Overview{
		TotalPoints:       totalVisiblePoints,
		LevelDistribution: map[proficiency.Level]int{},
		Learning:          summary,
		RecentLogs:        recent,
		DueList:           []mastery.DTO{},
	}
	for l := proficiency.Unlearned; l <= proficiency.Expert; l++ {
		ov.LevelDistribution[l] = 0
	}

	type acc struct {
		sum float64
		n   int
	}
	byDomain := map[uint64]*acc{}
	var total float64
	var due []mastery.DTO
	for _, st := range states {
		d, ok := pointDomain[st.PointID]
		if !ok || !visibleDomain[d] {
			continue // point deleted or not in user's visible domains
		}
		ov.TrackedPoints++
		total += st.EffectiveScore
		ov.LevelDistribution[st.Level]++
		if st.Level == proficiency.Expert {
			ov.MasteredPoints++
		}
		if st.Due {
			due = append(due, st)
		}
		a := byDomain[d]
		if a == nil {
			a = &acc{}
			byDomain[d] = a
		}
		a.sum += st.EffectiveScore
		a.n++
	}
	ov.LevelDistribution[proficiency.Unlearned] = int(ov.TotalPoints) - ov.TrackedPoints
	if ov.TrackedPoints > 0 {
		ov.AvgMastery = round1(total / float64(ov.TrackedPoints))
	}
	ov.DueReviews = len(due)
	sort.SliceStable(due, func(i, j int) bool { return due[i].NextReviewAt.Before(due[j].NextReviewAt) })
	if len(due) > dueListSize {
		due = due[:dueListSize]
	}
	if due != nil {
		ov.DueList = due
	}

	ov.Domains = make([]DomainMastery, 0, len(domains))
	for _, d := range domains {
		dm := DomainMastery{DomainID: d.ID, Name: d.Name, Color: d.Color, PointCount: d.PointCount}
		if a := byDomain[d.ID]; a != nil {
			dm.TrackedCount = a.n
			dm.AvgMastery = round1(a.sum / float64(a.n))
		}
		if d.PointCount > 0 {
			dm.CoverageRatio = round1(float64(dm.TrackedCount) / float64(d.PointCount) * 100)
		}
		ov.Domains = append(ov.Domains, dm)
	}
	return ov, nil
}

// AdminStats builds system-wide counts.
func (s *Service) AdminStats(ctx context.Context) (*AdminStats, error) {
	ks, err := s.knowledge.Stats(ctx)
	if err != nil {
		return nil, err
	}
	st := &AdminStats{Domains: ks.Domains, Points: ks.Points, Relations: ks.Relations}
	if st.Users, err = s.users.Count(ctx); err != nil {
		return nil, err
	}
	if st.Logs, err = s.learning.TotalLogs(ctx); err != nil {
		return nil, err
	}
	if st.Assessments, err = s.mastery.TotalAssessments(ctx); err != nil {
		return nil, err
	}
	return st, nil
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// Module mounts the dashboard endpoints.
type Module struct{ svc *Service }

// NewModule returns the dashboard module.
func NewModule(svc *Service) *Module { return &Module{svc: svc} }

// Name implements module.Module.
func (m *Module) Name() string { return "dashboard" }

// RegisterRoutes implements module.Module.
func (m *Module) RegisterRoutes(r module.Routes) {
	r.Authed.GET("/dashboard/overview", m.overview)
	r.Admin.GET("/stats", m.adminStats)
	r.Admin.GET("/users/:id/overview", m.userOverview)
}

func (m *Module) overview(c *gin.Context) {
	m.respondOverview(c, middleware.CurrentPrincipal(c).UserID)
}

func (m *Module) userOverview(c *gin.Context) {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	m.respondOverview(c, id)
}

func (m *Module) respondOverview(c *gin.Context, userID uint64) {
	ov, err := m.svc.Overview(c.Request.Context(), userID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, ov)
}

func (m *Module) adminStats(c *gin.Context) {
	st, err := m.svc.AdminStats(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, st)
}
