package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// The job is a trigger: at its clock it erases a Workspace whose window has passed.
func TestErasureJobTriggersTheModuleAtItsClock(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.AfterDeletion(t, fixtures.RazedID, testhelper.DeletionWindow+time.Hour)
	clock := func() time.Time { return now }
	deletion := workspacedeletion.New(env.DB, env.Bus, workspacedeletion.Modules{
		Workspaces: workspaces.New(env.DB, env.Bus, clock), Images: testhelper.Module[*images.Module](env),
		Invitations: testhelper.Module[*invitations.Module](env), Analytics: analyticsstore.New(env.Bus, clock),
	}, clock)
	w := jobs.NewPeriodicWorker[jobs.EraseWorkspacesArgs](&jobs.Deps{Deletion: deletion})

	require.NoError(t, w.Work(t.Context(), job(jobs.EraseWorkspacesArgs{})))

	ws := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	require.NotNil(t, ws.ErasedAt)
	assert.True(t, now.Equal(*ws.ErasedAt))
}
