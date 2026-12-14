// Package database opens PostgreSQL through GORM.
package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const connectTimeout = 30 * time.Second

// Connect opens the database and waits until it answers.
//
// If PostgreSQL is not up yet (connection refused), it tries again with a
// growing pause, for up to 30 seconds. If PostgreSQL answers with an error
// (wrong password, no such database), trying again can't help, so it
// stops at once and says why.
func Connect(ctx context.Context, databaseURL string, maxConns int) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		DisableAutomaticPing: true, // we ping below, with retries
		TranslateError:       true, // duplicate key -> gorm.ErrDuplicatedKey
		Logger: logger.NewSlogLogger(slog.Default(), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			// Log the SQL with $1, $2 instead of the values: values can be
			// password hashes, emails, tokens. They don't belong in a log.
			ParameterizedQueries: true,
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
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			sqlDB.Close()
			return nil, fmt.Errorf("database refused us: %w", err)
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
