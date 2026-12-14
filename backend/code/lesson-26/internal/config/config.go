// Package config reads the app's settings from environment variables.
// A .env file fills in whatever the real environment doesn't set.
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
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every setting the app needs. main reads it once at start
// and hands the parts each module needs to that module.
type Config struct {
	Addr        string // HTTP_ADDR: where the server listens
	Env         string // APP_ENV: dev or prod
	DatabaseURL string // built from the DB_* variables
	DBMaxConns  int
	AutoMigrate bool // AUTO_MIGRATE: apply new migrations on every start

	// The first owner, made on start when the shop has none (Lesson 6).
	OwnerEmail    string // OWNER_EMAIL
	OwnerPassword string // OWNER_PASSWORD

	// Login tokens (Lesson 7).
	JWTSecret  string        // JWT_SECRET: signs access tokens, 32+ characters
	AccessTTL  time.Duration // ACCESS_TTL: how long an access token works
	RefreshTTL time.Duration // REFRESH_TTL: how long a refresh token works

	// Email (Lesson 9).
	BaseURL  string // APP_BASE_URL: the website; links in emails point there
	MailFrom string // MAIL_FROM: the sender of every email
	// MAIL_OUTBOX_FILE: development only. Every email is also added to this
	// file as one JSON line (Lesson 26: scripts/demo.ps1 reads links there).
	MailOutboxFile string

	// Browsers (Lesson 10).
	CORSOrigins  []string // CORS_ORIGINS: websites that may call the API, comma separated
	CookieSecure bool     // COOKIE_SECURE: send the refresh cookie over HTTPS only

	// Demo accounts for -seed-demo (Lesson 11).
	DemoPassword string // DEMO_PASSWORD

	// Uploaded images (Lesson 16).
	UploadDir string // UPLOAD_DIR: the folder they are kept in
	UploadURL string // UPLOAD_URL: where browsers fetch them, ends in /uploads

	// Payments (Lesson 20).
	PaymentGatewayURL string // PAYMENT_GATEWAY_URL: the gateway's server (fakepay in development)
	PaymentStoreID    string // PAYMENT_STORE_ID: who the shop is at the gateway
	PaymentSecret     string // PAYMENT_SECRET: shared with the gateway; signs messages both ways
	PublicAPIURL      string // PUBLIC_API_URL: where the gateway can reach this API

	// Cache (Lesson 21).
	RedisURL string        // REDIS_URL: empty = keep the cache in memory
	CacheTTL time.Duration // CACHE_TTL: how long a kept product list lives

	// Rate limits (Lesson 22).
	TrustProxy bool // TRUST_PROXY: read the caller's address from X-Forwarded-For
	RateLimits bool // RATE_LIMITS: false turns them off (a load test from one PC)

	// Background jobs (Lesson 23).
	RunWorkers      bool          // RUN_WORKERS: this process also does the jobs
	OrderPaymentTTL time.Duration // ORDER_PAYMENT_TTL: an unpaid order is cancelled after this
	SMTPHost        string        // SMTP_HOST: empty = print emails in the terminal
	SMTPPort        int           // SMTP_PORT
	SMTPUser        string        // SMTP_USER
	SMTPPassword    string        // SMTP_PASSWORD

	// Security headers (Lesson 24).
	HSTS bool // HSTS_ENABLED: tell browsers to use HTTPS only (when the API is behind HTTPS)

	// Metrics and shutdown (Lesson 25).
	MetricsAddr   string        // METRICS_ADDR: where GET /metrics listens, for Prometheus
	ShutdownDelay time.Duration // SHUTDOWN_DELAY: after Ctrl+C, keep serving this long with /readyz at 503

	// API docs (Lesson 26).
	DocsEnabled bool // DOCS_ENABLED: serve the Swagger page at /docs/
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
	required := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
		return v
	}
	number := func(key, def string) int {
		v := getenv(key, def)
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			errs = append(errs, fmt.Errorf("%s must be a positive number, got %q", key, v))
		}
		return n
	}
	boolean := func(key, def string) bool {
		v := getenv(key, def)
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be true or false, got %q", key, v))
		}
		return b
	}

	duration := func(key, def string) time.Duration {
		v := getenv(key, def)
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("%s must be a duration like 60s, 15m or 168h, got %q", key, v))
		}
		return d
	}

	cfg := Config{
		Addr:        getenv("HTTP_ADDR", "localhost:8095"),
		Env:         getenv("APP_ENV", "dev"),
		DBMaxConns:  number("DB_MAX_CONNS", "5"),
		AutoMigrate: boolean("AUTO_MIGRATE", "true"),
		JWTSecret:   required("JWT_SECRET"),
		AccessTTL:   duration("ACCESS_TTL", "15m"),
		RefreshTTL:  duration("REFRESH_TTL", "168h"),
		BaseURL:     strings.TrimRight(getenv("APP_BASE_URL", "http://localhost:3000"), "/"),
		MailFrom:    getenv("MAIL_FROM", "Shop <no-reply@shop.test>"),

		MailOutboxFile: os.Getenv("MAIL_OUTBOX_FILE"),

		CookieSecure: boolean("COOKIE_SECURE", "false"),
		DemoPassword: os.Getenv("DEMO_PASSWORD"),

		UploadDir: getenv("UPLOAD_DIR", "uploads"),
		UploadURL: strings.TrimRight(getenv("UPLOAD_URL", "http://localhost:8095/uploads"), "/"),

		PaymentGatewayURL: strings.TrimRight(getenv("PAYMENT_GATEWAY_URL", "http://localhost:8096"), "/"),
		PaymentStoreID:    getenv("PAYMENT_STORE_ID", "shopdemo"),
		PaymentSecret:     required("PAYMENT_SECRET"),
		PublicAPIURL:      strings.TrimRight(getenv("PUBLIC_API_URL", "http://localhost:8095"), "/"),

		RedisURL: os.Getenv("REDIS_URL"),
		CacheTTL: duration("CACHE_TTL", "60s"),

		TrustProxy: boolean("TRUST_PROXY", "false"),
		RateLimits: boolean("RATE_LIMITS", "true"),

		RunWorkers:      boolean("RUN_WORKERS", "true"),
		OrderPaymentTTL: duration("ORDER_PAYMENT_TTL", "30m"),
		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPPort:        number("SMTP_PORT", "587"),
		SMTPUser:        os.Getenv("SMTP_USER"),
		SMTPPassword:    os.Getenv("SMTP_PASSWORD"),

		HSTS: boolean("HSTS_ENABLED", "false"),

		MetricsAddr: getenv("METRICS_ADDR", "localhost:9095"),

		DocsEnabled: boolean("DOCS_ENABLED", "false"),
	}
	// Unlike the other durations, 0 is fine here (the default: on one PC
	// there is no load balancer to tell).
	delay := getenv("SHUTDOWN_DELAY", "0s")
	d, err := time.ParseDuration(delay)
	if err != nil || d < 0 {
		errs = append(errs, fmt.Errorf("SHUTDOWN_DELAY must be a duration like 0s or 5s, got %q", delay))
	}
	cfg.ShutdownDelay = d

	if !slices.Contains(envs, cfg.Env) {
		errs = append(errs, fmt.Errorf("APP_ENV must be one of %v, got %q", envs, cfg.Env))
	}

	if cfg.JWTSecret != "" && len(cfg.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	if cfg.Env == "prod" && strings.HasPrefix(cfg.JWTSecret, "change-me") {
		errs = append(errs, errors.New("JWT_SECRET still has the example value; make a new one for prod"))
	}
	if cfg.PaymentSecret != "" && len(cfg.PaymentSecret) < 16 {
		errs = append(errs, errors.New("PAYMENT_SECRET must be at least 16 characters"))
	}
	if cfg.Env == "prod" && strings.HasPrefix(cfg.PaymentSecret, "change-me") {
		errs = append(errs, errors.New("PAYMENT_SECRET still has the example value; use the gateway's real one in prod"))
	}

	for _, o := range strings.Split(getenv("CORS_ORIGINS", "http://localhost:3000"), ",") {
		o = strings.TrimSpace(o)
		u, err := url.Parse(o)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" {
			errs = append(errs, fmt.Errorf("CORS_ORIGINS: %q is not an origin like https://shop.example", o))
			continue
		}
		cfg.CORSOrigins = append(cfg.CORSOrigins, o)
	}
	if cfg.Env == "prod" && !cfg.RateLimits {
		errs = append(errs, errors.New("RATE_LIMITS must be true in prod"))
	}
	if cfg.Env == "prod" && cfg.MailOutboxFile != "" {
		errs = append(errs, errors.New("MAIL_OUTBOX_FILE is for development only; leave it empty in prod"))
	}
	if cfg.Env == "prod" && !cfg.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true in prod (cookies over HTTPS only)"))
	}

	cfg.OwnerEmail = strings.ToLower(strings.TrimSpace(os.Getenv("OWNER_EMAIL")))
	cfg.OwnerPassword = os.Getenv("OWNER_PASSWORD")
	if cfg.OwnerEmail != "" && len(cfg.OwnerPassword) < 8 {
		errs = append(errs, errors.New("OWNER_PASSWORD must be at least 8 characters when OWNER_EMAIL is set"))
	}

	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "5432")
	user := getenv("DB_USER", "shop")
	password := required("DB_PASSWORD")
	name := getenv("DB_NAME", "shop")
	sslMode := getenv("DB_SSLMODE", "disable")

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration:\n%w", err)
	}

	// url.URL escapes special characters in the password for us.
	cfg.DatabaseURL = (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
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
