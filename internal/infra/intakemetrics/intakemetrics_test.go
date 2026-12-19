package intakemetrics_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// Every combination of labels reports 0 from the start, so an idle Instance shows its series
// as zeros (ADR 0260).
func TestEverySeriesStartsAtZero(t *testing.T) {
	metricstest.StartMetrics(t)
	value := metricstest.ScrapeMetrics(t).Reader(t)

	for _, entry := range intakemetrics.Entries() {
		labels := map[string]string{"channel": string(entry.Channel), "platform": string(entry.Platform)}
		assert.Zero(t, value("ingest_events_received_total", labels), "received %v", labels)
		assert.Zero(t, value("ingest_events_written_total", labels), "written %v", labels)
		for _, reason := range intakemetrics.Reasons.Members() {
			refused := map[string]string{"channel": labels["channel"], "platform": labels["platform"], "reason": string(reason)}
			assert.Zero(t, value("ingest_refusals_total", refused), "refused %v", refused)
		}
	}
	for _, op := range intakemetrics.Ops.Members() {
		for _, origin := range intakemetrics.Origins.Members() {
			labels := map[string]string{"op": string(op), "origin": string(origin)}
			assert.Zero(t, value("contacts_writes_total", labels), "contact writes %v", labels)
		}
	}
}

func TestThirdPartyPlatformMetricsShareABoundedLabel(t *testing.T) {
	assert.Equal(t, intakemetrics.PlatformOther, intakemetrics.SourceEntry("example-cdp").Platform)
}

func TestContactOriginLabelsFollowTheSchema(t *testing.T) {
	assert.ElementsMatch(t, contactsource.Source("").Values(), intakemetrics.Origins.Values())
}
