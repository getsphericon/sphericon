package db

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// guardTimeout bounds the guard at start and `migrate --status`, which only read.
const guardTimeout = 30 * time.Second

// ApplyMigrations is `sphericon migrate`: on a short-lived connection to url (separate from the
// app's pool) it runs the guard (a migration is allowed, so only a binary that cannot run on the
// schema is refused) and applies the embedded migrations under the database lock, reporting how
// many ran, and records the release that did it (RequireRelease). ctx is the only time limit.
func ApplyMigrations(ctx context.Context, url string) (int, error) {
	return withDB(url, func(sqlDB *sql.DB) (int, error) {
		build := buildinfo.Current()
		if err := (Guard{Build: build, AutoMigrate: true}).Check(ctx, sqlDB); err != nil {
			return 0, err
		}
		applied, err := Migrate(ctx, sqlDB)
		if err != nil {
			return applied, err
		}
		return applied, recordRelease(ctx, sqlDB, build.Version)
	})
}

// PrepareStart readies the database before the server starts. With SPHERICON_DB_AUTO_MIGRATE on
// it applies the pending migrations, the wait for the lock and the run taking at most
// SPHERICON_DB_MIGRATE_TIMEOUT (0 = no limit), so the single binary can come up against a fresh
// database with no extra step. Otherwise the guard refuses, naming what to do, a database the
// binary cannot run on as it is (ADR 0033), except for the migrations a development build lets
// its error page run (config.MigratesFromThePage).
func PrepareStart(ctx context.Context, cfg *config.Config) error {
	if cfg.AutoMigrate {
		if err := migrateOnStart(ctx, cfg); err != nil {
			return fmt.Errorf("auto-migrate: %w", err)
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, guardTimeout)
	defer cancel()
	_, err := withDB(cfg.DatabaseURL, func(sqlDB *sql.DB) (struct{}, error) {
		return struct{}{}, Guard{Build: buildinfo.Current(), AllowPending: cfg.MigratesFromThePage()}.Check(ctx, sqlDB)
	})
	if err != nil {
		return fmt.Errorf("schema guard: %w", err)
	}
	return nil
}

func migrateOnStart(ctx context.Context, cfg *config.Config) error {
	applied, err := applyWithin(ctx, cfg.DatabaseURL, cfg.MigrateTimeout)
	if err != nil {
		return fmt.Errorf("migrate within %s: %w", cfg.MigrateTimeout, err)
	}
	slog.InfoContext(ctx, "migrations applied", "count", applied)
	return nil
}

// applyWithin is ApplyMigrations bounded by timeout (0 = no limit).
func applyWithin(ctx context.Context, url string, timeout time.Duration) (int, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	return ApplyMigrations(ctx, url)
}

// WriteStatus is `sphericon migrate --status`: it prints the schema's state, the newest
// migration the binary knows and the pending ones, and changes nothing. The JSON form that the
// Major walk of `upgrade` reads is the wiring's (app.WriteSchemaBoundaries), over ReadStatus.
func WriteStatus(ctx context.Context, url string, w io.Writer) error {
	st, err := ReadStatus(ctx, url)
	if err != nil {
		return err
	}
	writeStatusText(w, st)
	return nil
}

// ReadStatus reads the schema's state on a short-lived connection to url, within the guard's
// time limit, and changes nothing.
func ReadStatus(ctx context.Context, url string) (SchemaStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, guardTimeout)
	defer cancel()
	return withDB(url, func(sqlDB *sql.DB) (SchemaStatus, error) { return Status(ctx, sqlDB) })
}

func writeStatusText(w io.Writer, st SchemaStatus) {
	_, _ = fmt.Fprintf(w, "schema:  %s\n", versionLabel(st.Current))
	_, _ = fmt.Fprintf(w, "binary:  %s\n", versionLabel(st.Newest))
	_, _ = fmt.Fprintf(w, "state:   Major %d, oldest release that runs: %s (this binary: Major %d)\n",
		st.State.Major, st.State.Floor, st.BinaryMajor)
	if len(st.Pending) == 0 {
		_, _ = fmt.Fprintln(w, "pending: none")
		return
	}
	_, _ = fmt.Fprintf(w, "pending: %d\n", len(st.Pending))
	for _, p := range st.Pending {
		_, _ = fmt.Fprintf(w, "  %s\n", p)
	}
}

func versionLabel(v int64) string {
	if v == 0 {
		return "empty"
	}
	return strconv.FormatInt(v, 10)
}

// withDB runs fn on a short-lived connection to url that it closes afterwards.
func withDB[T any](url string, fn func(sqlDB *sql.DB) (T, error)) (T, error) {
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		var zero T
		return zero, err
	}
	defer cleanup.Close(sqlDB, "database")
	return fn(sqlDB)
}
