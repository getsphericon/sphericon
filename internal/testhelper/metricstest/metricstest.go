// Package metricstest scrapes the real /metrics handler for tests and reads its Prometheus
// exposition.
package metricstest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Scrape is one Prometheus exposition body taken from the real /metrics handler.
type Scrape string

// StartMetrics installs the real telemetry pipeline (global OTel providers plus
// the Prometheus handler) for this test, so instruments registered afterwards
// show up in Scrape. testhelper.InstallOtel restores the globals and shuts it down.
func StartMetrics(t *testing.T) {
	t.Helper()
	testhelper.InstallOtel(t, func(ctx context.Context) (func(context.Context) error, error) {
		return telemetry.Setup(ctx, &config.Config{OtelServiceName: "sphericon-test"}, "test", buildinfo.Info{})
	})
}

// ScrapeMetrics reads /metrics through the same handler the metrics listener serves.
func ScrapeMetrics(t *testing.T) Scrape {
	t.Helper()
	rec := httptest.NewRecorder()
	telemetry.MetricsHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.Metrics, nil))
	body, err := io.ReadAll(rec.Result().Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code, string(body))
	return Scrape(body)
}

// Value returns the sample value of the counter, gauge or untyped metric name, or the sample count
// of the histogram, whose labels include every key/value of labels (other labels, such as the OTel scope ones, are ignored); the test
// fails when there is none.
func (s Scrape) Value(t *testing.T, name string, labels map[string]string) float64 {
	t.Helper()
	for _, metric := range s.families(t)[name].GetMetric() {
		have := map[string]string{}
		for _, label := range metric.GetLabel() {
			have[label.GetName()] = label.GetValue()
		}
		if matches(have, labels) {
			switch {
			case metric.GetCounter() != nil:
				return metric.GetCounter().GetValue()
			case metric.GetGauge() != nil:
				return metric.GetGauge().GetValue()
			case metric.GetHistogram() != nil:
				return float64(metric.GetHistogram().GetSampleCount())
			default:
				return metric.GetUntyped().GetValue()
			}
		}
	}
	require.Failf(t, "metric not found", "%s%v in scrape:\n%s", name, labels, string(s))
	return 0
}

// Reader is Value bound to t, for a test that asserts on a value it reads in the same statement:
// the assertion is then not passed t twice (the ast-grep rule read-before-go-assertion).
func (s Scrape) Reader(t *testing.T) func(name string, labels map[string]string) float64 {
	t.Helper()
	return func(name string, labels map[string]string) float64 {
		t.Helper()
		return s.Value(t, name, labels)
	}
}

// LabelValues returns the values the label holds across every sample of every metric of the
// scrape, so a test asserts what a label says rather than a substring of the whole body, where a
// number such as a duration may hold the same digits.
func (s Scrape) LabelValues(t *testing.T, label string) []string {
	t.Helper()
	var values []string
	for _, family := range s.families(t) {
		for _, metric := range family.GetMetric() {
			for _, l := range metric.GetLabel() {
				if l.GetName() == label {
					values = append(values, l.GetValue())
				}
			}
		}
	}
	return values
}

// families parses the scrape into its metric families, keyed by name.
func (s Scrape) families(t *testing.T) map[string]*dto.MetricFamily {
	t.Helper()
	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(strings.NewReader(string(s)))
	require.NoError(t, err)
	return families
}

// matches reports whether have carries every key/value of want.
func matches(have, want map[string]string) bool {
	for k, v := range want {
		if got, ok := have[k]; !ok || got != v {
			return false
		}
	}
	return true
}
