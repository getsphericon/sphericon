package db_test

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestQuerySpanOmitsBoundValueFromPostgresError(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(tp)
	cfg := testConfig(t)
	url := testhelper.EmptyDBURL(t)
	pool, err := db.OpenSQLDB(url, cfg.DBPool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(pool, "application pool") })
	tx, err := pool.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })

	const (
		boundValue = "private-contact-value"
		statement  = "SELECT CAST($1::text AS integer)"
	)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "request")
	// raw sql: a parameter cast lets PostgreSQL return an error containing the bound value.
	_, err = tx.ExecContext(ctx, statement, boundValue)
	parent.End()
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	require.Contains(t, pgErr.Message, boundValue, "the caller receives the original PostgreSQL error")

	spans := recorder.Ended()
	index := slices.IndexFunc(spans, func(span sdktrace.ReadOnlySpan) bool {
		attrs := attribute.NewSet(span.Attributes()...)
		query, ok := attrs.Value("db.query.text")
		return ok && query.AsString() == statement && span.Parent().Equal(parent.SpanContext())
	})
	require.NotEqual(t, -1, index, "the failed statement is recorded under the request")
	span := spans[index]
	status := span.Status()
	assert.Equal(t, codes.Error, status.Code)
	assert.NotContains(t, status.Description, boundValue)
	attrs := attribute.NewSet(span.Attributes()...)
	state, _ := attrs.Value("pgx.sql_state")
	assert.Equal(t, "22P02", state.AsString())
	encoded := attrs.Encoded(attribute.DefaultEncoder())
	assert.NotContains(t, encoded, boundValue)
	events := span.Events()
	index = slices.IndexFunc(events, func(event sdktrace.Event) bool { return event.Name == "exception" })
	require.NotEqual(t, -1, index, "the span records an exception")
	eventAttrs := attribute.NewSet(events[index].Attributes...)
	exceptionType, _ := eventAttrs.Value("exception.type")
	assert.Equal(t, "*pgconn.PgError", exceptionType.AsString())
	eventEncoded := eventAttrs.Encoded(attribute.DefaultEncoder())
	assert.NotContains(t, eventEncoded, boundValue)
}
