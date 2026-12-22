package analyticsstore

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

const otelScope = "github.com/getsphericon/sphericon/ee/analyticsstore"

// metrics are the store's instruments, on the global meter provider (a no-op until telemetry is set
// up). None carries a Workspace in a label (ADR 0018): the lag is the oldest watermark over every
// Workspace, and the state of one Workspace is read from the store's API.
type metrics struct {
	passDuration metric.Float64Histogram
	rows         metric.Int64Counter
	rewrites     metric.Int64Counter
	rebuilds     metric.Int64Counter
}

// newMetrics registers the instruments and the observations the store makes on each scrape: how far
// behind the oldest Workspace is, how many are loaded, the files open and DuckDB's memory.
func newMetrics(s *Store) (*metrics, error) {
	meter := otel.Meter(otelScope)
	var m metrics
	var err error
	if m.passDuration, err = meter.Float64Histogram("analytics_store.pass.duration",
		metric.WithUnit("s"), metric.WithDescription("How long one pass of the loader took: over the loaded Workspaces, or one Workspace's first load.")); err != nil {
		return nil, err
	}
	if m.rows, err = meter.Int64Counter("analytics_store.rows.loaded",
		metric.WithDescription("Rows loaded from Postgres into the files.")); err != nil {
		return nil, err
	}
	if m.rewrites, err = meter.Int64Counter("analytics_store.rewrites",
		metric.WithDescription("Files rewritten to remove deleted rows from the disk.")); err != nil {
		return nil, err
	}
	if m.rebuilds, err = meter.Int64Counter("analytics_store.rebuilds",
		metric.WithDescription("Files deleted and loaded again from Postgres.")); err != nil {
		return nil, err
	}
	// Series start at 0, so a rate is defined before the first rewrite or rebuild.
	m.rewrites.Add(context.Background(), 0)
	m.rebuilds.Add(context.Background(), 0)
	age, err := meter.Float64ObservableGauge("analytics_store.watermark.age",
		metric.WithUnit("s"), metric.WithDescription("How far behind Postgres the least recently read Workspace is, by its watermark."))
	if err != nil {
		return nil, err
	}
	loaded, err := meter.Int64ObservableGauge("analytics_store.workspaces.loaded",
		metric.WithDescription("Workspaces whose history is loaded and answered."))
	if err != nil {
		return nil, err
	}
	open, err := meter.Int64ObservableGauge("analytics_store.files.open",
		metric.WithDescription("Workspace files attached to the DuckDB instance."))
	if err != nil {
		return nil, err
	}
	memory, err := meter.Int64ObservableGauge("analytics_store.memory",
		metric.WithUnit("By"), metric.WithDescription("Memory DuckDB holds."))
	if err != nil {
		return nil, err
	}
	_, err = meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		count, oldest := s.watermarks()
		o.ObserveInt64(loaded, int64(count))
		if count > 0 {
			o.ObserveFloat64(age, s.now().Sub(oldest).Seconds())
		}
		o.ObserveInt64(open, int64(s.files.openCount()))
		bytes, err := s.files.memoryBytes(ctx)
		if err != nil {
			return err
		}
		o.ObserveInt64(memory, bytes)
		return nil
	}, age, loaded, open, memory)
	return &m, err
}

// pass records one pass over a Workspace that loaded rows.
func (m *metrics) pass(ctx context.Context, took time.Duration, rows int) {
	m.passDuration.Record(ctx, took.Seconds())
	m.rows.Add(ctx, int64(rows))
}

// rebuilt records a file deleted and loaded again.
func (m *metrics) rebuilt(ctx context.Context) { m.rebuilds.Add(ctx, 1) }

// rewrote records a file rewritten.
func (m *metrics) rewrote(ctx context.Context) { m.rewrites.Add(ctx, 1) }
