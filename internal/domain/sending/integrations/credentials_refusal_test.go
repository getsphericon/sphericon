package integrations_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// standingOf is what the provider says of the account Integration id sends through: its
// Connection's provider state (ADR 0327).
func standingOf(t *testing.T, s *ent.Scoped, id int64) *ent.ConnectionProviderState {
	t.Helper()
	return reload(t, s, id).Edges.Connection.Edges.ProviderState
}

func standing(env *testhelper.TestEnv) *integrations.Standing {
	return integrations.NewStanding(testhelper.Module[*connections.Module](env), time.Now)
}

// newCredentials is a save of new credentials of the Connection: it clears what the provider said of
// the old ones (ADR 0327), in the transaction of the bus that every save runs in.
func newCredentials(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, connectionID int64) {
	t.Helper()
	err := env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped) error {
		// test writes: the save of new credentials is the operation under test: every caller asserts what it cleared
		return testhelper.Module[*connections.Module](env).RenewCredentials(t.Context(), ts, connectionID)
	})
	require.NoError(t, err)
}

// A send the provider refused holds the Connection for the credentials it sent with only: one that
// lands after the Owner saved new credentials holds nothing, and they are tried at the next send
// (ADR 0109).
func TestARefusalOfReplacedCredentialsDoesNotHoldTheConnection(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	sentWith := reload(t, s, id)
	account := accountOf(t, s, id)
	newCredentials(t, env, s, account)

	err := standing(env).RecordRefused(t.Context(), s, sentWith)

	require.NoError(t, err)
	after := standingOf(t, s, id)
	assert.Nil(t, after.ProviderRefusedAt, "the refusal of the replaced credentials holds nothing")
}

func TestDeliveryReceiptDoesNotFenceARefusalOfCurrentCredentials(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	sentWith := reload(t, s, id)

	m := testhelper.Module[*integrations.Ingest](env)
	newer := env.FixturesNow().Truncate(time.Second)
	// test writes: record receipts out of order before the send's refusal arrives.
	require.NoError(t, m.RecordDeliveryNotice(ctx, s, id, newer))
	// test writes: a late receipt must leave the newer receipt in place.
	require.NoError(t, m.RecordDeliveryNotice(ctx, s, id, newer.Add(-time.Minute)))
	require.NoError(t, standing(env).RecordRefused(ctx, s, sentWith))

	after := reload(t, s, id)
	require.NotNil(t, after.Edges.ProviderState.LastDeliveryNoticeAt)
	assert.True(t, newer.Equal(*after.Edges.ProviderState.LastDeliveryNoticeAt))
	assert.NotNil(t, after.Edges.Connection.Edges.ProviderState.ProviderRefusedAt)
}

// A refusal of the credentials the Connection still has holds every Integration through it, and
// saving new ones lifts it.
func TestASaveOfNewCredentialsLiftsTheRefusal(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	sentWith := reload(t, s, id)
	account := accountOf(t, s, id)
	require.NoError(t, standing(env).RecordRefused(t.Context(), s, sentWith))
	held := reload(t, s, id)
	require.NotNil(t, held.Edges.Connection.Edges.ProviderState.ProviderRefusedAt, "the refusal of the current credentials holds the Connection")
	assert.Equal(t, holdreason.ProviderRefused, providerlimit.StandingOfSender(held).Hold())

	newCredentials(t, env, s, account)

	lifted := reload(t, s, id)
	assert.Nil(t, lifted.Edges.Connection.Edges.ProviderState.ProviderRefusedAt)
	assert.Empty(t, providerlimit.StandingOfSender(lifted).Hold())
}

// A refusal found by the send of one Integration holds the other Integrations of the Connection as
// well, with no refusal of their own (ADR 0327). Fixtures: the draft-only and the no-email
// Integrations of Meridian send through one Connection, which the provider had stopped.
func TestARefusalHoldsEveryIntegrationOfTheConnection(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.MeridianID)
	first, second := int64(fixtures.IntegrationMeridianDraftOnlyID), int64(fixtures.IntegrationMeridianNoEmailID)
	firstRow, secondRow := reload(t, s, first), reload(t, s, second)
	require.Equal(t, *firstRow.ConnectionID, *secondRow.ConnectionID, "the fixture Integrations share a Connection")
	// test writes: the account recovered, so that only the refusal holds the Connection
	recovered := testhelper.Module[*connections.Module](env).RecordQuota(t.Context(), s, *firstRow.ConnectionID, connections.RecordQuotaInput{At: time.Now(), Authorization: authorizationOf(t, s, *firstRow.ConnectionID)})
	require.NoError(t, recovered)
	sentWith := reload(t, s, first)

	err := standing(env).RecordRefused(t.Context(), s, sentWith)

	require.NoError(t, err)
	firstHeld, secondHeld := reload(t, s, first), reload(t, s, second)
	assert.Equal(t, holdreason.ProviderRefused, providerlimit.StandingOfSender(firstHeld).Hold())
	assert.Equal(t, holdreason.ProviderRefused, providerlimit.StandingOfSender(secondHeld).Hold())
}

// A refusal that meets a save of new credentials in flight waits for it, and then holds nothing:
// the save wrote the provider state in its transaction (ADR 0168), so the refusal of the
// credentials it replaced misses once it commits.
func TestARefusalBehindASaveOfNewCredentialsHoldsNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.IntegrationAcmeDefaultID)
	sentWith := reload(t, s, id)
	account := accountOf(t, s, id)
	release := env.HoldOpen(t, s, func(ts *ent.Scoped) error {
		// test writes: the provider state that a save of new credentials writes in its transaction is the concurrent writer the refusal is recorded against
		return ts.ConnectionProviderState().Update().Where(connectionproviderstate.ConnectionID(account)).
			ClearProviderEnforcement().SetProviderSandbox(false).Exec(t.Context())
	})

	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "refusal", Run: func() error {
		return standing(env).RecordRefused(t.Context(), s, sentWith)
	}})

	require.NoError(t, errs["refusal"])
	after := standingOf(t, s, id)
	assert.Nil(t, after.ProviderRefusedAt, "the refusal of the replaced credentials holds nothing")
}

// A delivery notice of an earlier message lands while the send that the Provider refuses is out.
func TestDeliveryReceiptDoesNotFenceARefusalOfTheSender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	sentWith := reload(t, s, id)

	// test writes: the receipt that arrives before the send's refusal.
	require.NoError(t, testhelper.Module[*integrations.Ingest](env).RecordDeliveryNotice(ctx, s, id, env.FixturesNow()))
	require.NoError(t, standing(env).RecordSenderRefused(ctx, s, sentWith))

	after := reload(t, s, id)
	assert.NotNil(t, after.Edges.ProviderState.ProviderRefusedAt)
}

func TestARefusalOfASenderSavedSinceDoesNotHoldIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	sentWith := reload(t, s, id)
	// test writes: a save of the sender lands while the send is out.
	env.Unscoped.Integration.UpdateOneID(id).SetUpdatedAt(sentWith.UpdatedAt.Add(time.Second)).ExecX(ctx)

	require.NoError(t, standing(env).RecordSenderRefused(ctx, s, sentWith))

	after := reload(t, s, id)
	assert.Nil(t, after.Edges.ProviderState.ProviderRefusedAt)
}
