package knowledge

import (
	"context"
	"errors"
	"strings"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// DomainInput creates or replaces a domain.
type DomainInput struct {
	Name        string `json:"name" binding:"required,max=64"`
	Description string `json:"description" binding:"max=512"`
	Color       string `json:"color" binding:"omitempty,hexcolor"`
	SortOrder   int    `json:"sort_order"`
}

// PointInput creates or replaces a knowledge point.
type PointInput struct {
	DomainID   uint64   `json:"domain_id" binding:"required"`
	ParentID   *uint64  `json:"parent_id"`
	Name       string   `json:"name" binding:"required,max=128"`
	Summary    string   `json:"summary" binding:"max=512"`
	Content    string   `json:"content" binding:"max=65535"`
	Difficulty int      `json:"difficulty" binding:"omitempty,min=1,max=5"`
	Tags       []string `json:"tags" binding:"max=20,dive,max=32"`
}

// PointQuery lists points.
type PointQuery struct {
	httpx.PageQuery
	DomainID uint64  `form:"domain_id"`
	ParentID *uint64 `form:"parent_id"`
	Keyword  string  `form:"keyword" binding:"omitempty,max=64"`
	Tag      string  `form:"tag" binding:"omitempty,max=32"`
}

// RelationInput creates a relation.
type RelationInput struct {
	SourceID uint64 `json:"source_id" binding:"required"`
	TargetID uint64 `json:"target_id" binding:"required"`
	Type     string `json:"type" binding:"required,oneof=prerequisite related extends"`
}

// RelationQuery lists relations.
type RelationQuery struct {
	PointID uint64 `form:"point_id"`
	Type    string `form:"type" binding:"omitempty,oneof=prerequisite related extends"`
}

// Stats are aggregate counts.
type Stats struct {
	Domains   int64 `json:"domains"`
	Points    int64 `json:"points"`
	Relations int64 `json:"relations"`
}

// Service is the knowledge use-case API.
type Service interface {
	ListDomains(ctx context.Context) ([]DomainDTO, error)
	CreateDomain(ctx context.Context, in DomainInput) (*Domain, error)
	UpdateDomain(ctx context.Context, id uint64, in DomainInput) (*Domain, error)
	DeleteDomain(ctx context.Context, id uint64) error

	ListPoints(ctx context.Context, q PointQuery) ([]Point, int64, error)
	PointOptions(ctx context.Context, domainID uint64) ([]PointOption, error)
	GetPoint(ctx context.Context, id uint64) (*Point, error)
	CreatePoint(ctx context.Context, actorID uint64, in PointInput) (*Point, error)
	UpdatePoint(ctx context.Context, id uint64, in PointInput) (*Point, error)
	DeletePoint(ctx context.Context, id uint64) error

	ListRelations(ctx context.Context, q RelationQuery) ([]Relation, error)
	CreateRelation(ctx context.Context, in RelationInput) (*Relation, error)
	DeleteRelation(ctx context.Context, id uint64) error

	// EnsurePointsExist is the port other modules use to validate references.
	EnsurePointsExist(ctx context.Context, ids []uint64) error
	// PointDomains maps every point id to its domain id.
	PointDomains(ctx context.Context) (map[uint64]uint64, error)
	Stats(ctx context.Context) (Stats, error)
}

// Domain errors.
var (
	ErrDomainExists     = errs.ErrConflict.WithMessage("同名知识领域已存在")
	ErrDomainNotEmpty   = errs.ErrConflict.WithMessage("领域下仍有知识点，无法删除")
	ErrPointExists      = errs.ErrConflict.WithMessage("该领域下已存在同名知识点")
	ErrInvalidParent    = errs.ErrValidation.WithMessage("父知识点无效：必须存在、属于同一领域且不能形成环")
	ErrSelfRelation     = errs.ErrValidation.WithMessage("知识点不能与自身建立关系")
	ErrRelationExists   = errs.ErrConflict.WithMessage("该关系已存在")
	ErrPrerequisiteLoop = errs.ErrValidation.WithMessage("前置关系会形成环，请检查学习路径")
)

type service struct {
	repo Repository
	tx   database.Transactor
}

// NewService returns the knowledge Service.
func NewService(repo Repository, tx database.Transactor) Service {
	return &service{repo: repo, tx: tx}
}

// ---- domains ----

func (s *service) ListDomains(ctx context.Context) ([]DomainDTO, error) {
	ds, err := s.repo.ListDomains(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.CountPointsByDomain(ctx)
	if err != nil {
		return nil, err
	}
	return httpx.MapSlice(ds, func(d Domain) DomainDTO {
		return DomainDTO{
			ID: d.ID, Name: d.Name, Description: d.Description, Color: d.Color, SortOrder: d.SortOrder,
			PointCount: counts[d.ID], CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
		}
	}), nil
}

func (s *service) checkDomainName(ctx context.Context, name string, selfID uint64) error {
	d, err := s.repo.FindDomainByName(ctx, name)
	switch {
	case err == nil && d.ID != selfID:
		return ErrDomainExists
	case err != nil && !errors.Is(err, errs.ErrNotFound):
		return err
	}
	return nil
}

func (s *service) CreateDomain(ctx context.Context, in DomainInput) (*Domain, error) {
	name := strings.TrimSpace(in.Name)
	if err := s.checkDomainName(ctx, name, 0); err != nil {
		return nil, err
	}
	d := &Domain{Name: name, Description: strings.TrimSpace(in.Description), Color: in.Color, SortOrder: in.SortOrder}
	return d, s.repo.CreateDomain(ctx, d)
}

func (s *service) UpdateDomain(ctx context.Context, id uint64, in DomainInput) (*Domain, error) {
	d, err := s.repo.FindDomain(ctx, id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if err := s.checkDomainName(ctx, name, id); err != nil {
		return nil, err
	}
	d.Name, d.Description, d.Color, d.SortOrder = name, strings.TrimSpace(in.Description), in.Color, in.SortOrder
	return d, s.repo.SaveDomain(ctx, d)
}

func (s *service) DeleteDomain(ctx context.Context, id uint64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.repo.FindDomain(ctx, id); err != nil {
			return err
		}
		_, total, err := s.repo.ListPoints(ctx, PointFilter{DomainID: id}, httpx.PageQuery{PageSize: 1})
		if err != nil {
			return err
		}
		if total > 0 {
			return ErrDomainNotEmpty
		}
		return s.repo.DeleteDomain(ctx, id)
	})
}

// ---- points ----

func (s *service) ListPoints(ctx context.Context, q PointQuery) ([]Point, int64, error) {
	return s.repo.ListPoints(ctx, PointFilter{
		DomainID: q.DomainID, ParentID: q.ParentID, Keyword: strings.TrimSpace(q.Keyword), Tag: strings.TrimSpace(q.Tag),
	}, q.PageQuery)
}

func (s *service) PointOptions(ctx context.Context, domainID uint64) ([]PointOption, error) {
	ps, err := s.repo.AllPoints(ctx, domainID)
	if err != nil {
		return nil, err
	}
	return httpx.MapSlice(ps, func(p Point) PointOption {
		return PointOption{ID: p.ID, Name: p.Name, DomainID: p.DomainID}
	}), nil
}

func (s *service) GetPoint(ctx context.Context, id uint64) (*Point, error) {
	return s.repo.FindPoint(ctx, id)
}

func (s *service) CreatePoint(ctx context.Context, actorID uint64, in PointInput) (*Point, error) {
	var p *Point
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		np := &Point{CreatedBy: actorID}
		if err := s.applyPoint(ctx, np, in); err != nil {
			return err
		}
		p = np
		return s.repo.CreatePoint(ctx, np)
	})
	return p, err
}

func (s *service) UpdatePoint(ctx context.Context, id uint64, in PointInput) (*Point, error) {
	var p *Point
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.FindPoint(ctx, id)
		if err != nil {
			return err
		}
		if err := s.applyPoint(ctx, cur, in); err != nil {
			return err
		}
		p = cur
		return s.repo.SavePoint(ctx, cur)
	})
	return p, err
}

// applyPoint validates in against the store and copies it onto p.
func (s *service) applyPoint(ctx context.Context, p *Point, in PointInput) error {
	if _, err := s.repo.FindDomain(ctx, in.DomainID); err != nil {
		return err
	}
	name := strings.TrimSpace(in.Name)
	if existing, err := s.repo.FindPointByName(ctx, in.DomainID, name); err == nil && existing.ID != p.ID {
		return ErrPointExists
	} else if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return err
	}
	if err := s.validateParent(ctx, p.ID, in.DomainID, in.ParentID); err != nil {
		return err
	}
	difficulty := in.Difficulty
	if difficulty == 0 {
		difficulty = 1
	}
	p.DomainID, p.ParentID, p.Name = in.DomainID, in.ParentID, name
	p.Summary, p.Content = strings.TrimSpace(in.Summary), in.Content
	p.Difficulty, p.Tags = difficulty, JoinTags(in.Tags)
	return nil
}

// validateParent walks up from parentID; selfID==0 means a new point.
func (s *service) validateParent(ctx context.Context, selfID, domainID uint64, parentID *uint64) error {
	if parentID == nil {
		return nil
	}
	seen := map[uint64]bool{}
	for cur := parentID; cur != nil; {
		if *cur == selfID || seen[*cur] {
			return ErrInvalidParent
		}
		seen[*cur] = true
		parent, err := s.repo.FindPoint(ctx, *cur)
		if errors.Is(err, errs.ErrNotFound) {
			return ErrInvalidParent
		} else if err != nil {
			return err
		}
		if *cur == *parentID && parent.DomainID != domainID {
			return ErrInvalidParent
		}
		cur = parent.ParentID
	}
	return nil
}

func (s *service) DeletePoint(ctx context.Context, id uint64) error {
	return s.repo.DeletePoint(ctx, id)
}

// ---- relations ----

func (s *service) ListRelations(ctx context.Context, q RelationQuery) ([]Relation, error) {
	return s.repo.ListRelations(ctx, RelationFilter{PointID: q.PointID, Type: q.Type})
}

func (s *service) CreateRelation(ctx context.Context, in RelationInput) (*Relation, error) {
	if in.SourceID == in.TargetID {
		return nil, ErrSelfRelation
	}
	var rel *Relation
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.EnsurePointsExist(ctx, []uint64{in.SourceID, in.TargetID}); err != nil {
			return err
		}
		if _, err := s.repo.FindRelation(ctx, in.SourceID, in.TargetID, in.Type); err == nil {
			return ErrRelationExists
		} else if !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		if in.Type == RelationPrerequisite {
			edges, err := s.repo.ListRelations(ctx, RelationFilter{Type: RelationPrerequisite})
			if err != nil {
				return err
			}
			if CreatesCycle(edges, in.SourceID, in.TargetID) {
				return ErrPrerequisiteLoop
			}
		}
		rel = &Relation{SourceID: in.SourceID, TargetID: in.TargetID, Type: in.Type}
		return s.repo.CreateRelation(ctx, rel)
	})
	return rel, err
}

func (s *service) DeleteRelation(ctx context.Context, id uint64) error {
	return s.repo.DeleteRelation(ctx, id)
}

// CreatesCycle reports whether adding source→target to edges would close a
// cycle, i.e. whether target already reaches source.
func CreatesCycle(edges []Relation, source, target uint64) bool {
	adj := map[uint64][]uint64{}
	for _, e := range edges {
		adj[e.SourceID] = append(adj[e.SourceID], e.TargetID)
	}
	stack := []uint64{target}
	seen := map[uint64]bool{target: true}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == source {
			return true
		}
		for _, next := range adj[n] {
			if !seen[next] {
				seen[next] = true
				stack = append(stack, next)
			}
		}
	}
	return false
}

// ---- ports ----

func (s *service) EnsurePointsExist(ctx context.Context, ids []uint64) error {
	uniq := map[uint64]struct{}{}
	for _, id := range ids {
		uniq[id] = struct{}{}
	}
	if len(uniq) == 0 {
		return nil
	}
	list := make([]uint64, 0, len(uniq))
	for id := range uniq {
		list = append(list, id)
	}
	n, err := s.repo.CountExistingPoints(ctx, list)
	if err != nil {
		return err
	}
	if n != int64(len(list)) {
		return ErrPointNotFound
	}
	return nil
}

func (s *service) PointDomains(ctx context.Context) (map[uint64]uint64, error) {
	ps, err := s.repo.AllPoints(ctx, 0)
	if err != nil {
		return nil, err
	}
	out := make(map[uint64]uint64, len(ps))
	for _, p := range ps {
		out[p.ID] = p.DomainID
	}
	return out, nil
}

func (s *service) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	ds, err := s.repo.ListDomains(ctx)
	if err != nil {
		return st, err
	}
	st.Domains = int64(len(ds))
	if st.Points, err = s.repo.CountPoints(ctx); err != nil {
		return st, err
	}
	st.Relations, err = s.repo.CountRelations(ctx)
	return st, err
}
