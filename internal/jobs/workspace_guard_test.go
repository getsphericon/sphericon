package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// enqueueIn queues args through the bus in a transaction of Acme, as every producer does.
func enqueueIn(t *testing.T, env *testhelper.TestEnv, args broadcasts.SendArgs) error {
	t.Helper()
	return env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
		return env.Bus.EnqueueIn(t.Context(), ts, args, nil)
	})
}

// A job of a Workspace queued without its Workspace is refused, so none waits where the erase of
// its Workspace would never find it; one that names it is queued.
func TestAJobOfAWorkspaceIsQueuedOnlyWithItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	unnamed := enqueueIn(t, env, broadcasts.SendArgs{BroadcastID: fixtures.BroadcastDraftID})
	named := enqueueIn(t, env, broadcasts.SendArgs{WorkspaceID: fixtures.AcmeID, BroadcastID: fixtures.BroadcastDraftID})

	require.ErrorIs(t, unnamed, jobs.ErrNoWorkspace)
	require.NoError(t, named)
	queued := queuedArgs[broadcasts.SendArgs](t, env, broadcasts.SendArgs{}.Kind())
	broadcastIDs := lo.Map(queued, func(args broadcasts.SendArgs, _ int) int64 { return args.BroadcastID })
	require.Equal(t, []int64{fixtures.BroadcastDraftID}, broadcastIDs)
	assert.EqualValues(t, fixtures.AcmeID, queued[0].WorkspaceID)
}
