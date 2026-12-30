package db_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	otelprom "go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func testConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	return cfg
}

// Both pools' stats surface in a scrape of the global meter provider as otelsql's
// db.sql.connection.* metrics, told apart by the pool attribute.
func TestPoolMetricsAppearInScrape(t *testing.T) {
	cfg := testConfig(t)
	pool := config.DBPool{MaxOpenConns: 7, ConnMaxLifetime: time.Minute, QueueMaxConns: 11}

	sqlDB, err := db.OpenSQLDB(cfg.DatabaseURL, pool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "sqlDB") })
	riverDB, err := db.OpenRiverDB(cfg.DatabaseURL, pool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(riverDB, "riverDB") })

	reg := prometheus.NewRegistry()
	reader, err := otelprom.New(otelprom.WithRegisterer(reg))
	require.NoError(t, err)
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	prev := otel.GetMeterProvider()
	otel.SetMeterProvider(mp)
	t.Cleanup(func() {
		otel.SetMeterProvider(prev)
		cleanup.Report("shut mp down", mp.Shutdown(context.WithoutCancel(t.Context())))
	})

	unregister, err := db.RegisterPoolMetrics(sqlDB, riverDB)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Report("unregister the pool metrics", unregister()) })

	rec := httptest.NewRecorder()
	promhttp.HandlerFor(reg, promhttp.HandlerOpts{}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	body, err := io.ReadAll(rec.Result().Body)
	require.NoError(t, err)

	text := string(body)

	// The alerts read these series (charts/sphericon/files/alerts.yaml).
	for _, series := range []string{
		`db_sql_connection_max_open\{[^}]*pool="sql"[^}]*\} 7`,
		`db_sql_connection_max_open\{[^}]*pool="river"[^}]*\} 11`,
		`db_sql_connection_open\{[^}]*pool="sql"[^}]*status="inuse"[^}]*\} 0`,
		`db_sql_connection_open\{[^}]*pool="river"[^}]*status="inuse"[^}]*\} 0`,
		`db_sql_connection_wait_total\{[^}]*pool="sql"[^}]*\} 0`,
		`db_sql_connection_wait_total\{[^}]*pool="river"[^}]*\} 0`,
	} {
		assert.Regexp(t, series, text)
	}
}

// exactArgs are the args of a job whose numbers float64 does not hold.
type exactArgs struct {
	ID    int64       `json:"id"`
	Price json.Number `json:"price"`
}

func (exactArgs) Kind() string { return "exact_numbers" }

// river's InsertMany gives the args of its jobs as the text of an array, which pgx decodes and encodes again, and no
// number may lose a digit on the way. The args are compared as text, since a decoded number would lose the same one.
func TestABatchOfJobsKeepsItsNumbersAsTheyAreWritten(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())

	_, err := testhelper.RiverClientOn(t, env.SQLDB).InsertMany(t.Context(), []river.InsertManyParams{
		{Args: exactArgs{ID: 9007199254740993, Price: "1234567890.123456789"}},
	})

	require.NoError(t, err)
	stored := lo.Map(env.JobRowsOf(t, exactArgs{}.Kind()), func(row *rivertype.JobRow, _ int) string { return string(row.EncodedArgs) })
	assert.Equal(t, []string{`{"id": 9007199254740993, "price": 1234567890.123456789}`}, stored)
}
