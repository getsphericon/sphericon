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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
)

func TestBroadcastCountsMachineOpenedMessagesBesideHumanOpens(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = 0 }))
	ctx := t.Context()
	api := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	check := func(machine, human int32) {
		t.Helper()
		report, err := api.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: fixtures.BroadcastSentUntrackedID})
		require.NoError(t, err)
		assert.Zero(t, report.EventsRetentionDays)
		require.False(t, report.MachineOpenedCount.Null)
		assert.Equal(t, machine, report.MachineOpenedCount.Value.Value)
		assert.Equal(t, human, report.OpenedCount.Value.Value)
		assert.InDelta(t, human, report.OpenRate.Value.Value, 1e-6)
		detail, err := site.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.AcmePublicID, ID: fixtures.BroadcastSentUntrackedID})
		require.NoError(t, err)
		assert.Zero(t, detail.Stats.EventsRetentionDays)
		require.False(t, detail.Stats.MachineOpenedCount.Null)
		assert.Equal(t, machine, detail.Stats.MachineOpenedCount.Value.Value)
		assert.Equal(t, human, detail.Stats.OpenedCount.Value.Value)
		assert.InDelta(t, human, detail.Stats.OpenRate.Value.Value, 1e-6)
	}
	path := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)
	hit(t, env, path, scannerUA, personAddr)
	hit(t, env, path, personUA, relayAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	check(1, 0)
	hit(t, env, path, personUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	check(1, 1)

	// Message retention freezes the human figures and deletes the message. Its Events survive.
	prune := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), time.Hour, messageretention.Batch, time.Now)
	_, err := prune.Prune(ctx, fixtures.AcmeID, messageretention.Budget)
	require.NoError(t, err)
	check(1, 1)
}
