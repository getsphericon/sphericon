package workspaceview_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

var deletedBy = events.Actor{Kind: events.ActorUser}

func TestDeletingTwiceKeepsTheFirstDeletionTime(t *testing.T) {
	testClock := testhelper.NewClock(time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(testClock.Now))
	m := testhelper.Module[*workspaceview.UseCase](env)
	s := env.DB.Scoped(fixtures.InitechID)

	first, err := m.Delete(t.Context(), s, deletedBy, fixtures.InitechName)
	require.NoError(t, err)
	recorded := deleteEntries(t, env)
	require.NotEmpty(t, recorded, "the first delete is recorded")
	testClock.Advance(24 * time.Hour)
	second, err := m.Delete(t.Context(), s, deletedBy, fixtures.InitechName)
	require.NoError(t, err)

	require.NotNil(t, first.Workspace.DiscardedAt)
	require.NotNil(t, second.Workspace.DiscardedAt)
	assert.True(t, first.Workspace.DiscardedAt.Equal(*second.Workspace.DiscardedAt), "the window does not restart")
	after := deleteEntries(t, env)
	assert.Equal(t, recorded, after, "the second delete moves nothing, so it records nothing")
}

// deleteEntries are the ids of Initech's `workspace.delete` Audit entries.
func deleteEntries(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	ids, err := env.Unscoped.AuditEntry.Query().
		Where(auditentry.WorkspaceID(fixtures.InitechID), auditentry.Action(events.ActionWorkspaceDelete)).
		IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestDeleteRefusesAWrongName(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*workspaceview.UseCase](env)

	s := env.DB.Scoped(fixtures.InitechID)
	_, err := m.Delete(t.Context(), s, deletedBy, "not the name")
	require.ErrorIs(t, err, workspaces.ErrNameMismatch)

	active, err := m.Of(t.Context(), s)
	require.NoError(t, err)
	assert.Nil(t, active.Workspace.DiscardedAt)
}
