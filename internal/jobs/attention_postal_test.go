package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// savePostalAddress saves the postal address of JcPostlessObserved as its Owner does in the Workspace settings.
func savePostalAddress(t *testing.T, env *testhelper.TestEnv, address postaladdress.Address) {
	t.Helper()
	ctx := t.Context()
	member, err := testhelper.Module[*memberships.Module](env).Scope(ctx, env.User(t, fixtures.JcPostlessObservedOwnerID), fixtures.JcPostlessObservedID)
	require.NoError(t, err)
	ws := env.DB.Workspace.GetX(ctx, fixtures.JcPostlessObservedID)
	// test writes: saving the postal address is the transition under test: the missing-address attention item must close once the Owner saves one, which the next observation asserts
	_, err = testhelper.Module[*workspaceview.UseCase](env).Update(ctx, member.Scope, memberships.Caller{Membership: member.Membership},
		workspaceview.UpdateInput{Revision: new(ws.Revision), Name: ws.Name, PostalAddress: patch.Set(address)})
	require.NoError(t, err)
}

// A Workspace without a postal address sends no marketing email (ADR 0209): its item is about the
// Workspace itself, dated from the first observation that finds it. Fixtures: JcPostlessObserved has an
// email Integration and no address, and its endpoint already observes with a stored set that lacks the item.
func TestAMissingPostalAddressDeliversTheWorkspace(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	tick := attentionObserver(t, env, fixtures.WebhookJcPostlessObservedID)
	firstObservation := clock.Now()

	deliveries := tick()
	opened := deliveryFor(t, deliveries, orchestrationevents.NameAttentionOpened, "postalAddressMissing", testhelper.ID(fixtures.JcPostlessObservedID))
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Equal(t, firstObservation, opened.Data.StartedAt)
	require.Nil(t, opened.Data.ResolvedAt)
	require.Empty(t, tick())

	// test writes: the Owner saving the address is the change under test: it resolves the item the first observation opened.
	savePostalAddress(t, env, postaladdress.Address{Country: "US", Line1: "100 Market Street", Locality: "Springfield", Region: "IL", PostalCode: "62701"})
	clock.Advance(time.Minute)
	deliveries = tick()
	resolved := deliveryFor(t, deliveries, orchestrationevents.NameAttentionResolved, "postalAddressMissing", testhelper.ID(fixtures.JcPostlessObservedID))
	require.Equal(t, opened.Data.Object, resolved.Data.Object)
	require.Equal(t, firstObservation, resolved.Data.StartedAt)
	require.Equal(t, new(clock.Now()), resolved.Data.ResolvedAt)
}

// The blocked set an observer recorded while a missing postal address was a notice lacks it: the next
// observation publishes it once. Fixtures: JcPostlessObserved, as above.
func TestAWorkspaceAlreadyWithoutAPostalAddressDeliversItOnTheNextRun(t *testing.T) {
	env := testhelper.Setup(t)
	tick := attentionObserver(t, env, fixtures.WebhookJcPostlessObservedID)

	deliveries := tick()

	opened := deliveryFor(t, deliveries, orchestrationevents.NameAttentionOpened, "postalAddressMissing", testhelper.ID(fixtures.JcPostlessObservedID))
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Empty(t, tick())
}

// A Sending domain without DMARC degrades its bulk mail and is not published (ADR 0209).
// Fixtures: JtNoDmarc's Sending domain is verified and its last lookup found no record; its endpoint already
// observes with a stored set that lacks any item.
func TestASendingDomainWithoutDMARCDeliversNothing(t *testing.T) {
	env := testhelper.Setup(t)
	tick := attentionObserver(t, env, fixtures.WebhookJtNoDmarcID)

	deliveries := tick()

	require.Empty(t, deliveries)
}

// A Workspace that must still state its Consent statement is about the Workspace itself, as a
// missing postal address is, and its item is delivered once (ADR 0268). Fixtures: JcPostlessObserved
// has an email Integration and no address, so it is given one, and its fixture statement is
// cleared so the rule asks for one: the statement is the one item.
func TestAMissingConsentStatementDeliversTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: an address and no statement make the Consent statement the one thing required, which the observation under test reads
	env.DB.Workspace.UpdateOneID(fixtures.JcPostlessObservedID).SetPostalCountry("US").SetPostalLine1("100 Market Street").ClearConsentStatedAt().ExecX(t.Context())
	tick := attentionObserver(t, env, fixtures.WebhookJcPostlessObservedID)

	deliveries := tick()

	opened := deliveryFor(t, deliveries, orchestrationevents.NameAttentionOpened, "consentStatementMissing", testhelper.ID(fixtures.JcPostlessObservedID))
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Empty(t, tick())
}
