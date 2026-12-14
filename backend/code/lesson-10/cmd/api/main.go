// Command api is the HTTP API of the shop.
//
//	go run ./cmd/api            migrate (if AUTO_MIGRATE) and serve
//	go run ./cmd/api -migrate   only apply migrations, then exit
//	go run ./cmd/api -reset     dev only: drop every table, migrate again, exit
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"shopapi/internal/auth"
	"shopapi/internal/config"
	"shopapi/internal/info"
	"shopapi/internal/platform/database"
	"shopapi/internal/platform/mail"
	"shopapi/internal/platform/migrate"
	"shopapi/internal/server"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "apply migrations, then exit")
	reset := flag.Bool("reset", false, "dev only: drop every table, apply migrations again, then exit")
	flag.Parse()

	// One JSON object per log line: easy to search, filter and ship to a
	// log system later.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(*migrateOnly, *reset); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run does the real work and returns an error instead of exiting, so every
// failure ends in one place above.
func run(migrateOnly, reset bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if reset {
		if cfg.Env != "dev" {
			return errors.New("-reset only works with APP_ENV=dev")
		}
		if err := migrate.Reset(ctx, db); err != nil {
			return err
		}
	}
	if migrateOnly || reset || cfg.AutoMigrate {
		if err := migrate.Run(ctx, db, auth.OwnerSeeder(cfg.OwnerEmail, cfg.OwnerPassword)); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if migrateOnly || reset {
		return nil
	}

	// Build each module and hand it what it needs.
	infoModule := info.NewHandler(cfg.Env)
	authService := auth.NewService(db, auth.Config{
		JWTSecret:  []byte(cfg.JWTSecret),
		AccessTTL:  cfg.AccessTTL,
		RefreshTTL: cfg.RefreshTTL,
		BaseURL:    cfg.BaseURL,

		Origins:      cfg.CORSOrigins,
		CookieSecure: cfg.CookieSecure,
	}, mail.Console{From: cfg.MailFrom, Out: os.Stdout})
	authModule := auth.NewHandler(authService)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(sqlDB.PingContext, cfg.CORSOrigins, infoModule, authModule),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("server listening", "addr", "http://"+cfg.Addr, "env", cfg.Env)
	return srv.ListenAndServe()
}
