// Package migration owns the versioned database schema.
//
// Rules (see specs/tasks/0001-project-initialization/design.md):
//   - Every schema change is a new file mYYYYMMDD_NNNN_<name>.go appended to
//     the list in all(). Never edit a migration that has shipped.
//   - Migrations use their own snapshot structs, never the live module models,
//     so later model changes cannot alter history.
//   - Only use GORM Migrator APIs (or per-dialect SQL guarded by
//     tx.Dialector.Name()) so every supported database works.
package migration

import (
	"context"
	"fmt"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// TableName is the bookkeeping table for applied migrations.
const TableName = "schema_migrations"

// all returns every migration in order.
func all() []*gormigrate.Migration {
	return []*gormigrate.Migration{
		m20261130_0001Init(),
		m20261130_0002PluginsContent(),
		m20261130_0003UserProfilesFamily(),
		m20261130_0004LanguageLearning(),
		m20261130_0005AIArtifacts(),
		m20261201_0006KnowledgeStudy(),
		m20261201_0007TargetedAIPlans(),
		m20261201_0008LanguageSpeech(),
		m20261201_0009VocabBooksAndTags(),
		m20261202_0010ChinaTextbooks(),
		m20261202_0011English1000h(),
	}
}

// Migrator runs schema migrations.
type Migrator struct {
	db *gorm.DB
	gm *gormigrate.Gormigrate
}

// New returns a Migrator for db.
func New(db *gorm.DB) *Migrator {
	opts := &gormigrate.Options{
		TableName:                 TableName,
		IDColumnName:              "id",
		IDColumnSize:              255,
		UseTransaction:            db.Dialector.Name() != "mysql", // MySQL DDL is not transactional
		ValidateUnknownMigrations: true,
	}
	return &Migrator{db: db, gm: gormigrate.New(db, opts, all())}
}

// Up applies all pending migrations.
func (m *Migrator) Up() error { return m.gm.Migrate() }

// UpTo applies migrations up to and including id.
func (m *Migrator) UpTo(id string) error { return m.gm.MigrateTo(id) }

// Down rolls back the most recent migration.
func (m *Migrator) Down() error { return m.gm.RollbackLast() }

// DownTo rolls back until id is the last applied migration.
func (m *Migrator) DownTo(id string) error { return m.gm.RollbackTo(id) }

// Status describes one migration.
type Status struct {
	ID        string
	Applied   bool
	AppliedAt *time.Time
}

// Status lists every known migration and whether it is applied.
func (m *Migrator) Status(ctx context.Context) ([]Status, error) {
	applied := map[string]bool{}
	if m.db.Migrator().HasTable(TableName) {
		var ids []string
		if err := m.db.WithContext(ctx).Table(TableName).Pluck("id", &ids).Error; err != nil {
			return nil, fmt.Errorf("read %s: %w", TableName, err)
		}
		for _, id := range ids {
			applied[id] = true
		}
	}
	list := all()
	out := make([]Status, 0, len(list))
	for _, mg := range list {
		out = append(out, Status{ID: mg.ID, Applied: applied[mg.ID]})
	}
	return out, nil
}
