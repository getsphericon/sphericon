package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace list is the console's most frequent read: it runs the same number of queries for a
// User of one Workspace and of several, each with a Hold, a Send cap and a serving Tracking domain,
// and every row still carries them.
func TestSiteWorkspacesListRunsTheSameQueriesForOneWorkspaceAndSeveral(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	all := []int64{fixtures.AcmeID, fixtures.GlobexID, fixtures.InitechID}
	for _, ws := range all {
		env.DB.Workspace.UpdateOneID(ws).SetSendCap(5000).ExecX(ctx)
		s := env.DB.Scoped(ws)
		// test writes: a Hold on every Workspace is the state whose cost the list is measured on.
		require.NoError(t, s.Hold().Create().SetKey("freeze").SetReasonCode("review").SetMessage("Sending is paused for now.").
			SetSetBy("service-a").SetExpiresAt(time.Now().Add(time.Hour)).Exec(ctx))
	}
	// Every Workspace has a current Tracking domain in the fixtures; make each one serve.
	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		for _, ws := range all {
			err := tx.Scoped(ws).TrackingDomain().Update().Where(trackingdomain.RoleEQ(trackingdomain.RoleCurrent)).
				SetState(trackingdomain.StateServing).SetServedAt(time.Now()).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	}))
	// Jane belongs to Globex alone; Mary to Acme and Globex, and here to Initech as well. None is under
	// a Two-factor requirement, whose grace read runs only for a Workspace that has one.
	// test writes: Mary belonging to several Workspaces is the state whose cost the list is measured on.
	require.NoError(t, env.DB.Membership.Create().SetUserID(fixtures.MemberMaryID).SetWorkspaceID(fixtures.InitechID).
		SetRole(membership.RoleMember).SetSource(membership.SourceInvitation).Exec(ctx))
	one := env.SiteActor(t, fixtures.OwnerJaneEmail)
	several := env.SiteActor(t, fixtures.MemberMaryEmail)
	n := testhelper.CountQueries(env)

	oneList, err := one.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	severalList, err := several.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	severalQueries := n.Load()

	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.GlobexID)}, listedWorkspaceIDs(oneList))
	assert.Equal(t, lo.Map(all, func(id int64, _ int) siteapi.EntityId { return testhelper.EID[siteapi.EntityId](id) }),
		listedWorkspaceIDs(severalList))
	for _, w := range append(oneList, severalList...) {
		assert.Equal(t, []string{"freeze"}, holdKeys(w.Holds), "a Hold")
		assert.False(t, w.SendCap.IsNull(), "a Send cap")
		assert.Positive(t, w.ShortLinkLength)
	}
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
