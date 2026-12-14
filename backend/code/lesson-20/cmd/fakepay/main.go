// Command fakepay is a pretend payment gateway for development (Lesson 20).
// Run it next to the API, in its own terminal:
//
//	go run ./cmd/fakepay
//
// It reads the same .env as the API: PAYMENT_GATEWAY_URL (where it
// listens), PAYMENT_STORE_ID and PAYMENT_SECRET (shared with the shop).
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"shopapi/internal/fakepay"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	godotenv.Load()

	base := strings.TrimRight(getenv("PAYMENT_GATEWAY_URL", "http://localhost:8096"), "/")
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		fmt.Fprintln(os.Stderr, "PAYMENT_GATEWAY_URL must be a URL like http://localhost:8096")
		os.Exit(1)
	}
	secret := os.Getenv("PAYMENT_SECRET")
	if secret == "" {
		fmt.Fprintln(os.Stderr, "PAYMENT_SECRET is required (the same as the API's)")
		os.Exit(1)
	}

	gw := fakepay.New(getenv("PAYMENT_STORE_ID", "shopdemo"), []byte(secret), base)
	srv := &http.Server{
		Addr:              u.Host,
		Handler:           gw.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second, // complete waits for the IPN and its retries
	}
	slog.Info("fakepay listening", "addr", base)
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
