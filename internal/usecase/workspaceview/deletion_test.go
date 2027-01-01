package workspaceview_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

var deletedBy = events.Actor{Kind: events.ActorUser}

func TestDeletingTwiceKeepsTheFirstDeletionTime(t *testing.T) {
	testClock := testhelper.NewClock(time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(testClock.Now))
	m := testhelper.Module[*workspaceview.UseCase](env)
	s := scoped.New(env.DB, fixtures.InitechID)

	first, err := m.Delete(t.Context(), s, deletedBy)
	require.NoError(t, err)
	recorded := env.AuditEntries(t, fixtures.InitechID, auditaction.WorkspaceDelete)
	require.NotEmpty(t, recorded, "the first delete is recorded")
	testClock.Advance(24 * time.Hour)
	second, err := m.Delete(t.Context(), s, deletedBy)
	require.NoError(t, err)

	require.NotNil(t, first.Workspace.DiscardedAt)
	require.NotNil(t, second.Workspace.DiscardedAt)
	assert.True(t, first.Workspace.DiscardedAt.Equal(*second.Workspace.DiscardedAt), "the window does not restart")
	after := env.AuditEntries(t, fixtures.InitechID, auditaction.WorkspaceDelete)
	assert.Equal(t, recorded, after, "the second delete moves nothing, so it records nothing")
}
