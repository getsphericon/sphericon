package tracking_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
)

func TestBroadcastCountsMachineOpenedMessagesBesideHumanOpens(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = 0 }))
	ctx := t.Context()
	api := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	check := func(machine, human int32, rate float64) {
		t.Helper()
		report, err := api.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: fixtures.BroadcastSentUntrackedID})
		require.NoError(t, err)
		assert.Zero(t, report.EventsRetentionDays)
		require.False(t, report.MachineOpenedCount.Null)
		assert.Equal(t, machine, report.MachineOpenedCount.Value.Value)
		assert.Equal(t, human, report.OpenedCount.Value.Value)
		assert.InDelta(t, rate, report.OpenRate.Value.Value, 1e-6)
		detail, err := site.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.AcmeID, ID: fixtures.BroadcastSentUntrackedID})
		require.NoError(t, err)
		assert.Zero(t, detail.Stats.EventsRetentionDays)
		require.False(t, detail.Stats.MachineOpenedCount.Null)
		assert.Equal(t, machine, detail.Stats.MachineOpenedCount.Value.Value)
		assert.Equal(t, human, detail.Stats.OpenedCount.Value.Value)
		assert.InDelta(t, rate, detail.Stats.OpenRate.Value.Value, 1e-6)
	}
	path := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)
	hit(t, env, path, scannerUA, personAddr)
	hit(t, env, path, personUA, relayAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	check(1, 0, 0)
	hit(t, env, path, personUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	check(1, 1, 1)

	// Message retention freezes the human figures and deletes the message. Its Events survive.
	prune := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), time.Hour, drain.Size, time.Now)
	_, err := prune.Prune(ctx, fixtures.AcmeID, messageretention.Budget)
	require.NoError(t, err)
	check(1, 1, 1)
}

// The Broadcast began sending two days ago (fixtures/broadcasts.yml), so with Events kept three days
// its machine count is complete for one more day, and unknown after it, frozen or not.
func TestBroadcastMachineCountIsUnknownPastTheEventRetention(t *testing.T) {
	const retention = 3 * 24 * time.Hour
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = retention }))
	ctx := t.Context()
	api := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := func() (externalapi.NilOpenCount, siteapi.NilOpenCount) {
		t.Helper()
		report, err := api.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: fixtures.BroadcastSentUntrackedID})
		require.NoError(t, err)
		assert.Equal(t, int32(3), report.EventsRetentionDays)
		detail, err := site.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.AcmeID, ID: fixtures.BroadcastSentUntrackedID})
		require.NoError(t, err)
		assert.Equal(t, int32(3), detail.Stats.EventsRetentionDays)
		return report.MachineOpenedCount, detail.Stats.MachineOpenedCount
	}
	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	now := clock.Now()

	insideReport, insideDetail := read()
	clock.Advance(2 * 24 * time.Hour)
	pastReport, pastDetail := read()
	clock.Set(now)
	prune := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), time.Hour, drain.Size, clock.Now)
	_, err := prune.Prune(ctx, fixtures.AcmeID, messageretention.Budget)
	require.NoError(t, err)
	frozenReport, frozenDetail := read()
	clock.Advance(2 * 24 * time.Hour)
	frozenPastReport, frozenPastDetail := read()

	assert.Equal(t, int32(1), insideReport.Value.Value)
	assert.Equal(t, int32(1), insideDetail.Value.Value)
	assert.True(t, pastReport.Null, "past the horizon while the message rows still exist")
	assert.True(t, pastDetail.Null)
	assert.Equal(t, int32(1), frozenReport.Value.Value, "a frozen Broadcast keeps its machine count while its Events are kept")
	assert.Equal(t, int32(1), frozenDetail.Value.Value)
	assert.True(t, frozenPastReport.Null, "the frozen Broadcast keeps its horizon")
	assert.True(t, frozenPastDetail.Null)
}
