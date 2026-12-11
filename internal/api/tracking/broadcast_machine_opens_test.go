package tracking_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestBroadcastCountsMachineOpenedMessagesBesideHumanOpens(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	api := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	check := func(machine, human int32, rate float64) {
		t.Helper()
		report, err := api.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastSentUntrackedID)})
		require.NoError(t, err)
		require.False(t, report.Response.MachineOpenedCount.Null)
		assert.Equal(t, machine, report.Response.MachineOpenedCount.Value.Value)
		assert.Equal(t, human, report.Response.OpenedCount.Value.Value)
		assert.InDelta(t, rate, report.Response.OpenRate.Value.Value, 1e-6)
		detail, err := site.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentUntrackedID)})
		require.NoError(t, err)
		assert.Equal(t, machine, detail.Stats.MachineOpenedCount.Value)
		assert.Equal(t, human, detail.Stats.OpenedCount.Value)
		assert.InDelta(t, rate, detail.Stats.OpenRate.Value, 1e-6)
	}
	path := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)
	hit(t, env, path, scannerUA, personAddr)
	hit(t, env, path, personUA, relayAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	check(1, 0, 0)
	hit(t, env, path, personUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	check(1, 1, 1)
}

// Every Event is kept (ADR 0215): an email Broadcast 500 days old still has its machine opens
// counted on /site and /api, and neither says how long Events are kept.
func TestAnEmailBroadcast500DaysOldKeepsItsMachineOpenCount(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	ctx := t.Context()
	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	clock.Advance(500 * 24 * time.Hour)
	report, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).
		BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastSentUntrackedID)})
	require.NoError(t, err)
	detail, err := env.SiteActor(t, fixtures.OwnerJohnEmail).
		SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentUntrackedID)})
	require.NoError(t, err)

	require.False(t, report.Response.MachineOpenedCount.Null)
	assert.Equal(t, int32(1), report.Response.MachineOpenedCount.Value.Value)
	assert.Equal(t, int32(1), detail.Stats.MachineOpenedCount.Value)
	reportKeys, statsKeys := keysOf(t, &report.Response), keysOf(t, &detail.Stats)
	assert.NotContains(t, reportKeys, "eventsRetentionDays")
	assert.NotContains(t, statsKeys, "eventsRetentionDays")
}

// keysOf is the keys of v's JSON object.
func keysOf(t *testing.T, v json.Marshaler) []string {
	t.Helper()
	var fields map[string]json.RawMessage
	raw := testhelper.JSONOf(t, v)
	require.NoError(t, json.Unmarshal([]byte(raw), &fields))
	return lo.Keys(fields)
}
