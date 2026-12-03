package knowledge

import (
	"context"
	"encoding/json"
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
	DomainID   uint64        `json:"domain_id" binding:"required"`
	ParentID   *uint64       `json:"parent_id"`
	Name       string        `json:"name" binding:"required,max=128"`
	Summary    string        `json:"summary" binding:"max=512"`
	Content    string        `json:"content" binding:"max=65535"`
	Difficulty int           `json:"difficulty" binding:"omitempty,min=1,max=5"`
	Tags       []string      `json:"tags" binding:"max=20,dive,max=32"`
	Images     *[]PointImage `json:"images"`
}

// PointQuery lists points.
type PointQuery struct {
	httpx.PageQuery
	DomainID  uint64   `form:"domain_id"`
	DomainIDs []uint64 `form:"-"`
	ParentID  *uint64  `form:"parent_id"`
	Keyword   string   `form:"keyword" binding:"omitempty,max=64"`
	Tag       string   `form:"tag" binding:"omitempty,max=32"`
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
	ListDomainsForUser(ctx context.Context, userID uint64) ([]DomainDTO, error)
	CreateDomain(ctx context.Context, in DomainInput) (*Domain, error)
	UpdateDomain(ctx context.Context, id uint64, in DomainInput) (*Domain, error)
	DeleteDomain(ctx context.Context, id uint64) error

	CreateUserDomain(ctx context.Context, userID uint64, in DomainInput) (*Domain, error)
	UpdateUserDomain(ctx context.Context, userID, id uint64, in DomainInput) (*Domain, error)
	DeleteUserDomain(ctx context.Context, userID, id uint64) error
	CreateUserPoint(ctx context.Context, userID uint64, in PointInput) (*Point, error)
	UpdateUserPoint(ctx context.Context, userID, id uint64, in PointInput) (*Point, error)
	DeleteUserPoint(ctx context.Context, userID, id uint64) error
	ApplyTemplate(ctx context.Context, userID uint64, templateCode string) ([]DomainDTO, error)

	ListPoints(ctx context.Context, q PointQuery) ([]Point, int64, error)
	PointOptions(ctx context.Context, domainID uint64) ([]PointOption, error)
	GetPoint(ctx context.Context, id uint64) (*Point, error)
	CreatePoint(ctx context.Context, actorID uint64, in PointInput) (*Point, error)
	UpdatePoint(ctx context.Context, id uint64, in PointInput) (*Point, error)
	DeletePoint(ctx context.Context, id uint64) error

	ListRelations(ctx context.Context, q RelationQuery) ([]Relation, error)
	CreateRelation(ctx context.Context, in RelationInput) (*Relation, error)
	DeleteRelation(ctx context.Context, id uint64) error
	CreateUserRelation(ctx context.Context, userID uint64, isAdmin bool, in RelationInput) (*Relation, error)
	DeleteUserRelation(ctx context.Context, userID uint64, isAdmin bool, id uint64) error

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
	ErrNotDomainOwner   = errs.ErrForbidden.WithMessage("只能修改或删除当前用户自己创建的专属领域/知识点")
	ErrUnknownTemplate  = errs.ErrValidation.WithMessage("未知的学科预设模板")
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
	return s.mapDomainDTOs(ctx, ds)
}

func (s *service) ListDomainsForUser(ctx context.Context, userID uint64) ([]DomainDTO, error) {
	ds, err := s.repo.ListDomainsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.mapDomainDTOs(ctx, ds)
}

func (s *service) mapDomainDTOs(ctx context.Context, ds []Domain) ([]DomainDTO, error) {
	counts, err := s.repo.CountPointsByDomain(ctx)
	if err != nil {
		return nil, err
	}
	return httpx.MapSlice(ds, func(d Domain) DomainDTO {
		return DomainDTO{
			ID: d.ID, OwnerUserID: d.OwnerUserID, Name: d.Name, Description: d.Description,
			Color: d.Color, SortOrder: d.SortOrder,
			PointCount: counts[d.ID], CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
		}
	}), nil
}

func (s *service) checkDomainName(ctx context.Context, ownerUserID *uint64, name string, selfID uint64) error {
	d, err := s.repo.FindDomainByOwnerAndName(ctx, ownerUserID, name)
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
	if err := s.checkDomainName(ctx, nil, name, 0); err != nil {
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
	if err := s.checkDomainName(ctx, d.OwnerUserID, name, id); err != nil {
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

func (s *service) CreateUserDomain(ctx context.Context, userID uint64, in DomainInput) (*Domain, error) {
	name := strings.TrimSpace(in.Name)
	if err := s.checkDomainName(ctx, &userID, name, 0); err != nil {
		return nil, err
	}
	color := in.Color
	if color == "" {
		color = "#0f766e"
	}
	d := &Domain{OwnerUserID: &userID, Name: name, Description: strings.TrimSpace(in.Description), Color: color, SortOrder: in.SortOrder}
	return d, s.repo.CreateDomain(ctx, d)
}

func (s *service) UpdateUserDomain(ctx context.Context, userID, id uint64, in DomainInput) (*Domain, error) {
	d, err := s.repo.FindDomain(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.OwnerUserID == nil || *d.OwnerUserID != userID {
		return nil, ErrNotDomainOwner
	}
	name := strings.TrimSpace(in.Name)
	if err := s.checkDomainName(ctx, &userID, name, id); err != nil {
		return nil, err
	}
	color := in.Color
	if color == "" {
		color = d.Color
	}
	d.Name, d.Description, d.Color, d.SortOrder = name, strings.TrimSpace(in.Description), color, in.SortOrder
	return d, s.repo.SaveDomain(ctx, d)
}

func (s *service) DeleteUserDomain(ctx context.Context, userID, id uint64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		d, err := s.repo.FindDomain(ctx, id)
		if err != nil {
			return err
		}
		if d.OwnerUserID == nil || *d.OwnerUserID != userID {
			return ErrNotDomainOwner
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

func (s *service) CreateUserPoint(ctx context.Context, userID uint64, in PointInput) (*Point, error) {
	d, err := s.repo.FindDomain(ctx, in.DomainID)
	if err != nil {
		return nil, err
	}
	if d.OwnerUserID != nil && *d.OwnerUserID != 0 && *d.OwnerUserID != userID {
		return nil, ErrNotDomainOwner
	}
	return s.CreatePoint(ctx, userID, in)
}

func (s *service) UpdateUserPoint(ctx context.Context, userID, id uint64, in PointInput) (*Point, error) {
	cur, err := s.repo.FindPoint(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.FindDomain(ctx, cur.DomainID)
	if err != nil {
		return nil, err
	}
	if cur.CreatedBy != userID && (d.OwnerUserID == nil || *d.OwnerUserID != userID) {
		return nil, ErrNotDomainOwner
	}
	return s.UpdatePoint(ctx, id, in)
}

func (s *service) DeleteUserPoint(ctx context.Context, userID, id uint64) error {
	cur, err := s.repo.FindPoint(ctx, id)
	if err != nil {
		return err
	}
	d, err := s.repo.FindDomain(ctx, cur.DomainID)
	if err != nil {
		return err
	}
	if cur.CreatedBy != userID && (d.OwnerUserID == nil || *d.OwnerUserID != userID) {
		return ErrNotDomainOwner
	}
	return s.DeletePoint(ctx, id)
}

type subjectPreset struct {
	Name        string
	Description string
	Color       string
	Points      []struct {
		Name       string
		Summary    string
		Difficulty int
		Tags       []string
	}
}

var presetTemplates = map[string][]subjectPreset{
	"child_k12": {
		{
			Name: "英语 (少儿)", Description: "英语词汇、听力口语、自然拼读与分级阅读", Color: "#0ea5e9",
			Points: []struct {
				Name       string
				Summary    string
				Difficulty int
				Tags       []string
			}{
				{Name: "自然拼读与基础词汇", Summary: "掌握常见字母组合发音与日常高频词", Difficulty: 1, Tags: []string{"英语", "词汇"}},
				{Name: "少儿英语听力与口语", Summary: "日常对话、故事听力与跟读表达", Difficulty: 2, Tags: []string{"英语", "听力"}},
				{Name: "英文绘本与分级阅读", Summary: "培养阅读习惯与基础句型理解", Difficulty: 2, Tags: []string{"英语", "阅读"}},
			},
		},
		{
			Name: "数学 (少儿)", Description: "数感计算、几何图形与数学逻辑思维", Color: "#f59e0b",
			Points: []struct {
				Name       string
				Summary    string
				Difficulty int
				Tags       []string
			}{
				{Name: "四则运算与数感训练", Summary: "心算、巧算与数量关系理解", Difficulty: 1, Tags: []string{"数学", "计算"}},
				{Name: "几何图形与空间想象", Summary: "平面与立体图形认知、周长与面积", Difficulty: 2, Tags: []string{"数学", "几何"}},
				{Name: "应用题与逻辑推理", Summary: "画图分析法、找规律与数学建模启蒙", Difficulty: 3, Tags: []string{"数学", "思维"}},
			},
		},
		{
			Name: "语文 (少儿)", Description: "识字写字、古诗文背诵、阅读理解与看图写话/作文", Color: "#ef4444",
			Points: []struct {
				Name       string
				Summary    string
				Difficulty int
				Tags       []string
			}{
				{Name: "汉字词汇与成语积累", Summary: "字音字形、近反义词与常用成语", Difficulty: 1, Tags: []string{"语文", "基础"}},
				{Name: "古诗词与经典诵读", Summary: "必背古诗文理解、背诵与文化常识", Difficulty: 2, Tags: []string{"语文", "古诗"}},
				{Name: "阅读理解与写作表达", Summary: "段落大意提炼、观察日记与作文结构", Difficulty: 3, Tags: []string{"语文", "写作"}},
			},
		},
	},
	"adult_career": {
		{
			Name: "工作与专业领域", Description: "核心业务架构、项目复盘与工程实践", Color: "#0f766e",
			Points: []struct {
				Name       string
				Summary    string
				Difficulty int
				Tags       []string
			}{
				{Name: "核心业务架构与系统设计", Summary: "梳理核心业务流程、模块边界与稳定性设计", Difficulty: 3, Tags: []string{"工作", "架构"}},
				{Name: "工程效能与自动化实践", Summary: "代码质量、测试自动化与交付流水线", Difficulty: 2, Tags: []string{"工作", "工程"}},
				{Name: "项目复盘与技术规划", Summary: "关键问题定位、跨团队协作与方案沉淀", Difficulty: 3, Tags: []string{"工作", "复盘"}},
			},
		},
		{
			Name: "算法与前沿技术", Description: "算法数据结构、AI/大模型论文精读与底层原理", Color: "#6366f1",
			Points: []struct {
				Name       string
				Summary    string
				Difficulty int
				Tags       []string
			}{
				{Name: "经典算法与数据结构", Summary: "图论、动态规划与高频工程算法", Difficulty: 3, Tags: []string{"算法", "基础"}},
				{Name: "前沿论文与技术精读", Summary: "arXiv 最新论文跟踪与核心思想提炼", Difficulty: 4, Tags: []string{"算法", "论文"}},
			},
		},
		{
			Name: "职场与专业英语", Description: "BBC/外刊听力、技术文档读写与商务沟通", Color: "#0284c7",
			Points: []struct {
				Name       string
				Summary    string
				Difficulty int
				Tags       []string
			}{
				{Name: "BBC 英语新闻听力", Summary: "6 Minute English 精听、连读识别与速记", Difficulty: 2, Tags: []string{"英语", "听力"}},
				{Name: "英文技术文档与论文阅读", Summary: "快速抓取长难句主干与专业术语积累", Difficulty: 2, Tags: []string{"英语", "阅读"}},
				{Name: "商务英语写作与会议表达", Summary: "邮件撰写、技术演讲与跨文化沟通", Difficulty: 3, Tags: []string{"英语", "口语"}},
			},
		},
	},
}

func (s *service) ApplyTemplate(ctx context.Context, userID uint64, templateCode string) ([]DomainDTO, error) {
	presets, ok := presetTemplates[strings.TrimSpace(templateCode)]
	if !ok {
		return nil, ErrUnknownTemplate
	}
	var createdIDs []uint64
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		for idx, preset := range presets {
			d, err := s.repo.FindDomainByOwnerAndName(ctx, &userID, preset.Name)
			if err != nil {
				if !errors.Is(err, ErrDomainNotFound) {
					return err
				}
				d = &Domain{
					OwnerUserID: &userID,
					Name:        preset.Name,
					Description: preset.Description,
					Color:       preset.Color,
					SortOrder:   idx + 1,
				}
				if err := s.repo.CreateDomain(ctx, d); err != nil {
					return err
				}
			}
			createdIDs = append(createdIDs, d.ID)
			for _, pt := range preset.Points {
				if _, err := s.repo.FindPointByName(ctx, d.ID, pt.Name); errors.Is(err, ErrPointNotFound) {
					np := &Point{
						DomainID:   d.ID,
						Name:       pt.Name,
						Summary:    pt.Summary,
						Difficulty: pt.Difficulty,
						Tags:       JoinTags(pt.Tags),
						CreatedBy:  userID,
					}
					if err := s.repo.CreatePoint(ctx, np); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	_ = createdIDs
	return s.ListDomainsForUser(ctx, userID)
}

// ---- points ----

func (s *service) ListPoints(ctx context.Context, q PointQuery) ([]Point, int64, error) {
	return s.repo.ListPoints(ctx, PointFilter{
		DomainID: q.DomainID, DomainIDs: q.DomainIDs, ParentID: q.ParentID, Keyword: strings.TrimSpace(q.Keyword), Tag: strings.TrimSpace(q.Tag),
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
	if in.Images != nil {
		if !ValidImages(*in.Images) {
			return errs.ErrBadRequest.WithMessage("配图需要 HTTPS 地址、替代文字，且最多 6 张")
		}
		encoded, err := json.Marshal(*in.Images)
		if err != nil {
			return err
		}
		p.ImagesJSON = string(encoded)
	}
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

func VisiblePoint(ctx context.Context, svc Service, userID, pointID uint64) (*Point, error) {
	point, err := svc.GetPoint(ctx, pointID)
	if err != nil {
		return nil, err
	}
	domains, err := svc.ListDomainsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, domain := range domains {
		if domain.ID == point.DomainID {
			return point, nil
		}
	}
	return nil, errs.ErrNotFound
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

func (s *service) pointVisibility(ctx context.Context, userID, pointID uint64) (visible bool, owned bool, err error) {
	p, err := s.repo.FindPoint(ctx, pointID)
	if err != nil {
		return false, false, err
	}
	d, err := s.repo.FindDomain(ctx, p.DomainID)
	if err != nil {
		return false, false, err
	}
	visible = d.OwnerUserID == nil || *d.OwnerUserID == 0 || *d.OwnerUserID == userID
	owned = p.CreatedBy == userID || (d.OwnerUserID != nil && *d.OwnerUserID == userID)
	return visible, owned, nil
}

func (s *service) CreateUserRelation(ctx context.Context, userID uint64, isAdmin bool, in RelationInput) (*Relation, error) {
	if in.SourceID == in.TargetID {
		return nil, ErrSelfRelation
	}
	srcVis, srcOwn, err := s.pointVisibility(ctx, userID, in.SourceID)
	if err != nil {
		return nil, err
	}
	dstVis, dstOwn, err := s.pointVisibility(ctx, userID, in.TargetID)
	if err != nil {
		return nil, err
	}
	if !srcVis || !dstVis {
		return nil, ErrPointNotFound
	}
	if !isAdmin && !srcOwn && !dstOwn {
		return nil, errs.ErrForbidden.WithMessage("仅支持在个人专属知识点之间、或个人知识点与公共知识点之间建立关联")
	}
	return s.CreateRelation(ctx, in)
}

func (s *service) DeleteUserRelation(ctx context.Context, userID uint64, isAdmin bool, id uint64) error {
	rel, err := s.repo.FindRelationByID(ctx, id)
	if err != nil {
		return err
	}
	srcVis, srcOwn, err := s.pointVisibility(ctx, userID, rel.SourceID)
	if err != nil {
		return err
	}
	dstVis, dstOwn, err := s.pointVisibility(ctx, userID, rel.TargetID)
	if err != nil {
		return err
	}
	if !srcVis || !dstVis {
		return ErrRelationNotFound
	}
	if !isAdmin && !srcOwn && !dstOwn {
		return errs.ErrForbidden.WithMessage("仅支持删除涉及个人专属知识点的关联关系")
	}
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
