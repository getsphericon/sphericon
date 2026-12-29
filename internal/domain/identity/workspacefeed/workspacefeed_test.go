package workspacefeed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A position taken outside a transaction would be a second statement: a crash between
// the two loses the change, and two of them can commit out of order. The plain client
// refuses such a change, so every path goes through a transaction.
func TestPlainClientRefusesAChangeToTheFeed(t *testing.T) {
	// env.DB is the plain client, as production builds it: it carries the Guards.
	client := testhelper.Setup(t).DB

	// test writes: the plain client's Workspace create is the write the feed hook refuses outside a transaction
	_, err := client.Workspace.Create().SetName("Plain").Save(t.Context())
	require.ErrorIs(t, err, workspacefeed.ErrNeedsTransaction)

	// test writes: the plain client's owner email change is the write the feed hook refuses outside a transaction
	err = client.User.UpdateOneID(fixtures.OwnerJohnID).SetEmail("moved@plain.test").Exec(t.Context())
	require.ErrorIs(t, err, workspacefeed.ErrNeedsTransaction)
}

// A change to the feed takes its position in whatever transaction it runs in, not only the
// bus's: the change and its position commit together.
func TestAChangeInAnyTransactionTakesAPosition(t *testing.T) {
	client := testhelper.Setup(t).DB
	ctx := t.Context()
	feed := workspaces.NewFeed()
	before, err := feed.TopPosition(ctx, client)
	require.NoError(t, err)
	tx, err := client.Tx(ctx)
	require.NoError(t, err)

	// test writes: an owner change in a plain transaction taking a feed position is the subject
	err = tx.User.UpdateOneID(fixtures.OwnerJohnID).SetEmail("moved@tx.test").Exec(ctx)
	require.NoError(t, err)
	err = tx.Commit()
	require.NoError(t, err)

	after, err := feed.TopPosition(ctx, client)
	require.NoError(t, err)
	assert.Greater(t, after, before)
}

// A Workspace's entry names its Organization, so the Workspace takes a position when it is put in
// one and when that one is renamed, and no other Workspace does.
func TestAWorkspaceMovesWithItsOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	position := func(id int64) int64 {
		return env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(id)).OnlyX(ctx).FeedPosition
	}
	globex := position(fixtures.GlobexID)
	acme := position(fixtures.AcmeID)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the rename of an Organization is the subject
		return tx.Organization.UpdateOneID(fixtures.AcmeOrganizationID).SetName("Acme Renamed").Exec(ctx)
	})
	renamed := position(fixtures.AcmeID)

	assert.Greater(t, renamed, acme)
	assert.Equal(t, globex, position(fixtures.GlobexID))

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: a Workspace taken out of its Organization, as the release before this one leaves it
		return tx.Workspace.UpdateOneID(fixtures.AcmeID).ClearOrganizationID().Exec(ctx)
	})
	cleared := position(fixtures.AcmeID)
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: a Workspace put into an Organization is the subject
		return tx.Workspace.UpdateOneID(fixtures.AcmeID).SetOrganizationID(fixtures.GlobexOrganizationID).Exec(ctx)
	})

	assert.Greater(t, position(fixtures.AcmeID), cleared)
}
