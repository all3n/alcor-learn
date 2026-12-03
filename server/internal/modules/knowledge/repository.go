package knowledge

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/all3n/alcor-learn/server/internal/database"
	"github.com/all3n/alcor-learn/server/internal/pkg/errs"
	"github.com/all3n/alcor-learn/server/internal/pkg/httpx"
)

// PointFilter narrows point listings.
type PointFilter struct {
	DomainID  uint64
	DomainIDs []uint64
	ParentID  *uint64
	Keyword   string
	Tag       string
}

// RelationFilter narrows relation listings.
type RelationFilter struct {
	PointID uint64 // either endpoint
	Type    string
}

// Repository persists the knowledge structure.
type Repository interface {
	// Domains
	CreateDomain(ctx context.Context, d *Domain) error
	SaveDomain(ctx context.Context, d *Domain) error
	DeleteDomain(ctx context.Context, id uint64) error
	FindDomain(ctx context.Context, id uint64) (*Domain, error)
	FindDomainByName(ctx context.Context, name string) (*Domain, error)
	FindDomainByOwnerAndName(ctx context.Context, ownerUserID *uint64, name string) (*Domain, error)
	ListDomains(ctx context.Context) ([]Domain, error)
	ListDomainsForUser(ctx context.Context, userID uint64) ([]Domain, error)
	CountPointsByDomain(ctx context.Context) (map[uint64]int64, error)

	// Points
	CreatePoint(ctx context.Context, p *Point) error
	SavePoint(ctx context.Context, p *Point) error
	DeletePoint(ctx context.Context, id uint64) error
	FindPoint(ctx context.Context, id uint64) (*Point, error)
	FindPointByName(ctx context.Context, domainID uint64, name string) (*Point, error)
	ListPoints(ctx context.Context, f PointFilter, page httpx.PageQuery) ([]Point, int64, error)
	AllPoints(ctx context.Context, domainID uint64) ([]Point, error)
	CountPoints(ctx context.Context) (int64, error)
	CountExistingPoints(ctx context.Context, ids []uint64) (int64, error)

	// Relations
	CreateRelation(ctx context.Context, r *Relation) error
	DeleteRelation(ctx context.Context, id uint64) error
	FindRelationByID(ctx context.Context, id uint64) (*Relation, error)
	FindRelation(ctx context.Context, sourceID, targetID uint64, typ string) (*Relation, error)
	ListRelations(ctx context.Context, f RelationFilter) ([]Relation, error)
	CountRelations(ctx context.Context) (int64, error)
}

// Not-found errors.
var (
	ErrDomainNotFound   = errs.ErrNotFound.WithMessage("知识领域不存在")
	ErrPointNotFound    = errs.ErrNotFound.WithMessage("知识点不存在")
	ErrRelationNotFound = errs.ErrNotFound.WithMessage("知识关系不存在")
)

type gormRepository struct{ db *gorm.DB }

// NewRepository returns a GORM-backed Repository.
func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

func mapNotFound(err, nf error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nf
	}
	return err
}

func deleteByID(db *gorm.DB, model any, id uint64, nf error) error {
	res := db.Delete(model, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return nf
	}
	return nil
}

// ---- domains ----

func (r *gormRepository) CreateDomain(ctx context.Context, d *Domain) error {
	return r.conn(ctx).Create(d).Error
}

func (r *gormRepository) SaveDomain(ctx context.Context, d *Domain) error {
	return r.conn(ctx).Save(d).Error
}

func (r *gormRepository) DeleteDomain(ctx context.Context, id uint64) error {
	return deleteByID(r.conn(ctx), &Domain{}, id, ErrDomainNotFound)
}

func (r *gormRepository) FindDomain(ctx context.Context, id uint64) (*Domain, error) {
	var d Domain
	if err := r.conn(ctx).First(&d, id).Error; err != nil {
		return nil, mapNotFound(err, ErrDomainNotFound)
	}
	return &d, nil
}

func (r *gormRepository) FindDomainByName(ctx context.Context, name string) (*Domain, error) {
	return r.FindDomainByOwnerAndName(ctx, nil, name)
}

func (r *gormRepository) FindDomainByOwnerAndName(ctx context.Context, ownerUserID *uint64, name string) (*Domain, error) {
	var d Domain
	q := r.conn(ctx).Where("name = ?", name)
	if ownerUserID == nil || *ownerUserID == 0 {
		q = q.Where("owner_user_id IS NULL OR owner_user_id = 0")
	} else {
		q = q.Where("owner_user_id = ?", *ownerUserID)
	}
	if err := q.First(&d).Error; err != nil {
		return nil, mapNotFound(err, ErrDomainNotFound)
	}
	return &d, nil
}

func (r *gormRepository) ListDomains(ctx context.Context) ([]Domain, error) {
	var ds []Domain
	err := r.conn(ctx).Order("sort_order ASC, id ASC").Find(&ds).Error
	return ds, err
}

func (r *gormRepository) ListDomainsForUser(ctx context.Context, userID uint64) ([]Domain, error) {
	var ds []Domain
	q := r.conn(ctx)
	if userID != 0 {
		q = q.Where("owner_user_id IS NULL OR owner_user_id = 0 OR owner_user_id = ?", userID)
	}
	err := q.Order("sort_order ASC, id ASC").Find(&ds).Error
	return ds, err
}

func (r *gormRepository) CountPointsByDomain(ctx context.Context) (map[uint64]int64, error) {
	var rows []struct {
		DomainID uint64
		N        int64
	}
	if err := r.conn(ctx).Model(&Point{}).Select("domain_id, COUNT(*) AS n").Group("domain_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint64]int64, len(rows))
	for _, row := range rows {
		out[row.DomainID] = row.N
	}
	return out, nil
}

// ---- points ----

func (r *gormRepository) CreatePoint(ctx context.Context, p *Point) error {
	return r.conn(ctx).Create(p).Error
}

func (r *gormRepository) SavePoint(ctx context.Context, p *Point) error {
	return r.conn(ctx).Save(p).Error
}

func (r *gormRepository) DeletePoint(ctx context.Context, id uint64) error {
	return deleteByID(r.conn(ctx), &Point{}, id, ErrPointNotFound)
}

func (r *gormRepository) FindPoint(ctx context.Context, id uint64) (*Point, error) {
	var p Point
	if err := r.conn(ctx).First(&p, id).Error; err != nil {
		return nil, mapNotFound(err, ErrPointNotFound)
	}
	return &p, nil
}

func (r *gormRepository) FindPointByName(ctx context.Context, domainID uint64, name string) (*Point, error) {
	var p Point
	if err := r.conn(ctx).Where("domain_id = ? AND name = ?", domainID, name).First(&p).Error; err != nil {
		return nil, mapNotFound(err, ErrPointNotFound)
	}
	return &p, nil
}

func (r *gormRepository) pointScope(ctx context.Context, f PointFilter) *gorm.DB {
	q := r.conn(ctx).Model(&Point{})
	if f.DomainID != 0 {
		q = q.Where("domain_id = ?", f.DomainID)
	} else if len(f.DomainIDs) > 0 {
		q = q.Where("domain_id IN ?", f.DomainIDs)
	}
	if f.ParentID != nil {
		q = q.Where("parent_id = ?", *f.ParentID)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("name LIKE ? OR summary LIKE ?", kw, kw)
	}
	if f.Tag != "" {
		// Tags are stored as "a,b,c": match whole entries only. Avoid string
		// concatenation operators, which differ between SQLite/Postgres and MySQL.
		t := f.Tag
		q = q.Where("tags = ? OR tags LIKE ? OR tags LIKE ? OR tags LIKE ?", t, t+",%", "%,"+t, "%,"+t+",%")
	}
	return q
}

func (r *gormRepository) ListPoints(ctx context.Context, f PointFilter, page httpx.PageQuery) ([]Point, int64, error) {
	var total int64
	if err := r.pointScope(ctx, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var ps []Point
	err := r.pointScope(ctx, f).Order("domain_id ASC, id ASC").Offset(page.Offset()).Limit(page.Limit()).Find(&ps).Error
	return ps, total, err
}

func (r *gormRepository) AllPoints(ctx context.Context, domainID uint64) ([]Point, error) {
	var ps []Point
	q := r.conn(ctx).Select("id, domain_id, parent_id, name, difficulty, created_by")
	if domainID != 0 {
		q = q.Where("domain_id = ?", domainID)
	}
	err := q.Order("id ASC").Find(&ps).Error
	return ps, err
}

func (r *gormRepository) CountPoints(ctx context.Context) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&Point{}).Count(&n).Error
	return n, err
}

func (r *gormRepository) CountExistingPoints(ctx context.Context, ids []uint64) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&Point{}).Where("id IN ?", ids).Count(&n).Error
	return n, err
}

// ---- relations ----

func (r *gormRepository) CreateRelation(ctx context.Context, rel *Relation) error {
	return r.conn(ctx).Create(rel).Error
}

func (r *gormRepository) DeleteRelation(ctx context.Context, id uint64) error {
	return deleteByID(r.conn(ctx), &Relation{}, id, ErrRelationNotFound)
}

func (r *gormRepository) FindRelationByID(ctx context.Context, id uint64) (*Relation, error) {
	var rel Relation
	if err := r.conn(ctx).First(&rel, id).Error; err != nil {
		return nil, mapNotFound(err, ErrRelationNotFound)
	}
	return &rel, nil
}

func (r *gormRepository) FindRelation(ctx context.Context, sourceID, targetID uint64, typ string) (*Relation, error) {
	var rel Relation
	err := r.conn(ctx).Where("source_id = ? AND target_id = ? AND type = ?", sourceID, targetID, typ).First(&rel).Error
	if err != nil {
		return nil, mapNotFound(err, ErrRelationNotFound)
	}
	return &rel, nil
}

func (r *gormRepository) ListRelations(ctx context.Context, f RelationFilter) ([]Relation, error) {
	q := r.conn(ctx).Model(&Relation{})
	if f.PointID != 0 {
		q = q.Where("source_id = ? OR target_id = ?", f.PointID, f.PointID)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	var rels []Relation
	err := q.Order("id ASC").Find(&rels).Error
	return rels, err
}

func (r *gormRepository) CountRelations(ctx context.Context) (int64, error) {
	var n int64
	err := r.conn(ctx).Model(&Relation{}).Count(&n).Error
	return n, err
}
