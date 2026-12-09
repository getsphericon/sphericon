package jobs_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type tracedArgs struct{}

func (tracedArgs) Kind() string { return "traced" }

// A job inserted in a traced context carries that trace context, and the span of its work links
// to the span that inserted it. Its log carries the work span's IDs beside the correlation ID.
func TestAJobLinksToTheSpanThatInsertedItAndLogsItsWorkSpanIDs(t *testing.T) {
	testhelper.IsolateOtel(t)
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	ctx := t.Context()
	sqlDB := testhelper.RealDB(t)
	inserter, err := jobs.NewInserter(sqlDB)
	require.NoError(t, err)
	tx, err := sqlDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })

	inserting, span := otel.Tracer("test").Start(ctx, "insert")
	inserting = events.Handling(inserting, events.Envelope{CorrelationID: "01JCHAIN"})
	queued, err := inserter.InsertTx(inserting, tx, tracedArgs{}, nil)
	span.End()
	require.NoError(t, err)
	var metadata map[string]any
	require.NoError(t, json.Unmarshal(queued.Job.Metadata, &metadata))
	assert.Contains(t, metadata, "traceparent", "the job carries the trace context it was inserted in")

	logs := testhelper.CaptureJSONLogs(t)
	w := rivertest.NewWorker(t, riverdatabasesql.New(sqlDB), jobs.BaseConfig(), river.WorkFunc(func(ctx context.Context, _ *river.Job[tracedArgs]) error {
		slog.InfoContext(ctx, "worked the job")
		return nil
	}))
	_, err = w.WorkJob(ctx, t, tx, queued.Job)
	require.NoError(t, err)

	work, ok := lo.Find(spans.Ended(), func(s sdktrace.ReadOnlySpan) bool {
		return s.Name() == "river.work"
	})
	require.True(t, ok, "the job has a work span")
	_, linked := lo.Find(work.Links(), func(link sdktrace.Link) bool {
		return link.SpanContext.TraceID() == span.SpanContext().TraceID()
	})
	assert.True(t, linked, "the work span links to the inserting span")

	var line map[string]any
	require.NoError(t, json.Unmarshal([]byte(logs.String()), &line))
	assert.Equal(t, "worked the job", line["msg"])
	assert.Equal(t, work.SpanContext().TraceID().String(), line["trace_id"])
	assert.Equal(t, work.SpanContext().SpanID().String(), line["span_id"])
	assert.Equal(t, "01JCHAIN", line["correlation_id"])
}
