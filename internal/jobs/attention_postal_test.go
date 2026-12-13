package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/attentionitem"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// setPostalAddressBack saves Acme's fixture address again, as its Owner does in the Workspace settings.
func setPostalAddressBack(t *testing.T, env *testhelper.TestEnv, address *postaladdress.Address) {
	t.Helper()
	ctx := t.Context()
	member, err := testhelper.Module[*memberships.Module](env).Scope(ctx, env.User(t, fixtures.OwnerJohnID), fixtures.AcmeID)
	require.NoError(t, err)
	ws := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
	_, err = testhelper.Module[*workspaceview.UseCase](env).Update(ctx, member.Scope, memberships.Caller{Membership: member.Membership},
		workspaceview.UpdateInput{Revision: new(ws.Revision), Name: ws.Name, PostalAddress: patch.Set(*address)})
	require.NoError(t, err)
}

// A Workspace without a postal address sends no marketing email (ADR 0209): its item is about the
// Workspace itself, dated from the first observation that finds it. Fixtures: Acme has email
// Integrations and an address.
func TestAMissingPostalAddressDeliversTheWorkspace(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	acme := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
	address := workspaces.PostalAddress(acme)
	require.NotNil(t, address)
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	env.ClearPostalAddress(t, fixtures.AcmeID)
	clock.Advance(time.Minute)
	firstObservation := clock.Now()

	deliveries := tick()
	opened := deliveryFor(t, deliveries, events.NameAttentionOpened, "postalAddressMissing", testhelper.ID(fixtures.AcmeID))
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Equal(t, firstObservation, opened.Data.StartedAt)
	require.Nil(t, opened.Data.ResolvedAt)
	require.Empty(t, tick())

	setPostalAddressBack(t, env, address)
	clock.Advance(time.Minute)
	deliveries = tick()
	resolved := deliveryFor(t, deliveries, events.NameAttentionResolved, "postalAddressMissing", testhelper.ID(fixtures.AcmeID))
	require.Equal(t, opened.Data.Object, resolved.Data.Object)
	require.Equal(t, firstObservation, resolved.Data.StartedAt)
	require.Equal(t, new(clock.Now()), resolved.Data.ResolvedAt)
}

// The blocked set an observer recorded while a missing postal address was a notice lacks it: the next
// observation publishes it once. Fixtures: Acme's address is cleared before its first observation,
// whose stored set is then put back to what such an observer left.
func TestAWorkspaceAlreadyWithoutAPostalAddressDeliversItOnTheNextRun(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.ClearPostalAddress(t, fixtures.AcmeID)
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	_, err := env.Unscoped.AttentionItem.Delete().Where(attentionitem.Kind("postalAddressMissing")).Exec(ctx)
	require.NoError(t, err)

	deliveries := tick()

	opened := deliveryFor(t, deliveries, events.NameAttentionOpened, "postalAddressMissing", testhelper.ID(fixtures.AcmeID))
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Empty(t, tick())
}

// A Sending domain without DMARC degrades its bulk mail and is not published (ADR 0209).
// Fixtures: mail.acme.com is verified and its last lookup found a record.
func TestASendingDomainWithoutDMARCDeliversNothing(t *testing.T) {
	env := testhelper.Setup(t)
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.SendingDomain().UpdateOneID(fixtures.SendingDomainVerifiedID).ClearDmarcFoundAt().Exec(t.Context()))

	deliveries := tick()

	require.Empty(t, deliveries)
}
