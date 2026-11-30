package plugins

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/all3n/alcor-learn/server/internal/database"
)

type Repository interface {
	GetInstallation(context.Context, string) (Installation, error)
	ListInstallations(context.Context) ([]Installation, error)
	SaveInstallation(context.Context, *Installation) error
	DeleteInstallation(context.Context, string) error
	GetVersion(context.Context, string, string) (VersionRecord, error)
	ListVersions(context.Context, string) ([]VersionRecord, error)
	CreateVersion(context.Context, *VersionRecord) error
	DeleteVersions(context.Context, string) error
	GetPermission(context.Context, string, string) (PermissionRecord, error)
	SavePermission(context.Context, *PermissionRecord) error
	DeletePermissions(context.Context, string) error
	CreateOperation(context.Context, *Operation) error
	ListOperations(context.Context, string, int) ([]Operation, error)
	CountChannelReferences(context.Context, string) (int64, error)
}

type gormRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository                  { return &gormRepository{db: db} }
func (r *gormRepository) conn(ctx context.Context) *gorm.DB { return database.Conn(ctx, r.db) }

func (r *gormRepository) GetInstallation(ctx context.Context, id string) (Installation, error) {
	var value Installation
	err := r.conn(ctx).First(&value, "plugin_id = ?", id).Error
	return value, err
}
func (r *gormRepository) ListInstallations(ctx context.Context) ([]Installation, error) {
	var values []Installation
	err := r.conn(ctx).Order("plugin_id ASC").Find(&values).Error
	return values, err
}
func (r *gormRepository) SaveInstallation(ctx context.Context, value *Installation) error {
	return r.conn(ctx).Save(value).Error
}
func (r *gormRepository) DeleteInstallation(ctx context.Context, id string) error {
	return r.conn(ctx).Delete(&Installation{}, "plugin_id = ?", id).Error
}
func (r *gormRepository) GetVersion(ctx context.Context, id, version string) (VersionRecord, error) {
	var value VersionRecord
	err := r.conn(ctx).First(&value, "plugin_id = ? AND version = ?", id, version).Error
	return value, err
}
func (r *gormRepository) ListVersions(ctx context.Context, id string) ([]VersionRecord, error) {
	var values []VersionRecord
	err := r.conn(ctx).Where("plugin_id = ?", id).Order("installed_at DESC").Find(&values).Error
	return values, err
}
func (r *gormRepository) CreateVersion(ctx context.Context, value *VersionRecord) error {
	return r.conn(ctx).Create(value).Error
}
func (r *gormRepository) DeleteVersions(ctx context.Context, id string) error {
	return r.conn(ctx).Delete(&VersionRecord{}, "plugin_id = ?", id).Error
}
func (r *gormRepository) GetPermission(ctx context.Context, id, version string) (PermissionRecord, error) {
	var value PermissionRecord
	err := r.conn(ctx).First(&value, "plugin_id = ? AND version = ?", id, version).Error
	return value, err
}
func (r *gormRepository) SavePermission(ctx context.Context, value *PermissionRecord) error {
	return r.conn(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(value).Error
}
func (r *gormRepository) DeletePermissions(ctx context.Context, id string) error {
	return r.conn(ctx).Delete(&PermissionRecord{}, "plugin_id = ?", id).Error
}
func (r *gormRepository) CreateOperation(ctx context.Context, value *Operation) error {
	return r.conn(ctx).Create(value).Error
}
func (r *gormRepository) ListOperations(ctx context.Context, id string, limit int) ([]Operation, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var values []Operation
	err := r.conn(ctx).Where("plugin_id = ?", id).Order("started_at DESC, id DESC").Limit(limit).Find(&values).Error
	return values, err
}
func (r *gormRepository) CountChannelReferences(ctx context.Context, id string) (int64, error) {
	var count int64
	err := r.conn(ctx).Table("content_channels").Where("plugin_id = ?", id).Count(&count).Error
	return count, err
}
