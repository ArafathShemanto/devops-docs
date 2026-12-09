// Package config loads and validates the backend's environment variables.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds the runtime settings of the API server.
type Config struct {
	Port            string
	AppVersion      string
	DatabaseURL     string // assembled from the DB_* variables
	DBMaxConns      int32
	AutoMigrate     bool
	ShutdownDelay   time.Duration
	ShutdownTimeout time.Duration
	JWTSecret       string
	JWTTTL          time.Duration
	AdminEmail      string
	AdminPassword   string
	DocsEnabled     bool
}

var sslModes = []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}

// Load reads the environment, applies defaults and reports every invalid
// or missing variable at once.
func Load() (Config, error) {
	// A .env file next to the binary fills in what the real environment
	// doesn't set. Real variables always win, and no .env is fine too.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	var errs []error

	required := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
		return v
	}
	port := func(key, def string) string {
		v := getenv(key, def)
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 65535 {
			errs = append(errs, fmt.Errorf("%s must be a port number, got %q", key, v))
		}
		return v
	}
	duration := func(key, def string) time.Duration {
		v := getenv(key, def)
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			errs = append(errs, fmt.Errorf("%s must be a duration like 15s, got %q", key, v))
		}
		return d
	}

	cfg := Config{
		Port:            port("PORT", "8080"),
		AppVersion:      os.Getenv("APP_VERSION"), // empty: main uses the build version
		ShutdownDelay:   duration("SHUTDOWN_DELAY", "5s"),
		ShutdownTimeout: duration("SHUTDOWN_TIMEOUT", "15s"),
	}

	cfg.JWTSecret = required("JWT_SECRET")
	if cfg.JWTSecret != "" && len(cfg.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	cfg.JWTTTL = duration("JWT_TTL", "12h")
	cfg.AdminEmail = getenv("ADMIN_EMAIL", "admin@example.com")
	cfg.AdminPassword = required("ADMIN_PASSWORD")
	if cfg.AdminPassword != "" && len(cfg.AdminPassword) < 8 {
		errs = append(errs, errors.New("ADMIN_PASSWORD must be at least 8 characters"))
	}

	docs, err := strconv.ParseBool(getenv("DOCS_ENABLED", "false"))
	if err != nil {
		errs = append(errs, errors.New("DOCS_ENABLED must be true or false"))
	}
	cfg.DocsEnabled = docs

	maxConns, err := strconv.ParseInt(getenv("DB_MAX_CONNS", "5"), 10, 32)
	if err != nil || maxConns < 1 {
		errs = append(errs, errors.New("DB_MAX_CONNS must be a positive integer"))
	}
	cfg.DBMaxConns = int32(maxConns)

	cfg.AutoMigrate, err = strconv.ParseBool(getenv("AUTO_MIGRATE", "true"))
	if err != nil {
		errs = append(errs, errors.New("AUTO_MIGRATE must be true or false"))
	}

	host := required("DB_HOST")
	dbPort := port("DB_PORT", "5432")
	user := required("DB_USER")
	password := required("DB_PASSWORD")
	name := required("DB_NAME")
	sslMode := getenv("DB_SSLMODE", "disable")
	if !slices.Contains(sslModes, sslMode) {
		errs = append(errs, fmt.Errorf("DB_SSLMODE must be one of %v, got %q", sslModes, sslMode))
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration:\n%w", err)
	}

	// url.URL escapes special characters in the password.
	cfg.DatabaseURL = (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, dbPort),
		Path:     "/" + name,
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}).String()

	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
