// Command api serves the HTTP API.
//
// Run with -migrate to apply the migrations and seed data, then exit (useful
// as a Kubernetes Job or initContainer).
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"starter/internal/auth"
	"starter/internal/config"
	"starter/internal/platform/database"
	"starter/internal/platform/migrate"
	"starter/internal/server"
	"starter/internal/task"
)

// version is stamped in at build time:
//
//	go build -ldflags "-X main.version=1.0.0" ./cmd/api
var version = "dev"

// The comments below are read by swag init to build the API docs.
//
//	@title						Starter API
//	@version					1.0
//	@description				Admin login and a sample task module.
//	@BasePath					/
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Type "Bearer " and then the token from POST /api/auth/login.
func main() {
	migrateOnly := flag.Bool("migrate", false, "apply migrations and seed data, then exit")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(*migrateOnly); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(migrateOnly bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.AppVersion = cmp.Or(cfg.AppVersion, version) // APP_VERSION wins if set

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL, int(cfg.DBMaxConns))
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if migrateOnly || cfg.AutoMigrate {
		if err := migrate.Run(ctx, db, auth.SeedAdmin(cfg.AdminEmail, cfg.AdminPassword)); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if migrateOnly {
		return nil
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	// Every module is built the same way: repository -> service -> handler.
	authSvc := auth.NewService(auth.NewRepository(db), cfg.JWTSecret, cfg.JWTTTL)
	admin := authSvc.RequireAdmin

	logins := auth.NewHandler(authSvc)
	tasks := task.NewHandler(task.NewService(task.NewRepository(db)), admin)
	// A new module: build it like tasks above and add it to this list.

	modules := []server.Module{logins, tasks}
	if cfg.DocsEnabled {
		modules = append(modules, server.Docs()) // Swagger UI at /docs/
	}
	h := server.New(sqlDB.PingContext, hostname, cfg.AppVersion, modules...)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "port", cfg.Port, "version", cfg.AppVersion, "hostname", hostname)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("server: %w", err)
	case <-ctx.Done():
	}
	stop() // a second Ctrl+C / SIGTERM now kills the process immediately

	// Fail readiness first and keep serving for SHUTDOWN_DELAY, so Kubernetes
	// has time to remove this pod from the Service endpoints before we stop
	// accepting connections.
	slog.Info("shutdown started, marked not ready", "delay", cfg.ShutdownDelay.String())
	h.MarkNotReady()
	time.Sleep(cfg.ShutdownDelay)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	slog.Info("server stopped")
	return nil
}
