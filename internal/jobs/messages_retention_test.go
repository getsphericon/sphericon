package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The daily tick queues a prune for each Workspace with something past the window, and each
// prune deletes its Workspace's expired messages (ADR 0143, ADR 0144).
func TestTheMessageRetentionTickFansOutAPrunePerWorkspace(t *testing.T) {
	later := time.Now().Add(1000 * 24 * time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return later }))
	ctx := t.Context()
	left := env.DB.OutboundMessage.Query().Where(
		outboundmessage.KindIn(outboundmessage.KindAutomation, outboundmessage.KindTransactional, outboundmessage.KindConfirmation),
		outboundmessage.StatusNEQ(outboundmessage.StatusPending),
	)
	var withExpired []int64
	require.NoError(t, left.Clone().Unique(true).Select(outboundmessage.FieldWorkspaceID).Scan(ctx, &withExpired))
	require.ElementsMatch(t, []int64{
		fixtures.AcmeID, fixtures.GlobexID, fixtures.InitechID, fixtures.HooliID, fixtures.KramericaID,
		fixtures.BrightpathID, fixtures.GothamID, fixtures.EmporiumID, fixtures.MeterID, fixtures.LumonID,
	}, withExpired, "the fixtures hold messages that left pending in several Workspaces")

	env.EnqueueJob(t, jobs.PruneMessagesArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneMessagesArgs{})
	queued := queuedArgs[jobs.PruneWorkspaceMessagesArgs](t, env, jobs.PruneWorkspaceMessagesArgs{}.Kind())
	pruned := lo.Map(queued, func(args jobs.PruneWorkspaceMessagesArgs, _ int) int64 { return args.WorkspaceID })
	assert.Equal(t, lo.Uniq(pruned), pruned, "one prune per Workspace")
	// Those Workspaces, and the ones whose finished Broadcasts alone are past the window.
	assert.ElementsMatch(t, []int64{
		fixtures.AcmeID, fixtures.GlobexID, fixtures.InitechID, fixtures.HooliID, fixtures.KramericaID,
		fixtures.BrightpathID, fixtures.GothamID, fixtures.EmporiumID, fixtures.MeterID, fixtures.LumonID,
		fixtures.UmbrellaID, fixtures.DunderID, fixtures.BazaarID, fixtures.MercadoID, fixtures.SoukID,
		fixtures.MeridianID, fixtures.PinewoodID, fixtures.LedgerID,
	}, pruned, "one prune per Workspace with expired messages")

	env.PerformEnqueuedJobs(t, jobs.PruneWorkspaceMessagesArgs{})
	gone := left.Clone().IDsX(ctx)
	assert.Empty(t, gone, "every Automation, Transactional and confirmation message that left pending is past the window and gone")
}
