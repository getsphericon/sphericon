package trackingwithdrawal_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Order independence (ADR 0120, as ADR 0113 asks of Erasure): whatever the interleaving of a hit on
// a message, its stamp's projection, an Order's credit and the withdrawal of the message's
// tracking, once the withdrawal has committed nothing of the message is recorded and no later work
// records anything. The message is Emporium's Broadcast email its clicker Contact clicked
// (fixtures: the message, the click Event and the Contact share the id 7210).

const (
	message     = fixtures.OutboundEmporiumBroadcastClickID
	clicker     = fixtures.ContactClickerBroadcastID
	destination = fixtures.OutboundEmporiumBroadcastClickDestination
	personUA    = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
	personAddr  = "192.0.2.10" // outside every listed range
)

// writers are the six sides that meet the withdrawal: a person's open of the message, the
// projection of a click onto its stamp, an Order of its clicker (whose credit looks for the click),
// the credit of a Result its clicker did, the Result's run over the past, and the withdrawal itself, each in a transaction of its own.
func writers(t *testing.T, env *testhelper.TestEnv) map[string]testhelper.Writer {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.EmporiumID)
	token, err := env.Tracker.Token(env.Tracked(t, message))
	require.NoError(t, err)
	hit := engagement.Hit{UserAgent: personUA, Address: personAddr, MayRecord: func() bool { return true }}
	placed := orders.OrderEvent{
		Action:     orders.ActionCompleted,
		Properties: map[string]any{"order_id": "RACE-1", "total": 20.0, "currency": "USD"},
		ContactID:  clicker, OccurredAt: time.Now(), EventID: "completed-race-1",
	}
	ordersModule := testhelper.Module[*orderrecording.UseCase](env)
	done := resultEvent(t, env)
	run := s.ResultRecount().Query().OnlyIDX(ctx)
	return map[string]testhelper.Writer{
		"open": {Name: "open", Run: func() error {
			return testhelper.Module[*engagement.Recorder](env).Open(ctx, token, hit)
		}},
		"projection": {Name: "projection", Run: func() error {
			// test writes: the click stamp is the write under test: it must race the withdrawal
			return outboundmessages.NewMessages().RecordObservation(ctx, s, outboundmessages.Observation{
				MessageID: message, Action: systemevent.MessageClicked, ObservedAt: time.Now(),
			})
		}},
		"credit": {Name: "credit", Run: func() error {
			return env.Bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
				// test writes: the order record is the write under test: it must race the withdrawal
				return ordersModule.Record(ctx, ts, placed)
			})
		}},
		"result": {Name: "result", Run: func() error {
			// test writes: the Result credit is the write under test: it must race the withdrawal
			return testhelper.Module[*workspaceresults.Module](env).Credit(ctx, s, []int64{done})
		}},
		"recount": {Name: "recount", Run: func() error {
			// test writes: the run over the past is the write under test: it must race the withdrawal
			return testhelper.Module[*workspaceresults.Module](env).Recount(ctx, s, workspaceresults.RecountInput{RecountID: run}).Err
		}},
		"withdrawal": {Name: "withdrawal", Run: func() error {
			// test writes: the withdrawal is the write under test: the callers assert it races the open, the click stamp and the order record
			return testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(ctx, s, trackingwithdrawal.Refusal{
				Channel: channels.Email, Destination: destination,
			})
		}},
	}
}

// resultEvent is an Event of the clicker that a Result of Emporium's list names, and its row.
func resultEvent(t *testing.T, env *testhelper.TestEnv) int64 {
	t.Helper()
	const action = "Trial Started"
	// test writes: the Result and the Event are what the raced credit is made of
	_, err := env.SiteActor(t, "rita@revenue.test").SiteWorkspaceResultsCreate(t.Context(), &siteapi.SiteWorkspaceResultInput{
		Name: "Trial started", Matcher: siteapi.ResultMatcherInput{Selection: siteapi.WorkspaceResultSelectionInput{
			OneOf: siteapi.NewCustomerEventSelectionInputWorkspaceResultSelectionInputSum(siteapi.CustomerEventSelectionInput{Action: action}),
		}},
	}, siteapi.SiteWorkspaceResultsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.EmporiumID)})
	require.NoError(t, err)
	email := env.Unscoped.Contact.GetX(t.Context(), clicker).Email
	// test writes: the Event whose credit races the withdrawal is the write under test
	env.ShopEmailEvents(t, fixtures.EmporiumID, []string{email.String()}, action)
	return env.DB.Scoped(fixtures.EmporiumID).Event().Query().Where(event.ContactID(clicker), event.Action(action)).OnlyIDX(t.Context())
}

// requireNothingRecorded asserts that nothing of the message is left: no open or click Event, no
// stamp, no Order credited through it, and that its tracking is withdrawn. A race test reads the
// tables it raced on.
func requireNothingRecorded(t *testing.T, env *testhelper.TestEnv, errs map[string]error) {
	t.Helper()
	ctx := t.Context()
	for name, err := range errs {
		require.NoError(t, err, name)
	}
	s := env.DB.Scoped(fixtures.EmporiumID)
	engaged, err := s.Event().Query().Where(
		event.ContactID(clicker), event.ActionIn(systemevent.EmailOpened, systemevent.MessageClicked), events.NamesMessageIn([]int64{message}),
	).IDs(ctx)
	require.NoError(t, err)
	msg, err := s.OutboundMessage().Query().Where(outboundmessage.ID(message)).Only(ctx)
	require.NoError(t, err)
	credited, err := s.Order().Query().Where(order.CreditedMessageID(message)).IDs(ctx)
	require.NoError(t, err)
	placed, err := s.Order().Query().Where(order.OrderID("RACE-1")).Only(ctx)
	require.NoError(t, err)

	assert.Empty(t, engaged, "no open or click of the message is left")
	assert.Nil(t, msg.OpenedAt, "no open stamp")
	assert.Nil(t, msg.ClickedAt, "no click stamp")
	assert.NotNil(t, msg.TrackingWithdrawnAt, "the message is withdrawn")
	results, err := s.ResultCredit().Query().Where(resultcredit.MessageID(message)).IDs(ctx)
	require.NoError(t, err)

	assert.Empty(t, results, "no Result is credited to the message")
	assert.Empty(t, credited, "no Order is credited through the message")
	assert.Nil(t, placed.BroadcastID, "the Order placed in the race has no credit")
	assert.Nil(t, placed.CreditedMessageID)
}

// The withdrawal first: it holds the message's row while it deletes what was recorded, and an open,
// a projection and the credits queued behind it find the message withdrawn and record nothing.
func TestWorkThatMeetsAWithdrawalInFlightWaitsAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	w := writers(t, env)
	// The click Event held by a transaction of its own: the withdrawal takes the message's row,
	// then waits on the Event it deletes.
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.EmporiumID), func(ts *ent.Scoped, _ events.Publisher) error {
		_, err := ts.Event().Query().Where(event.ID(fixtures.EventClickerBroadcastClickID)).ForUpdate().Only(t.Context())
		return err
	})

	errs := env.QueueBehind(t, release, w["withdrawal"], w["open"], w["projection"], w["credit"], w["result"], w["recount"])

	requireNothingRecorded(t, env, errs)
}

// The other order: an open, the credits and a projection in flight when the withdrawal arrives. The
// withdrawal waits for each and then deletes what it recorded.
func TestAWithdrawalThatMeetsWorkInFlightWaitsAndDeletesWhatItRecorded(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	w := writers(t, env)
	// The clicker's row and the message's held by a transaction of its own: the open and the credits
	// take the message's row and then wait on the Contact their rows name; the projection
	// waits on the message's row.
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.EmporiumID), func(ts *ent.Scoped, _ events.Publisher) error {
		ctx := t.Context()
		if _, err := ts.Contact().Query().Where(contact.ID(clicker)).ForUpdate().Only(ctx); err != nil {
			return err
		}
		_, err := ts.OutboundMessage().Query().Where(outboundmessage.ID(message)).ForShare().Only(ctx)
		return err
	})

	errs := env.QueueBehind(t, release, w["open"], w["credit"], w["result"], w["recount"], w["projection"], w["withdrawal"])

	requireNothingRecorded(t, env, errs)
}
