package workspaces_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A new Workspace takes the next service feed position as it is created (ADR 0062), held in its
// standing beside it (ADR 0168), which the creation makes.
func TestCreationGivesTheWorkspaceItsStandingWithAFeedPosition(t *testing.T) {
	env := testhelper.Setup(t)
	top, err := workspaces.NewFeed().TopPosition(t.Context(), env.DB)
	require.NoError(t, err)

	var ws *ent.Workspace
	err = env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		var err error
		// test writes: the Workspace's creation is the operation under test
		ws, err = testhelper.Module[*workspaces.Module](env).CreateIn(t.Context(), tx, workspaces.NewWorkspace{Name: "Fresh", OrganizationID: fixtures.AcmeOrganizationID})
		return err
	})

	require.NoError(t, err)
	standing, err := env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(ws.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, top+1, standing.FeedPosition)
	assert.Nil(t, standing.SetupCompletedAt)
}

// On a new Instance no Workspace holds a feed position yet: the top one is 0, so the first Workspace
// takes 1.
func TestTheTopFeedPositionOfAnInstanceWithoutWorkspacesIsZero(t *testing.T) {
	sqlDB, err := sql.Open("pgx", testhelper.EmptyDBURL(t))
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(sqlDB, "empty instance") })
	_, err = db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)

	top, err := workspaces.NewFeed().TopPosition(t.Context(), entclient.Core.New(sqlDB))

	require.NoError(t, err)
	assert.Zero(t, top)
}
