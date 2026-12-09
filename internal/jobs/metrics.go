package jobs

import (
	"context"
	"database/sql"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const otelScope = "github.com/getsphericon/sphericon/internal/jobs"

// queueStatsQuery counts the jobs a worker could run right now (available, due)
// per queue and the age of the oldest of them.
const queueStatsQuery = `
SELECT queue,
       count(*),
       EXTRACT(EPOCH FROM (now() - min(scheduled_at)))::float8
FROM river_job
WHERE state = 'available' AND scheduled_at <= now()
GROUP BY queue`

// RegisterQueueMetrics exports river.queue.depth (jobs ready to run) and
// river.queue.oldest_available_age (seconds) per queue on the global meter
// provider: the queue lag an operator alerts on, which river does not report itself. The only
// label is the queue name, a bounded technical dimension. A queue the client works (Queues)
// with no ready job reports 0 for both, so an alert sees it recover. A job scheduled for later
// is not ready and a running job no longer waits, so neither counts. The query runs once per
// scrape. The returned function unregisters the callback.
func RegisterQueueMetrics(riverDB *sql.DB) (func() error, error) {
	meter := otel.Meter(otelScope)
	depth, err := meter.Int64ObservableGauge(
		"river.queue.depth",
		metric.WithDescription("Jobs available to run now, by queue."),
	)
	if err != nil {
		return nil, fmt.Errorf("queue depth gauge: %w", err)
	}
	oldest, err := meter.Float64ObservableGauge(
		"river.queue.oldest_available_age",
		metric.WithUnit("s"),
		metric.WithDescription("Age of the oldest available job, by queue."),
	)
	if err != nil {
		return nil, fmt.Errorf("queue age gauge: %w", err)
	}
	reg, err := meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		// raw sql: grouped depth and the age of the oldest job from river's own table, over its
		// pool; no ent client is at hand and ent has no EXTRACT(EPOCH ...).
		rows, err := riverDB.QueryContext(ctx, queueStatsQuery)
		if err != nil {
			return fmt.Errorf("queue stats: %w", err)
		}
		defer func() { _ = rows.Close() }()
		idle := Queues()
		for rows.Next() {
			var queue string
			var n int64
			var age float64
			if err := rows.Scan(&queue, &n, &age); err != nil {
				return fmt.Errorf("queue stats scan: %w", err)
			}
			delete(idle, queue)
			attrs := metric.WithAttributes(attribute.String("queue", queue))
			o.ObserveInt64(depth, n, attrs)
			o.ObserveFloat64(oldest, age, attrs)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for queue := range idle {
			attrs := metric.WithAttributes(attribute.String("queue", queue))
			o.ObserveInt64(depth, 0, attrs)
			o.ObserveFloat64(oldest, 0, attrs)
		}
		return nil
	}, depth, oldest)
	if err != nil {
		return nil, fmt.Errorf("queue stats callback: %w", err)
	}
	return reg.Unregister, nil
}

// recordVerificationSenderConfigurationFailure is the operator's alert signal. One counter
// per process is enough; the structured logs carry the affected job IDs.
func recordVerificationSenderConfigurationFailure(ctx context.Context) {
	counter, err := otel.Meter(otelScope).Int64Counter(
		"verification.notice.sender_configuration.failures",
		metric.WithDescription("Verification Notices blocked by System sender configuration."),
	)
	if err != nil {
		otel.Handle(err)
		return
	}
	counter.Add(ctx, 1)
}
