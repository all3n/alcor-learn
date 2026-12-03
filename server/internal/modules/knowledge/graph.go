package knowledge

import (
	"context"

	"github.com/all3n/alcor-learn/server/internal/pkg/proficiency"
)

// MasteryProvider is the port through which the graph reads a user's
// current (decayed) mastery scores. Implemented by the mastery module.
type MasteryProvider interface {
	EffectiveScores(ctx context.Context, userID uint64) (map[uint64]float64, error)
}

// GraphNode is a point in the graph view.
type GraphNode struct {
	ID         uint64            `json:"id"`
	Name       string            `json:"name"`
	DomainID   uint64            `json:"domain_id"`
	ParentID   *uint64           `json:"parent_id"`
	Difficulty int               `json:"difficulty"`
	Mastery    *float64          `json:"mastery"` // nil = never assessed
	Level      proficiency.Level `json:"level"`
}

// GraphLink is an edge in the graph view. Parent/child edges use type "contains".
type GraphLink struct {
	ID       uint64 `json:"id,omitempty"`
	Source   uint64 `json:"source"`
	Target   uint64 `json:"target"`
	Type     string `json:"type"`
	Editable bool   `json:"editable,omitempty"`
}

// GraphCategory is a domain in the graph legend.
type GraphCategory struct {
	ID    uint64 `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Graph is the full knowledge graph payload.
type Graph struct {
	Nodes      []GraphNode     `json:"nodes"`
	Links      []GraphLink     `json:"links"`
	Categories []GraphCategory `json:"categories"`
}

// RelationContains is the synthetic link type for the parent/child tree.
const RelationContains = "contains"

// GraphService builds knowledge graphs.
type GraphService struct {
	repo    Repository
	mastery MasteryProvider
}

// NewGraphService returns a GraphService. mastery may be nil.
func NewGraphService(repo Repository, mastery MasteryProvider) *GraphService {
	return &GraphService{repo: repo, mastery: mastery}
}

// Build returns the graph for domainID (0 = all visible to userID), overlaid with userID's mastery.
func (g *GraphService) Build(ctx context.Context, userID, domainID uint64) (*Graph, error) {
	domains, err := g.repo.ListDomainsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	points, err := g.repo.AllPoints(ctx, domainID)
	if err != nil {
		return nil, err
	}
	rels, err := g.repo.ListRelations(ctx, RelationFilter{})
	if err != nil {
		return nil, err
	}
	scores := map[uint64]float64{}
	if g.mastery != nil {
		if scores, err = g.mastery.EffectiveScores(ctx, userID); err != nil {
			return nil, err
		}
	}

	visibleDomain := make(map[uint64]bool, len(domains))
	ownedDomain := make(map[uint64]bool, len(domains))
	out := &Graph{Nodes: []GraphNode{}, Links: []GraphLink{}, Categories: []GraphCategory{}}
	for _, d := range domains {
		if domainID == 0 || d.ID == domainID {
			visibleDomain[d.ID] = true
			if d.OwnerUserID != nil && *d.OwnerUserID == userID {
				ownedDomain[d.ID] = true
			}
			out.Categories = append(out.Categories, GraphCategory{ID: d.ID, Name: d.Name, Color: d.Color})
		}
	}
	inGraph := make(map[uint64]bool, len(points))
	ownedPoint := make(map[uint64]bool, len(points))
	for _, p := range points {
		if !visibleDomain[p.DomainID] {
			continue
		}
		inGraph[p.ID] = true
		if p.CreatedBy == userID || ownedDomain[p.DomainID] {
			ownedPoint[p.ID] = true
		}
		node := GraphNode{ID: p.ID, Name: p.Name, DomainID: p.DomainID, ParentID: p.ParentID, Difficulty: p.Difficulty}
		if sc, ok := scores[p.ID]; ok {
			v := sc
			node.Mastery = &v
			node.Level = proficiency.Of(sc, true)
		}
		out.Nodes = append(out.Nodes, node)
	}
	for _, p := range points {
		if p.ParentID != nil && inGraph[*p.ParentID] {
			out.Links = append(out.Links, GraphLink{Source: *p.ParentID, Target: p.ID, Type: RelationContains})
		}
	}
	for _, r := range rels {
		if inGraph[r.SourceID] && inGraph[r.TargetID] {
			out.Links = append(out.Links, GraphLink{
				ID:       r.ID,
				Source:   r.SourceID,
				Target:   r.TargetID,
				Type:     r.Type,
				Editable: ownedPoint[r.SourceID] || ownedPoint[r.TargetID],
			})
		}
	}
	return out, nil
}
