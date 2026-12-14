// Command api is the HTTP API of the shop.
//
//	go run ./cmd/api            migrate (if AUTO_MIGRATE) and serve
//	go run ./cmd/api -migrate   only apply migrations, then exit
//	go run ./cmd/api -reset     dev only: drop every table, migrate again, exit
//	go run ./cmd/api -seed-demo dev only: add the demo accounts and catalog, exit
//	shopapi.exe -version        print the version, exit
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/riverqueue/river"

	"shopapi/internal/address"
	"shopapi/internal/apidocs"
	"shopapi/internal/audit"
	"shopapi/internal/auth"
	"shopapi/internal/cart"
	"shopapi/internal/category"
	"shopapi/internal/config"
	"shopapi/internal/coupon"
	"shopapi/internal/info"
	"shopapi/internal/order"
	"shopapi/internal/payment"
	"shopapi/internal/platform/cache"
	"shopapi/internal/platform/database"
	"shopapi/internal/platform/jobs"
	"shopapi/internal/platform/mail"
	"shopapi/internal/platform/metrics"
	"shopapi/internal/platform/migrate"
	"shopapi/internal/platform/ratelimit"
	"shopapi/internal/platform/redisdb"
	"shopapi/internal/platform/storage"
	"shopapi/internal/product"
	"shopapi/internal/rbac"
	"shopapi/internal/report"
	"shopapi/internal/server"
	"shopapi/internal/user"
)

// version is set when a release is built:
//
//	go build -ldflags "-X main.version=1.0.0" -o shopapi.exe ./cmd/api
//
// go run and a plain go build leave it at "dev".
var version = "dev"

// The API's description for Swagger (swag init reads these comments):
//
//	@title						shopapi
//	@version					1.0.0
//	@description				The shop's HTTP API. Money is in paisa (100 paisa = 1 taka).
//	@BasePath					/api/v1
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Write: Bearer <access_token from /auth/login>
func main() {
	showVersion := flag.Bool("version", false, "print the version, then exit")
	migrateOnly := flag.Bool("migrate", false, "apply migrations, then exit")
	reset := flag.Bool("reset", false, "dev only: drop every table, apply migrations again, then exit")
	seedDemo := flag.Bool("seed-demo", false, "dev only: add demo accounts for manager, staff and customer and a demo catalog, then exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("shopapi", version, runtime.Version(), runtime.GOOS+"/"+runtime.GOARCH)
		return
	}

	// One JSON object per log line: easy to search, filter and ship to a
	// log system later.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(*migrateOnly, *reset, *seedDemo); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run does the real work and returns an error instead of exiting, so every
// failure ends in one place above.
func run(migrateOnly, reset, seedDemo bool) error {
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
	seeders := []migrate.Seeder{
		auth.OwnerSeeder(cfg.OwnerEmail, cfg.OwnerPassword),
		rbac.Seeder, // make the permission tables match rbac.Matrix
	}
	if seedDemo {
		// Known passwords in a real shop would be an open door.
		if cfg.Env != "dev" {
			return errors.New("-seed-demo only works with APP_ENV=dev")
		}
		if len(cfg.DemoPassword) < 8 {
			return errors.New("-seed-demo needs DEMO_PASSWORD, at least 8 characters")
		}
		seeders = append(seeders, auth.DemoSeeder(cfg.DemoPassword), product.DemoSeeder)
	}
	if migrateOnly || reset || seedDemo || cfg.AutoMigrate {
		if err := migrate.Run(ctx, db, seeders...); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if migrateOnly || reset || seedDemo {
		return nil
	}

	// What each role may do, read once into memory.
	perms, err := rbac.Load(ctx, db)
	if err != nil {
		return err
	}

	// Redis is optional (Lessons 21-22). Without it the cache and the
	// rate limit counts live in this process's memory.
	rdb := connectRedis(ctx, cfg.RedisURL)
	var kept cache.Cache = cache.NewMemory()
	var limiter ratelimit.Limiter = ratelimit.NewMemory()
	// What /readyz checks (Lesson 25): the database, and Redis when we use it.
	health := &server.Health{Checks: map[string]server.Pinger{"db": sqlDB.PingContext}}
	if rdb != nil {
		defer rdb.Close()
		kept = cache.Redis{C: rdb}
		limiter = ratelimit.Redis{C: rdb}
		health.Checks["redis"] = func(ctx context.Context) error { return rdb.Ping(ctx).Err() }
	}
	if !cfg.RateLimits {
		slog.Warn("RATE_LIMITS=false: no rate limits")
		limiter = ratelimit.Off{}
	}

	// Email is printed in the terminal, or sent through a mail server when
	// SMTP_HOST is set (Lesson 23). Either way a job worker sends it.
	var mailer mail.Sender = mail.Console{From: cfg.MailFrom, Out: os.Stdout, OutboxFile: cfg.MailOutboxFile}
	if cfg.SMTPHost != "" {
		mailer = mail.SMTP{Addr: net.JoinHostPort(cfg.SMTPHost, strconv.Itoa(cfg.SMTPPort)),
			From: cfg.MailFrom, User: cfg.SMTPUser, Password: cfg.SMTPPassword}
	}

	// Background jobs (Lesson 23): each kind of job and its worker, and
	// one job that comes by itself every minute.
	workers := river.NewWorkers()
	river.AddWorker(workers, &jobs.EmailWorker{Mail: mailer})
	river.AddWorker(workers, &order.ExpireWorker{DB: db, TTL: cfg.OrderPaymentTTL})
	queue, err := jobs.New(sqlDB, workers, jobs.Every(time.Minute, order.ExpireUnpaid{}))
	if err != nil {
		return err
	}
	if cfg.RunWorkers {
		// Start with a context that Ctrl+C does not end: the workers are
		// stopped below, after the HTTP server.
		if err := queue.Start(context.Background()); err != nil {
			return err
		}
		slog.Info("job workers started")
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
	}, queue, perms)
	authModule := auth.NewHandler(authService, limiter)
	categoryModule := category.NewHandler(category.NewService(db), authService)
	addressModule := address.NewHandler(address.NewService(db), authService)
	userModule := user.NewHandler(user.NewService(db), authService)
	auditModule := audit.NewHandler(audit.NewService(db), authService)
	// Uploaded files: a folder here, served at /uploads/ (Lesson 16).
	store := storage.Local{Dir: cfg.UploadDir, BaseURL: cfg.UploadURL}
	productModule := product.NewHandler(product.NewService(db, store, kept, cfg.CacheTTL), authService)
	cartModule := cart.NewHandler(cart.NewService(db), authService)
	couponModule := coupon.NewHandler(coupon.NewService(db), authService)
	orderModule := order.NewHandler(order.NewService(db, queue), authService)
	// Payments go through a gateway: fakepay in development (Lesson 20).
	gateway := payment.Gateway{URL: cfg.PaymentGatewayURL, StoreID: cfg.PaymentStoreID,
		Secret: []byte(cfg.PaymentSecret), Client: &http.Client{Timeout: 10 * time.Second}}
	paymentModule := payment.NewHandler(payment.NewService(db, gateway, cfg.PublicAPIURL, cfg.BaseURL), authService)
	reportModule := report.NewHandler(report.NewService(db), authService)

	modules := []server.Module{health, infoModule, authModule, categoryModule, addressModule, userModule, auditModule,
		productModule, store, cartModule, couponModule, orderModule, paymentModule, reportModule}
	// The Swagger page shows every route to whoever opens it: off unless asked.
	if cfg.DocsEnabled {
		modules = append(modules, apidocs.Module{})
	}
	// Every request: at most 300 a minute from one address.
	perIP := ratelimit.PerIP(limiter, 300, time.Minute)
	handler := server.New(cfg.CORSOrigins, cfg.TrustProxy, cfg.HSTS, perIP, modules...)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("server listening", "addr", "http://"+cfg.Addr, "env", cfg.Env, "version", version)
	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe() }()

	// Metrics (Lesson 25): a second, small server on its own port.
	metricsSrv := metrics.NewServer(cfg.MetricsAddr)
	slog.Info("metrics listening", "addr", "http://"+cfg.MetricsAddr+"/metrics")
	go func() {
		if err := metricsSrv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("metrics server", "err", err)
		}
	}()

	// Run until Ctrl+C.
	stop, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()
	select {
	case err := <-served:
		return err // could not listen, for example the port is taken
	case <-stop.Done():
	}
	cancel() // from now on a second Ctrl+C stops the program at once

	// Then stop in order (Lessons 23 and 25), one log line per step:
	// 1. not ready: /readyz says 503, new requests still get answers;
	// 2. HTTP: no new connections, the requests in flight finish (their
	//    jobs get queued);
	// 3. the workers: running jobs finish;
	// 4. metrics, Redis and the database, which nothing uses any more
	//    (the defers above close them too, for the early returns; a
	//    second Close does nothing).
	slog.Info("shutting down: not ready", "delay", cfg.ShutdownDelay.String())
	health.Stop()
	time.Sleep(cfg.ShutdownDelay)

	ctx, done := context.WithTimeout(ctx, 20*time.Second)
	defer done()
	if err := srv.Shutdown(ctx); err != nil {
		return err
	}
	slog.Info("http server stopped")
	if cfg.RunWorkers {
		if err := queue.Stop(ctx); err != nil {
			return err
		}
		slog.Info("job workers stopped")
	}
	metricsSrv.Shutdown(ctx)
	slog.Info("metrics server stopped")
	if rdb != nil {
		rdb.Close()
		slog.Info("redis closed")
	}
	sqlDB.Close()
	slog.Info("database closed")
	return nil
}

// connectRedis opens Redis when REDIS_URL is set. It returns nil when it is
// not set or Redis doesn't answer: the app then keeps working with memory.
func connectRedis(ctx context.Context, url string) *redis.Client {
	if url == "" {
		slog.Info("no REDIS_URL: cache and rate limits in memory")
		return nil
	}
	rdb, err := redisdb.Connect(ctx, url)
	if err != nil {
		slog.Warn("redis unavailable: cache and rate limits in memory", "err", err)
		return nil
	}
	slog.Info("redis connected: cache and rate limits in redis", "addr", rdb.Options().Addr)
	return rdb
}
