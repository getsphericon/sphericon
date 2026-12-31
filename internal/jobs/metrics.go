package jobs

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const otelScope = "github.com/getsphericon/sphericon/internal/jobs"

// A running job's clock starts at its last attempt. The discard window clears an
// old failure without waiting for River's cleanup.
const queueStatsQuery = `
SELECT queue,
       count(*) FILTER (WHERE state = 'available'),
       COALESCE(EXTRACT(EPOCH FROM (now() - min(scheduled_at) FILTER (WHERE state = 'available'))), 0)::float8,
       COALESCE(EXTRACT(EPOCH FROM (now() - min(attempted_at) FILTER (WHERE state = 'running'))), 0)::float8,
       count(*) FILTER (WHERE state = 'discarded')
FROM river_job
WHERE (state = 'available' AND scheduled_at <= now())
   OR state = 'running'
   OR (state = 'discarded' AND finalized_at >= now() - interval '5 minutes')
GROUP BY queue`

// RegisterQueueMetrics reports ready jobs, waiting and running ages, and recent discards.
// Each configured queue reports zeros when idle. The caller unregisters the callback.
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
	running, err := meter.Float64ObservableGauge("river.queue.oldest_running_age",
		metric.WithUnit("s"), metric.WithDescription("Age of the oldest running attempt, by queue."))
	if err != nil {
		return nil, fmt.Errorf("queue running age gauge: %w", err)
	}
	discarded, err := meter.Int64ObservableGauge("river.queue.discarded",
		metric.WithDescription("Jobs discarded in the last five minutes, by queue."))
	if err != nil {
		return nil, fmt.Errorf("queue discarded gauge: %w", err)
	}
	reg, err := meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		observe := func(queue string, n int64, age, elapsed float64, failed int64) {
			attrs := metric.WithAttributes(attribute.String("queue", queue))
			o.ObserveInt64(depth, n, attrs)
			o.ObserveFloat64(oldest, age, attrs)
			o.ObserveFloat64(running, elapsed, attrs)
			o.ObserveInt64(discarded, failed, attrs)
		}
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
			var n, failed int64
			var age, elapsed float64
			if err := rows.Scan(&queue, &n, &age, &elapsed, &failed); err != nil {
				return fmt.Errorf("queue stats scan: %w", err)
			}
			delete(idle, queue)
			observe(queue, n, age, elapsed, failed)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for queue := range idle {
			observe(queue, 0, 0, 0, 0)
		}
		return nil
	}, depth, oldest, running, discarded)
	if err != nil {
		return nil, fmt.Errorf("queue stats callback: %w", err)
	}
	return reg.Unregister, nil
}

// A snooze is a normal outcome for River's work counter, but only a completed
// tick advances the time of the last success. Kinds come from the registry.
type periodicSuccess struct {
	river.MiddlewareDefaults
	kinds map[string]bool
	clock func() time.Time
	last  metric.Int64Gauge
}

func periodicSuccessGauge(kinds map[string]bool, clock func() time.Time) (*periodicSuccess, error) {
	last, err := otel.Meter(otelScope).Int64Gauge("river.periodic.last_success",
		metric.WithUnit("s"), metric.WithDescription("Unix time of the last successful periodic job by kind."))
	if err != nil {
		return nil, fmt.Errorf("periodic success gauge: %w", err)
	}
	return &periodicSuccess{kinds: kinds, clock: clock, last: last}, nil
}

func (p *periodicSuccess) Work(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) error {
	err := doInner(ctx)
	if err == nil && p.kinds[job.Kind] {
		p.last.Record(ctx, p.clock().Unix(), metric.WithAttributes(attribute.String("kind", job.Kind)))
	}
	return err
}
