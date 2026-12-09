// Package migrate brings the database schema up to date with goose, then
// runs the seeders.
package migrate

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"gorm.io/gorm"

	"starter/migrations"
)

// seedLockID is an arbitrary constant shared by every replica.
const seedLockID int64 = 727_001

// Seeder fills a table with starting data. It runs on every start, so it
// must check first and do nothing when the data is already there.
type Seeder func(tx *gorm.DB) error

// Run applies every pending migration in order, then the seeders. Replicas
// that start together take turns: goose holds a PostgreSQL advisory lock
// while it migrates, and the seeders run under another one.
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
