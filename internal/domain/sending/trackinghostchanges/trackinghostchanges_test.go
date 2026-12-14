package trackinghostchanges_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/ent/trackinghostchange"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackinghostchanges"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// logged is what the log holds for a host, in log order.
func logged(t *testing.T, env *testhelper.TestEnv, host string) []trackinghostchange.State {
	t.Helper()
	rows, err := env.DB.TrackingHostChange.Query().
		Where(trackinghostchange.Host(host)).
		Order(ent.Asc(trackinghostchange.FieldID)).
		All(t.Context())
	require.NoError(t, err)
	states := make([]trackinghostchange.State, len(rows))
	for i, r := range rows {
		states[i] = r.State
	}
	return states
}

// A host that leaves the verified states is reported as removed, so the edge tears it down.
func TestAHostThatFallsBackToPendingIsRemoved(t *testing.T) {
	env := testhelper.Setup(t)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the host falling back to pending is the state change the hook must log as the host removed
		return tx.Scoped(fixtures.UmbrellaID).TrackingDomain().
			UpdateOneID(fixtures.TrackingDomainServingID).
			SetServingState(trackingdomain.ServingStatePending).Exec(t.Context())
	})

	serving := logged(t, env, fixtures.TrackingDomainServingHost)
	assert.Equal(t, []trackinghostchange.State{trackinghostchange.StateRemoved}, serving)
}

// A deleted host that was verified is removed; one that never was has nothing to take back.
func TestDeletingAHostLogsItOnlyWhenItWasVerified(t *testing.T) {
	env := testhelper.Setup(t)
	for _, id := range []int64{fixtures.TrackingDomainRetiredID, fixtures.TrackingDomainReplacementID} {
		env.Feed(t, func(tx *ent.Client) error {
			// test writes: the delete of a verified or of a never verified host is the change the hook logs only for the verified one
			return tx.Scoped(fixtures.UmbrellaID).TrackingDomain().DeleteOneID(id).Exec(t.Context())
		})
	}

	retired := logged(t, env, fixtures.TrackingDomainRetiredHost)
	assert.Equal(t, []trackinghostchange.State{trackinghostchange.StateRemoved}, retired)
	replacement := logged(t, env, fixtures.TrackingDomainReplacementHost)
	assert.Empty(t, replacement)
}

func TestACreatedHostIsLoggedOnlyWhenItIsAlreadyVerified(t *testing.T) {
	env := testhelper.Setup(t)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the create of a host not yet verified is the change the hook logs nothing for
		return tx.Scoped(fixtures.KramericaID).TrackingDomain().Create().
			SetHost("new-pending.kramerica.test").SetServingState(trackingdomain.ServingStatePending).SetRotationState(trackingdomain.RotationStateCurrent).SetOwnershipToken("pending-token").Exec(t.Context())
	})
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the create of a host already DNS verified is the change the hook logs as verified
		return tx.Scoped(fixtures.KramericaID).TrackingDomain().Create().SetHost("new-dns.kramerica.test").
			SetRotationState(trackingdomain.RotationStateRetired).SetServingState(trackingdomain.ServingStateDNSVerified).SetOwnershipToken("dns-token").Exec(t.Context())
	})

	pending := logged(t, env, "new-pending.kramerica.test")
	assert.Empty(t, pending)
	verified := logged(t, env, "new-dns.kramerica.test")
	assert.Equal(t, []trackinghostchange.State{trackinghostchange.StateDNSVerified}, verified)
}

// A change of role keeps the host served: a retired host still serves what was sent on it.
func TestRetiringAServingHostLogsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the retirement of the serving host is the change the hook must log nothing for
		return tx.Scoped(fixtures.UmbrellaID).TrackingDomain().
			UpdateOneID(fixtures.TrackingDomainServingID).
			SetRotationState(trackingdomain.RotationStateRetired).Exec(t.Context())
	})

	serving := logged(t, env, fixtures.TrackingDomainServingHost)
	assert.Empty(t, serving)
}

// A log row written outside the transaction of its change is a separate statement: a
// crash between the two loses the change. The plain client refuses such a change.
func TestPlainClientRefusesAChangeToAVerifiedHost(t *testing.T) {
	// env.DB is the plain client, as production builds it: it carries the Guards.
	client := testhelper.Setup(t).DB

	// test writes: the guard refuses this write
	err := testhelper.UnscopedOf(client).TrackingDomain.UpdateOneID(fixtures.TrackingDomainServingID).
		SetServingState(trackingdomain.ServingStatePending).Exec(t.Context())
	require.ErrorIs(t, err, trackinghostchanges.ErrNeedsTransaction)

	// test writes: the guard refuses this delete
	err = testhelper.UnscopedOf(client).TrackingDomain.DeleteOneID(fixtures.TrackingDomainRetiredID).Exec(t.Context())
	require.ErrorIs(t, err, trackinghostchanges.ErrNeedsTransaction)
}

// Serving is the query the host gate and the recheck job use: a verified state serves in any
// role, retired included, and a pending one does not.
func TestServingSelectsVerifiedHostsInAnyRole(t *testing.T) {
	env := testhelper.Setup(t)

	ids, err := env.Unscoped.TrackingDomain.Query().Where(trackinghostchanges.Serving()).IDs(t.Context())
	require.NoError(t, err)

	assert.Contains(t, ids, int64(fixtures.TrackingDomainServingID))
	assert.Contains(t, ids, int64(fixtures.TrackingDomainDNSVerifiedID))
	assert.Contains(t, ids, int64(fixtures.TrackingDomainRetiredID))
	assert.NotContains(t, ids, int64(fixtures.TrackingDomainReplacementID))
	assert.NotContains(t, ids, int64(fixtures.TrackingDomainClaimID))
}

// A change to a host is logged in whatever transaction it runs in, not only the bus's: the change
// and its log row commit together.
func TestAChangeInAnyTransactionIsLogged(t *testing.T) {
	client := testhelper.Setup(t).DB
	ctx := t.Context()
	host := testhelper.UnscopedOf(client).TrackingDomain.GetX(ctx, fixtures.TrackingDomainServingID).Host
	logged := func() int {
		return client.TrackingHostChange.Query().Where(trackinghostchange.Host(host)).CountX(ctx)
	}
	before := logged()
	tx, err := client.Tx(ctx)
	require.NoError(t, err)

	// test writes: a Tracking host change in a plain transaction being logged is the subject
	err = testhelper.UnscopedOf(tx.Client()).TrackingDomain.UpdateOneID(fixtures.TrackingDomainServingID).SetServingState(trackingdomain.ServingStatePending).Exec(ctx)
	require.NoError(t, err)
	err = tx.Commit()
	require.NoError(t, err)

	after := logged()
	assert.Equal(t, before+1, after)
}
