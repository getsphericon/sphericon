// Command analytics-store runs the Analytics store (ADR 0347): it loads each Workspace's Events from
// Postgres into DuckDB files and serves the Event tests of a Condition over an internal HTTP API.
// It refuses to start without an `analytics_store` license key.
//
// Governed by ee/LICENSE.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/getsphericon/sphericon/ee/analyticsstore"
	"github.com/getsphericon/sphericon/ee/licensekey"
)

func main() {
	if err := run(); err != nil {
		slog.Error("analytics store", "error", err)
		os.Exit(1)
	}
}

func run() error {
	threads := 0
	if v := os.Getenv("SPHERICON_ANALYTICS_STORE_THREADS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("SPHERICON_ANALYTICS_STORE_THREADS %q is not a number of threads", v)
		}
		threads = n
	}
	maxOpen := 0
	if v := os.Getenv("SPHERICON_ANALYTICS_STORE_MAX_OPEN_FILES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("SPHERICON_ANALYTICS_STORE_MAX_OPEN_FILES %q is not a number of files", v)
		}
		maxOpen = n
	}
	sweep := 30 * time.Second
	if v := os.Getenv("SPHERICON_ANALYTICS_STORE_SWEEP"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("SPHERICON_ANALYTICS_STORE_SWEEP: %w", err)
		}
		sweep = d
	}
	addr := os.Getenv("SPHERICON_ANALYTICS_STORE_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	store, err := analyticsstore.New(analyticsstore.Config{
		DatabaseURL:  os.Getenv("SPHERICON_DATABASE_URL"),
		Dir:          envOr("SPHERICON_ANALYTICS_STORE_DIR", "/data"),
		Token:        os.Getenv("SPHERICON_ANALYTICS_STORE_TOKEN"),
		LicenseKey:   os.Getenv("SPHERICON_LICENSE_KEY"),
		VerifyingKey: licensekey.ProductionKey,
		MemoryLimit:  os.Getenv("SPHERICON_ANALYTICS_STORE_MEMORY_LIMIT"),
		Threads:      threads,
		MaxOpenFiles: maxOpen,
		Sweep:        sweep,
	})
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: addr, Handler: store.Handler(), ReadHeaderTimeout: 10 * time.Second}
	errs := make(chan error, 2)
	go func() { errs <- store.Run(ctx) }()
	go func() { errs <- srv.ListenAndServe() }()
	select {
	case err = <-errs:
	case <-ctx.Done():
	}
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return errors.Join(err, srv.Shutdown(shutdown))
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
