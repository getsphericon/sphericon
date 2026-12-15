package intakemetrics_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// Every combination of labels reports 0 from the start, so an idle Instance shows its four series
// as zeros rather than as no series (ADR 0260).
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

// The platform and origin labels name the closed enums of the schema, so a platform the Event
// sources accept, and a Contact source, can never be missing from the counters.
func TestEnumsFollowTheirSources(t *testing.T) {
	platforms := lo.Without(intakemetrics.Platforms.Values(), string(intakemetrics.PlatformNone))
	assert.ElementsMatch(t, eventsource.Platform("").Values(), platforms)
	assert.ElementsMatch(t, contact.Source("").Values(), intakemetrics.Origins.Values())
}
