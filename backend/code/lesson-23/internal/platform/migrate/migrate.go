// Package migrate brings the database up to date with goose, then runs the
// seeders (code that adds starting data).
package migrate

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
	"gorm.io/gorm"

	"shopapi/migrations"
)

// seedLockID is any fixed number; every copy of the app uses the same one.
const seedLockID int64 = 727_001

// Seeder adds starting data. It runs on every start, so it must check first
// and do nothing when the data is already there.
type Seeder func(tx *gorm.DB) error

// Run applies every migration the database hasn't seen yet, in number
// order, then the seeders. goose remembers what it applied in the
// goose_db_version table. Two copies of the app starting together take
// turns: each step holds a PostgreSQL lock.
func Run(ctx context.Context, db *gorm.DB, seeders ...Seeder) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS,
		goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, r := range results {
		slog.Info("migration applied", "file", r.Source.Path, "duration", r.Duration.String())
	}
	version, err := provider.GetDBVersion(ctx)
	if err != nil {
		return err
	}
	slog.Info("database schema ready", "version", version)

	// The job queue's own tables (river_job, ...) come from River's
	// migrator (Lesson 23). Like goose, it applies only what is missing.
	migrator, err := rivermigrate.New(riverdatabasesql.New(sqlDB), nil)
	if err != nil {
		return err
	}
	res, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("apply river migrations: %w", err)
	}
	for _, v := range res.Versions {
		slog.Info("river migration applied", "version", v.Version, "name", v.Name)
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", seedLockID).Error; err != nil {
			return fmt.Errorf("acquire seed lock: %w", err)
		}
		for _, seed := range seeders {
			if err := seed(tx); err != nil {
				return fmt.Errorf("seed: %w", err)
			}
		}
		return nil
	})
}

// Reset deletes every table and its data, so the next Run starts from an
// empty database. Only for development: main allows it only when
// APP_ENV=dev.
func Reset(ctx context.Context, db *gorm.DB) error {
	err := db.WithContext(ctx).Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public;").Error
	if err != nil {
		return fmt.Errorf("reset database: %w", err)
	}
	slog.Warn("database reset: every table was dropped")
	return nil
}
