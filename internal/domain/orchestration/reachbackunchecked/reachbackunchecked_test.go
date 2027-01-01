package reachbackunchecked_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reachbackunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The reach-back's batches (ADR 0120) over the messages of the attribution fixtures: Emporium's
// Broadcast email to broadcast@emporium.test, whose click is the fixture Event of the same id, and
// Bazaar's Broadcast email, which two Orders are credited through.

// withdraw runs one batch of the reach-back of the messages which matches in the Workspace, after
// the cursor, in a bus transaction of its own, as the refusal's use case runs each.
func withdraw(t *testing.T, env *testhelper.TestEnv, workspaceID int64, which predicate.OutboundMessage, after int64) reachbackunchecked.Progress {
	t.Helper()
	ctx := t.Context()
	m := reachbackunchecked.New(env.Bus.Registry(), reachbackunchecked.Owners{
		OutboundMessages: testhelper.Module[*outboundmessages.Module](env), Automations: testhelper.Module[*automations.Module](env),
		Orders: testhelper.Module[*orders.Module](env), Results: testhelper.Module[*workspaceresults.Module](env),
		Sources: testhelper.Module[*contactsources.Module](env),
	}, time.Now)
	var got reachbackunchecked.Progress
	err := env.Bus.WithinScopedTx(ctx, scoped.New(env.DB, workspaceID), func(ts *scoped.Scoped) error {
		var err error
		// test writes: Withdraw is the operation under test: every caller asserts the progress it reports and the messages it withdrew
		got, err = m.Withdraw(ctx, ts, which, after)
		return err
	})
	require.NoError(t, err)
	return got
}

// broadcastClick is what is left of Emporium's Broadcast email: whether its click Event stands, and
// the message.
func broadcastClick(t *testing.T, env *testhelper.TestEnv) (bool, *ent.OutboundMessage) {
	t.Helper()
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.EmporiumID)
	clicked, err := s.Event().Query().Where(event.ID(fixtures.EventClickerBroadcastClickID)).Exist(ctx)
	require.NoError(t, err)
	msg, err := s.OutboundMessage().Get(ctx, fixtures.OutboundEmporiumBroadcastClickID)
	require.NoError(t, err)
	return clicked, msg
}

// Reachback's Broadcast email to click@reachback.test was clicked, its click stamped on the message.
func TestABatchWithdrawsTheDestinationsMessagesAndDeletesTheirClicks(t *testing.T) {
	env := testhelper.Setup(t)
	which := outboundmessages.OfDestination(channels.Email, "click@reachback.test")

	got := withdraw(t, env, fixtures.ReachbackID, which, 0)

	s := scoped.New(env.DB, fixtures.ReachbackID)
	clicked, err := s.Event().Query().Where(event.ID(fixtures.EventReachbackClickID)).Exist(t.Context())
	require.NoError(t, err)
	msg, err := s.OutboundMessage().Get(t.Context(), fixtures.OutboundReachbackClickID)
	require.NoError(t, err)
	assert.Equal(t, reachbackunchecked.Progress{Last: fixtures.OutboundReachbackClickID}, got, "one message, so no more")
	assert.False(t, clicked, "the click of the message is deleted")
	assert.Nil(t, msg.ClickedAt, "and so is its stamp")
	assert.NotNil(t, msg.TrackingWithdrawnAt)
}

// A batch takes only the messages after its cursor, so the next batch of a reach-back that took
// the last message finds nothing and keeps the cursor.
func TestABatchAfterTheLastMessageTakesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	which := outboundmessages.OfDestination(channels.Email, fixtures.OutboundEmporiumBroadcastClickDestination)

	got := withdraw(t, env, fixtures.EmporiumID, which, fixtures.OutboundEmporiumBroadcastClickID)

	clicked, msg := broadcastClick(t, env)
	assert.Equal(t, reachbackunchecked.Progress{Last: fixtures.OutboundEmporiumBroadcastClickID}, got)
	assert.True(t, clicked, "the click stays")
	assert.Nil(t, msg.TrackingWithdrawnAt)
}

// A second run finds the message withdrawn and nothing left to delete: it changes nothing more.
func TestASecondRunChangesNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	which := outboundmessages.OfDestination(channels.Email, fixtures.OutboundEmporiumBroadcastClickDestination)
	withdraw(t, env, fixtures.EmporiumID, which, 0)
	first, err := scoped.New(env.DB, fixtures.EmporiumID).OutboundMessage().Get(t.Context(), fixtures.OutboundEmporiumBroadcastClickID)
	require.NoError(t, err)

	got := withdraw(t, env, fixtures.EmporiumID, which, 0)

	again, err := scoped.New(env.DB, fixtures.EmporiumID).OutboundMessage().Get(t.Context(), fixtures.OutboundEmporiumBroadcastClickID)
	require.NoError(t, err)
	assert.Equal(t, reachbackunchecked.Progress{Last: fixtures.OutboundEmporiumBroadcastClickID}, got)
	assert.Equal(t, first.TrackingWithdrawnAt, again.TrackingWithdrawnAt, "the withdrawal keeps its first moment")
}

// The credit of every Order credited through a click of a withdrawn message goes: Bazaar's two
// Orders credited through its Broadcast email keep neither the message nor the Broadcast.
func TestABatchTakesTheCreditsTheMessagesClicksEarned(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.BazaarID)

	withdraw(t, env, fixtures.BazaarID, outboundmessage.ID(fixtures.OutboundBazaarID), 0)

	usd, err := s.Order().Query().Where(order.OrderID("B-1")).Only(ctx)
	require.NoError(t, err)
	eur, err := s.Order().Query().Where(order.OrderID("B-2")).Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, usd.CreditedMessageID, "B-1 is credited through no message")
	assert.Nil(t, usd.BroadcastID, "nor to the Broadcast")
	assert.Nil(t, eur.CreditedMessageID, "B-2 is credited through no message")
	assert.Nil(t, eur.BroadcastID, "nor to the Broadcast")
}
