package app

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
)

// StopTimeout is the budget Close is given, by the server binary and by a Start that unwinds. It is
// longer than jobs.StopTimeout (see there for the order of the budgets), so the job queue has
// recorded its interrupted jobs before Close stops waiting for it and the process exits.
const StopTimeout = jobs.StopTimeout + 5*time.Second

// telemetryFlushTimeout bounds the flush of the last spans and metrics, after Close.
//
// A stop signal may take StopTimeout and then telemetryFlushTimeout, 30 seconds, before the process
// exits. compose.yaml (stop_grace_period) and the Helm chart (terminationGracePeriodSeconds) give it
// 40 seconds before the kill; a kill sooner loses the interrupted jobs' writes.
const telemetryFlushTimeout = 10 * time.Second

// Serve is `sphericon` without a subcommand: it runs the server of env until ctx ends or the
// server stops by itself. An error means the server could not start.
func Serve(ctx context.Context, env string, opts ...Option) error {
	o := optionsOf(opts)
	made, err := makeKeys(ctx)
	if err != nil {
		return fmt.Errorf("make the keys: %w", err)
	}
	cfg, err := config.Load(env)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	// Install the configured logger process-wide; river and every
	// request-scoped handler emit through it from here on.
	logging.Setup(cfg)
	build := buildinfo.Current()
	slog.InfoContext(ctx, "starting sphericon", "version", build.Version, "commit", build.Commit)
	if unknown := config.UnknownVariables(o.variables...); len(unknown) > 0 && !cfg.IsDev {
		slog.WarnContext(ctx, "nothing reads these variables: a typo, or a setting a release removed or renamed", "variables", unknown, "reference", docslinks.Configuration)
	}
	if len(made) > 0 {
		slog.WarnContext(ctx, "made the keys of this Instance: back them up with `sphericon keys`, the stored credentials cannot be read without them",
			"directory", filepath.Join(cfg.DataDir, "keys"), "keys", made)
	}

	// Install the global OTel providers (traces + metrics). The ogen servers and
	// job/event instrumentation pick these up from the globals. The shutdown is
	// deferred at the top so it runs after the HTTP server has stopped and the app has
	// shut down (LIFO) — the last batched spans/metrics flush then.
	telShutdown, err := telemetry.Setup(context.WithoutCancel(ctx), cfg, env, build)
	if err != nil {
		return fmt.Errorf("init telemetry: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telemetryFlushTimeout)
		defer cancel()
		if err := telShutdown(shutdownCtx); err != nil {
			slog.ErrorContext(shutdownCtx, "telemetry shutdown", "err", err)
		}
	}()

	if err := db.PrepareStart(ctx, cfg); err != nil {
		return err
	}

	application, err := newApp(cfg, o)
	if err != nil {
		return fmt.Errorf("init app: %w", err)
	}

	// Start binds the opt-in metrics listener, starts the job queue and
	// serves HTTP; any of them failing is fatal (a degraded instance that drops Broadcasts or
	// runs unmonitored is worse than none), after Start has unwound what it began.
	if err := application.Start(ctx); err != nil {
		return fmt.Errorf("start app: %w", err)
	}

	select {
	case <-ctx.Done():
	case err := <-application.Done():
		if err != nil {
			slog.ErrorContext(ctx, "server stopped", "err", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), StopTimeout)
	defer cancel()
	if err := application.Close(shutdownCtx); err != nil {
		slog.ErrorContext(shutdownCtx, "shutdown incomplete", "err", err)
	}
	return nil
}
