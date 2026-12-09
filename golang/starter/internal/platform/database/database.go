// Package database opens PostgreSQL through GORM.
package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const connectTimeout = 60 * time.Second

// Connect opens GORM and pings it with exponential backoff, so the API can
// start before PostgreSQL is ready (normal in Compose and Kubernetes).
// SQL errors and slow queries (over 200ms) go to the JSON log; a missing
// row is normal and isn't logged.
func Connect(ctx context.Context, databaseURL string, maxConns int) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		DisableAutomaticPing: true, // we ping below, with retries
		Logger: logger.NewSlogLogger(slog.Default(), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		}),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(maxConns)
	sqlDB.SetMaxIdleConns(maxConns)

	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	backoff := 500 * time.Millisecond
	for attempt := 1; ; attempt++ {
		err := sqlDB.PingContext(ctx)
		if err == nil {
			return db, nil
		}
		slog.Warn("database not ready, retrying", "attempt", attempt, "retry_in", backoff.String(), "err", err)

		select {
		case <-ctx.Done():
			sqlDB.Close()
			return nil, fmt.Errorf("database unreachable after %s: %w", connectTimeout, err)
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 5*time.Second)
	}
}
