// Command analytics-store runs the Analytics store (ADR 0347): it loads each Workspace's Events from
// Postgres into DuckDB files and serves the Event tests of a Condition over an internal HTTP API.
// It refuses to start without an `analytics_store` license key.
//
// Governed by ee/LICENSE.
package main

import (
	"cmp"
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

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/analyticsstore"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

func main() {
	if err := run(); err != nil {
		slog.Error("analytics store", "error", err)
		os.Exit(1)
	}
}

func run() error {
	threads, err := countFromEnv("SPHERICON_ANALYTICS_STORE_THREADS", "threads")
	if err != nil {
		return err
	}
	maxOpen, err := countFromEnv("SPHERICON_ANALYTICS_STORE_MAX_OPEN_FILES", "files")
	if err != nil {
		return err
	}
	sweep := 30 * time.Second
	if v := os.Getenv("SPHERICON_ANALYTICS_STORE_SWEEP"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("SPHERICON_ANALYTICS_STORE_SWEEP: %w", err)
		}
		sweep = d
	}
	addr := cmp.Or(os.Getenv("SPHERICON_ANALYTICS_STORE_ADDR"), ":8090")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The metrics go through the app's own telemetry: Prometheus on the opt-in listener of
	// SPHERICON_METRICS_ADDR (ADR 0018), and OTLP where OTEL_CONFIG_FILE says. Set up before the
	// store, whose instruments register on the global provider.
	flush, err := telemetry.Setup(ctx, &config.Config{OtelServiceName: cmp.Or(os.Getenv("OTEL_SERVICE_NAME"), "sphericon-analytics-store")}, "production", buildinfo.Info{})
	if err != nil {
		return err
	}
	defer func() { cleanup.Report("flush telemetry", flush(context.WithoutCancel(ctx))) }()
	metrics := telemetry.NewMetricsServer(os.Getenv("SPHERICON_METRICS_ADDR"))
	if err := metrics.Listen(ctx); err != nil {
		return err
	}
	store, err := analyticsstore.New(analyticsstore.Config{
		DatabaseURL:  os.Getenv("SPHERICON_DATABASE_URL"),
		Dir:          cmp.Or(os.Getenv("SPHERICON_ANALYTICS_STORE_DIR"), "/data"),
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
	srv := &http.Server{Addr: addr, Handler: store.Handler(), ReadHeaderTimeout: 10 * time.Second}
	errs := make(chan error, 3)
	go func() { errs <- metrics.Serve() }()
	go func() { errs <- store.Run(ctx) }()
	go func() { errs <- srv.ListenAndServe() }()
	select {
	case err = <-errs:
	case <-ctx.Done():
	}
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return errors.Join(err, srv.Shutdown(shutdown), metrics.Shutdown(shutdown))
}

// countFromEnv is the number of what the variable holds, zero when it is unset.
func countFromEnv(name, what string) (int, error) {
	v := os.Getenv(name)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s %q is not a number of %s", name, v, what)
	}
	return n, nil
}
