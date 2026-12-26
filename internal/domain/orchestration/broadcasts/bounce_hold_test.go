package broadcasts_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// bounceRun is the Bounced Workspace's sending email Broadcast, whose Recipients the fixtures have sent
// to but its last stillPending, each message carrying the provider's id. The provider reports their
// bounces as Delivery notices, as production does (ADR 0269).
type bounceRun struct {
	*delivery

	recipients []int64
	addresses  []string
}

// stillPending is how many Recipients of either Broadcast of the Bounced Workspace are not sent to.
const stillPending = 5

// newBounceRun reads the Recipients of Broadcast broadcastID in the order they were planned.
func newBounceRun(t *testing.T, broadcastID int64) *bounceRun {
	t.Helper()
	d := newDeliveryOf(t, time.Now, fixtures.BouncedID, broadcastID)
	d.box.numbered = true
	r := &bounceRun{delivery: d}
	for _, rec := range d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(broadcastID)).Order(ent.Asc(broadcastrecipient.FieldID)).AllX(t.Context()) {
		c := d.env.Unscoped.Contact.GetX(t.Context(), rec.ContactID)
		r.recipients, r.addresses = append(r.recipients, rec.ID), append(r.addresses, lo.FromPtr(c.Email).String())
	}
	return r
}

// sentTo is how many Recipients the fixtures have sent to: the rest are pending.
func (r *bounceRun) sentTo() int { return len(r.recipients) - stillPending }

// bounce is the provider's report that the message to the i-th Contact bounced, of kind (hard, soft,
// or a Sender rejection by its status code), worked as the event consumers work it.
func (r *bounceRun) bounce(i int, hard bool, code string) {
	r.t.Helper()
	msg := r.messageOf(r.recipients[i])
	integration, err := r.s.Integration().Get(r.t.Context(), *msg.IntegrationID)
	require.NoError(r.t, err)
	notice := inboundfacts.DeliveryNotice{
		ID: fmt.Sprintf("notice-%d-%s", i, code), Channel: "email", Destination: r.addresses[i], Kind: inboundfacts.Bounce,
		Hard: hard, StatusCode: code, MessageID: *msg.ProviderMessageID,
	}
	// test writes: the Broadcast hold is the consequence of accepting this bounce.
	err = testhelper.Module[*callbackinterpretation.Module](r.env).Interpret(r.t.Context(), r.s, callbackinterpretation.InterpretInput{
		Integration: integration, Adapter: inboundadapter.Adapter("sns"), Result: inboundfacts.Result{Notices: []inboundfacts.DeliveryNotice{notice}},
	})
	require.NoError(r.t, err)
	r.env.PerformEnqueuedJobs(r.t, jobs.MessageObservationArgs{})
}

func (r *bounceRun) hard(i int) { r.t.Helper(); r.bounce(i, true, "5.1.1") }

func (r *bounceRun) held() *holdreason.Reason { return r.broadcastRow().HoldReason }

func TestABroadcastIsHeldWhenTenOfItsMessagesBouncedHardAndTheyAreFivePercent(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)

	for i := range 9 {
		r.hard(i)
	}
	assert.Nil(t, r.held(), "nine hard bounces are one under the count")

	r.hard(9)

	require.NotNil(t, r.held())
	assert.Equal(t, holdreason.HighBounces, *r.held())
	b := r.broadcastRow()
	assert.Equal(t, sendstate.Sending, b.SendState, "a hold keeps the Broadcast sending")
	assert.NotNil(t, b.BounceHeldAt, "the time it was held is kept")
}

func TestABroadcastUnderFivePercentIsNotHeldWhateverTheCount(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedLargeID)

	for i := range 10 {
		r.hard(i)
	}

	assert.Nil(t, r.held(), "ten of 201 is under 5%")

	r.hard(10)

	assert.NotNil(t, r.held(), "eleven of 201 is over it")
}

func TestSoftBouncesAndSenderRejectionsDoNotHoldABroadcast(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)

	for i := range 10 {
		r.bounce(i, false, "4.2.2")
	}
	for i := 10; i < 20; i++ {
		r.bounce(i, true, "5.7.26")
	}

	assert.Nil(t, r.held())
}

func (r *bounceRun) holdThroughBounces() {
	r.t.Helper()
	for i := range 10 {
		r.hard(i)
	}
	require.NotNil(r.t, r.held())
}

func TestWhileHeldThePendingRecipientsAreNotSentTo(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	r.holdThroughBounces()
	pending := r.recipients[r.sentTo()]

	err := r.del.SendRecipient(t.Context(), r.s, pending)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.HighBounces, held.Reason)
	assert.Empty(t, r.box.recipients(), "nothing more goes to the provider")
	assert.Empty(t, r.messages(pending), "no message is claimed for it")
	assert.True(t, r.pending(pending), "it stays pending")
}

func TestAMessageInFlightThatGoesThroughLeavesTheHoldInPlace(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	inFlight := r.recipients[r.sentTo()]
	r.box.whileSending = func() {
		r.box.whileSending = nil
		r.holdThroughBounces()
	}

	require.NoError(t, r.del.SendRecipient(t.Context(), r.s, inFlight))

	assert.Equal(t, deliverystate.Sent, r.messageOf(inFlight).DeliveryState, "the message handed over before the hold goes")
	require.NotNil(t, r.held())
	assert.Equal(t, holdreason.HighBounces, *r.held(), "a send that goes through does not lift it")
}

func (r *bounceRun) revision() int64 { return r.broadcastRow().Revision }

func TestContinueSendsToTheRestAndTheBroadcastIsNotHeldForItsBouncesAgain(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	r.holdThroughBounces()
	held := *r.broadcastRow().BounceHeldAt

	b, err := r.broadcasts().Continue(t.Context(), r.s, r.broadcastID, r.revision())
	require.NoError(t, err)

	assert.Nil(t, b.HoldReason)
	assert.NotNil(t, b.BouncesAcceptedAt, "it records that its bounces were accepted")
	assert.Equal(t, held, *b.BounceHeldAt, "the time it was held is kept")
	for _, id := range r.recipients[r.sentTo():] {
		require.NoError(t, r.del.SendRecipient(t.Context(), r.s, id))
	}
	assert.Equal(t, r.addresses[r.sentTo():], r.box.recipients(), "the pending Recipients are sent to")
	for i := 10; i < 20; i++ {
		r.hard(i)
	}
	assert.Nil(t, r.held(), "later bounces do not hold it again")
}

// The jobs of the pending Recipients are snoozed by the hold: Continue sends them at once only through
// jobs of its own.
// recipientsWokenWithin are the Recipients with a job inserted after the job `after` that runs within d.
func recipientsWokenWithin(t *testing.T, env *testhelper.TestEnv, after int64, d time.Duration) []int64 {
	t.Helper()
	soon := time.Now().Add(d)
	var woken []int64
	for _, row := range env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()) {
		var args broadcasts.SendRecipientArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		if row.ID > after && row.ScheduledAt.Before(soon) {
			woken = append(woken, args.RecipientID)
		}
	}
	return woken
}

func TestContinueSendsTheRecipientsItAlreadyHadAtOnceAndPlansNoOne(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	pending := r.recipients[r.sentTo():]
	require.NoError(t, r.del.TopUp(t.Context(), r.env.Unscoped))
	original := r.queued(r.broadcastID)
	require.NotEmpty(t, original.sends)
	require.Subset(t, pending, original.recipientIDs())
	rows := r.env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind())
	last := rows[len(rows)-1].ID
	r.holdThroughBounces()
	held := r.env.DeliverQueuedBroadcastsThrough(t, r.out)
	require.ErrorIs(t, held, testhelper.ErrBroadcastWaits, "the hold snoozes their jobs")

	_, err := r.broadcasts().Continue(t.Context(), r.s, r.broadcastID, r.revision())
	require.NoError(t, err)
	r.env.PlanQueuedBroadcastsThrough(t, r.out)

	woken := recipientsWokenWithin(t, r.env, last, time.Minute)
	require.NotEmpty(t, woken)
	due := r.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.IDIn(pending...), broadcastrecipient.QueueAtLTE(time.Now())).IDsX(t.Context())
	assert.ElementsMatch(t, pending, append(due, woken...),
		"each pending Recipient has a job that runs now or waits its turn for one, none for the hold's backoff")

	delivered := r.env.DeliverQueuedBroadcastsThrough(t, r.out)
	require.NoError(t, delivered)
	assert.ElementsMatch(t, r.addresses[r.sentTo():], r.box.recipients(), "they are sent to, and no Contact that was no Recipient is")
	added := r.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(r.broadcastID), broadcastrecipient.ContactID(fixtures.ContactBouncedLateID)).ExistX(t.Context())
	assert.False(t, added,
		"a Contact that matches the Segment only since is no Recipient")
}

// A Recipient not due yet (ADR 0157) goes back to the backlog from its due moment, not from the
// Continue.
func TestContinuePutsARecipientNotYetDueBackFromItsDueMoment(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedLargeID)
	// Over 5% of 201 Recipients.
	for i := range 11 {
		r.hard(i)
	}
	require.NotNil(t, r.held())
	_, err := r.broadcasts().Continue(t.Context(), r.s, r.broadcastID, r.revision())
	require.NoError(t, err)

	r.env.PlanQueuedBroadcastsThrough(t, r.out)

	early := r.env.Unscoped.BroadcastRecipient.GetX(t.Context(), r.recipients[len(r.recipients)-1])
	require.NotNil(t, early.QueueAt)
	assert.True(t, early.DueAt.Equal(*early.QueueAt))
}

func TestContinueIsRefusedWithAStaleRevisionAndOnABroadcastNotHeldForItsBounces(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)

	_, notHeld := r.broadcasts().Continue(t.Context(), r.s, r.broadcastID, r.revision())
	r.holdThroughBounces()
	_, stale := r.broadcasts().Continue(t.Context(), r.s, r.broadcastID, r.revision()-1)

	require.ErrorIs(t, notHeld, broadcasts.ErrNotHeldForReview)
	require.ErrorIs(t, stale, broadcasts.ErrRevisionChanged)
	require.NotNil(t, r.held(), "a refused Continue lifts nothing")
}

func TestABroadcastHeldForItsBouncesIsCancelled(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	r.holdThroughBounces()
	held := *r.broadcastRow().BounceHeldAt

	cancelled, err := r.cancel(r.broadcastID)
	require.NoError(t, err)

	assert.Equal(t, sendstate.Cancelled, cancelled.Broadcast.SendState)
	assert.Nil(t, cancelled.Broadcast.HoldReason)
	assert.Equal(t, stillPending, cancelled.Unsent)
	assert.Equal(t, held, *cancelled.Broadcast.BounceHeldAt, "the time it was held is kept after Cancel")
}

// A hold for bounces is the Broadcast's own: another Broadcast, an Automation and a Transactional
// send of the Workspace go out while it is held.
func TestWhileOneBroadcastIsHeldAnotherBroadcastAnAutomationAndATransactionalSendGoOut(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	r.holdThroughBounces()
	ctx := t.Context()

	other := newBounceRun(t, fixtures.BroadcastBouncedLargeID)
	// test writes: the send of the other Broadcast's Recipient is what the check reads the hold against
	require.NoError(t, r.del.SendRecipient(ctx, r.s, other.recipients[other.sentTo()]))
	assert.Equal(t, []string{other.addresses[other.sentTo()]}, r.box.recipients())
	assert.Equal(t, holdreason.HighBounces, *r.held(), "the first Broadcast stays held")

	late := r.env.Unscoped.Contact.GetX(ctx, fixtures.ContactBouncedLateID)
	auto := outboundmessages.Request{
		Key: "held-bounces:automation", Destination: lo.FromPtr(late.Email).String(), Contact: late,
		Content: outboundmessages.EmailContent{Subject: "Welcome", Body: "<p>Hello</p>"},
		Ref:     outboundmessages.AutomationRef{AutomationID: fixtures.AutomationBouncedDemoID, Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: fixtures.AutomationBouncedDemoVersionID, StepID: automationstep.MustParseID("1c7f087b-436d-5b5a-b11e-da4433bba846")}, Version: 1}},
	}
	// test writes: the Automation send is the operation under test
	res, err := r.out.Send(ctx, r.s, auto)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)

	// test writes: the Transactional send is the operation under test
	tx, err := r.out.SendTransactional(ctx, r.s, outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateBouncedReceiptID, Destination: "receipt@example.com"})
	require.NoError(t, err)
	assert.Equal(t, deliverystate.Sent, tx.DeliveryState)
}

func TestBounceHoldDuringProviderResolutionStopsTheClaim(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	r.res.onResolve = r.holdThroughBounces
	id := r.recipients[r.sentTo()]
	err := r.del.SendRecipient(t.Context(), r.s, id)
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.HighBounces, held.Reason)
	assert.Empty(t, r.box.recipients())
	messages := r.messages(id)
	assert.Empty(t, messages)
}

func TestBounceHoldAfterClaimStopsHandOver(t *testing.T) {
	r := newBounceRun(t, fixtures.BroadcastBouncedSmallID)
	afterClaimCommit(r.delivery, r.holdThroughBounces)
	id := r.recipients[r.sentTo()]
	err := r.del.SendRecipient(t.Context(), r.s, id)
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.HighBounces, held.Reason)
	assert.Empty(t, r.box.recipients())
	pending := r.pending(id)
	assert.True(t, pending)
}
