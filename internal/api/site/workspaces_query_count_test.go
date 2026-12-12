package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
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
	// Jane belongs to Globex alone; Mary to Acme and Globex, as the fixtures have them. Each has a
	// fixture Hold, lapsed until the test lifts it.
	holdOf := map[int64]int64{fixtures.AcmeID: fixtures.HoldAcmeLapsedID, fixtures.GlobexID: fixtures.HoldGlobexLapsedID}
	for ws, hold := range holdOf {
		env.ExtendHold(ctx, ws, hold, time.Now().Add(time.Hour))
	}
	// test writes: no fixture gives a Workspace a Send cap or a serving current Tracking domain, the
	// state whose cost the list is measured on.
	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		for ws := range holdOf {
			if err := tx.Workspace.UpdateOneID(ws).SetSendCap(5000).Exec(ctx); err != nil {
				return err
			}
			err := tx.Scoped(ws).TrackingDomain().Update().Where(trackingdomain.RoleEQ(trackingdomain.RoleCurrent)).
				SetState(trackingdomain.StateServing).SetServedAt(time.Now()).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	}))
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
	assert.Equal(t, lo.Map([]int64{fixtures.AcmeID, fixtures.GlobexID}, func(id int64, _ int) siteapi.EntityId { return testhelper.EID[siteapi.EntityId](id) }),
		listedWorkspaceIDs(severalList))
	for _, w := range append(oneList, severalList...) {
		assert.NotEmpty(t, holdKeys(w.Holds), "a Hold")
		assert.False(t, w.SendCap.IsNull(), "a Send cap")
		assert.Positive(t, w.ShortLinkLength)
	}
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
