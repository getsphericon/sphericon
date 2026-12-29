package jobs

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// errorHandler is river's centralized error/panic sink. Without it, a job that
// exhausts its retries is discarded silently and a worker panic only reaches
// river's default logger — both invisible in production. It logs each with
// enough context (kind, attempt, queue) to alert on, and is the natural seam for
// wiring Sentry later. It cancels nothing: a refusal is ended by RefusalsEnd before it gets
// here, and every other failure follows river's retry schedule. A receiver's failed answer to an
// outbound call (a webhook.DeliveryError: a Webhook delivery, an HTTP step, a Rule's HTTP Action)
// is no error of the application's: its owner records it (the endpoint's health, the step's
// result), so it is retried without a line in the log.
type errorHandler struct {
	logger *slog.Logger
}

var _ river.ErrorHandler = (*errorHandler)(nil)

// LogTo makes a client of cfg log to logger, a job's error through errorHandler alone. The worker
// client is set up by it, and so is the one a test works a job with.
func LogTo(cfg *river.Config, logger *slog.Logger) {
	cfg.Logger = slog.New(withoutJobErrors{logger.Handler()})
	cfg.ErrorHandler = &errorHandler{logger: logger}
}

// withoutJobErrors drops the line river writes of every failed attempt before it calls the error
// handler, which decides whether the error is one for the log. The line holds the error as text
// only, so it is told by its message.
type withoutJobErrors struct{ slog.Handler }

func (h withoutJobErrors) Handle(ctx context.Context, r slog.Record) error {
	if strings.HasPrefix(r.Message, "jobexecutor.JobExecutor: Job errored") {
		return nil
	}
	return h.Handler.Handle(ctx, r)
}

func (h withoutJobErrors) WithAttrs(attrs []slog.Attr) slog.Handler {
	return withoutJobErrors{h.Handler.WithAttrs(attrs)}
}

func (h withoutJobErrors) WithGroup(name string) slog.Handler {
	return withoutJobErrors{h.Handler.WithGroup(name)}
}

func (h *errorHandler) HandleError(ctx context.Context, job *rivertype.JobRow, err error) *river.ErrorHandlerResult {
	if _, ok := errors.AsType[*webhook.DeliveryError](err); ok {
		return &river.ErrorHandlerResult{}
	}
	h.logger.ErrorContext(ctx, "river job errored",
		slog.String("kind", job.Kind),
		slog.String("queue", job.Queue),
		slog.Int64("job_id", job.ID),
		slog.Int("attempt", job.Attempt),
		slog.Int("max_attempts", job.MaxAttempts),
		slog.Any("error", err),
	)
	return &river.ErrorHandlerResult{}
}

func (h *errorHandler) HandlePanic(ctx context.Context, job *rivertype.JobRow, panicVal any, trace string) *river.ErrorHandlerResult {
	h.logger.ErrorContext(ctx, "river job panicked",
		slog.String("kind", job.Kind),
		slog.String("queue", job.Queue),
		slog.Int64("job_id", job.ID),
		slog.Int("attempt", job.Attempt),
		slog.Any("panic", panicVal),
		slog.String("trace", trace),
	)
	return &river.ErrorHandlerResult{}
}
