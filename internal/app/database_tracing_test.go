package app_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestRequestTracesItsTokenLookupWithoutArguments(t *testing.T) {
	spans := recordDatabaseSpans(t)
	a := newApp(t)
	client := externalClient(t, a)

	_, err := client.AuthMeGet(t.Context())
	require.NoError(t, err)

	ended := spans.Ended()
	query := requireQuerySpan(t, ended, externalapi.AuthMeGetOperation, `FROM "api_tokens"`)
	attrs := attribute.NewSet(query.Attributes()...)
	_, hasArguments := attrs.Value("pgx.query.parameters")
	assert.False(t, hasArguments)
	encoded := attrs.Encoded(attribute.DefaultEncoder())
	assert.NotContains(t, encoded, fixtures.ContractTokenPrefix)
}

type queryJobArgs struct{}

func (queryJobArgs) Kind() string { return "query_job" }

func TestWorkedRiverJobTracesItsQueueQueryWithoutArguments(t *testing.T) {
	spans := recordDatabaseSpans(t)
	ctx := t.Context()
	url := testhelper.RealDBURL(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	pool, err := db.OpenRiverDB(url, cfg.DBPool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(pool, "river pool") })
	client := testhelper.RiverClientOn(t, pool)
	tx, err := pool.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	queued, err := client.InsertTx(ctx, tx, queryJobArgs{}, nil)
	require.NoError(t, err)

	worker := rivertest.NewWorker(t, riverdatabasesql.New(pool), jobs.BaseConfig(), river.WorkFunc(func(ctx context.Context, job *river.Job[queryJobArgs]) error {
		_, err := client.JobGetTx(ctx, tx, job.ID)
		return err
	}))
	_, err = worker.WorkJob(ctx, t, tx, queued.Job)
	require.NoError(t, err)

	ended := spans.Ended()
	query := requireQuerySpan(t, ended, "river.work", "FROM river_job")
	attrs := attribute.NewSet(query.Attributes()...)
	_, hasArguments := attrs.Value("pgx.query.parameters")
	assert.False(t, hasArguments)
}

func recordDatabaseSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	testhelper.IsolateOtel(t)
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	return spans
}

func requireQuerySpan(t *testing.T, spans []sdktrace.ReadOnlySpan, parentName, from string) sdktrace.ReadOnlySpan {
	t.Helper()
	parent := slices.IndexFunc(spans, func(span sdktrace.ReadOnlySpan) bool { return span.Name() == parentName })
	require.NotEqual(t, -1, parent, "parent span %q was not recorded", parentName)
	parentContext := spans[parent].SpanContext()
	query := slices.IndexFunc(spans, func(span sdktrace.ReadOnlySpan) bool {
		attrs := attribute.NewSet(span.Attributes()...)
		statement, ok := attrs.Value("db.query.text")
		return ok && strings.Contains(statement.AsString(), from) && strings.Contains(statement.AsString(), "$1") &&
			span.Parent().SpanID() == parentContext.SpanID() && span.SpanContext().TraceID() == parentContext.TraceID()
	})
	require.NotEqual(t, -1, query, "parameterized query for %s was not recorded under %q", from, parentName)
	return spans[query]
}
