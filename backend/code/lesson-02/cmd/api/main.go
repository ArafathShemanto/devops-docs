// Command api is the HTTP API of the shop.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"shopapi/internal/config"
	"shopapi/internal/info"
	"shopapi/internal/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run does the real work and returns an error instead of exiting, so every
// failure ends in one place above.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Build each module and hand it what it needs.
	infoModule := info.NewHandler(cfg.Env)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(infoModule),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("server listening", "addr", "http://"+cfg.Addr, "env", cfg.Env)
	return srv.ListenAndServe()
}
