// Package config reads the app's settings from environment variables.
// A .env file fills in whatever the real environment doesn't set.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"github.com/joho/godotenv"
)

// Config holds every setting the app needs. main reads it once at start
// and hands the parts each module needs to that module.
type Config struct {
	Addr string // HTTP_ADDR: where the server listens
	Env  string // APP_ENV: dev or prod
}

var envs = []string{"dev", "prod"}

// Load reads the environment and reports every bad or missing value at once,
// so you fix them all in one go instead of one per restart.
func Load() (Config, error) {
	// A missing .env is fine; a broken one is not.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	var errs []error
	cfg := Config{
		Addr: getenv("HTTP_ADDR", "localhost:8095"),
		Env:  getenv("APP_ENV", "dev"),
	}
	if !slices.Contains(envs, cfg.Env) {
		errs = append(errs, fmt.Errorf("APP_ENV must be one of %v, got %q", envs, cfg.Env))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration:\n%w", err)
	}
	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
