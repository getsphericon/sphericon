package testhelper

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// AfterDeletion is the instant that falls ago after the Workspace was deleted: where a test stands the
// Instance's clock to meet a deleted fixture Workspace inside its window or past it. The deleted fixture
// Workspaces (Doomed, Razed, RazedSecond, Elder) are deleted at a time that moves with the load, so the
// clock follows the row rather than a date of the test's.
func (env *TestEnv) AfterDeletion(tb testing.TB, workspaceID int64, ago time.Duration) time.Time {
	tb.Helper()
	ws, err := env.DB.Workspace.Get(tb.Context(), workspaceID)
	require.NoError(tb, err)
	require.NotNil(tb, ws.DiscardedAt, "the fixture Workspace is deleted")
	return ws.DiscardedAt.Add(ago)
}

// RestoreDoomed restores Doomed as its Owner does, through the production restore (ADR 0043): a test
// of what a deleted Workspace refuses starts from the fixture row and ends here, where the refusal
// lifts.
func (env *TestEnv) RestoreDoomed(tb testing.TB) {
	tb.Helper()
	// test writes: the helper is the restore of Doomed whose lifting of the refusal callers assert
	_, err := Module[*workspaceview.UseCase](env).Restore(tb.Context(), workspaceview.RestoreInput{
		UserID: fixtures.DoomedOwnerID, WorkspaceID: fixtures.DoomedID, Actor: events.Actor{Kind: events.ActorUser},
	})
	require.NoError(tb, err)
}

// DeleteFading deletes Fading, a live fixture Workspace, through the production deletion (ADR 0043): a test whose subject is the live-to-deleted transition of a Workspace starts live here
// and ends in the window, where a refusal begins.
func (env *TestEnv) DeleteFading(tb testing.TB) {
	tb.Helper()
	// test writes: the helper is the live-to-deleted transition of Fading that callers assert the refusals after
	_, err := Module[*workspaceview.UseCase](env).Delete(tb.Context(), scoped.New(env.DB, fixtures.FadingID),
		events.Actor{Kind: events.ActorUser})
	require.NoError(tb, err)
}

// RestoreFading restores Fading as its Owner does, through the production restore.
func (env *TestEnv) RestoreFading(tb testing.TB) {
	tb.Helper()
	// test writes: the helper is the restore of Fading whose lifting of the refusal callers assert
	_, err := Module[*workspaceview.UseCase](env).Restore(tb.Context(), workspaceview.RestoreInput{
		UserID: fixtures.FadingOwnerID, WorkspaceID: fixtures.FadingID, Actor: events.Actor{Kind: events.ActorUser},
	})
	require.NoError(tb, err)
}
