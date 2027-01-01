package broadcasts_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// mailbox is the Workspace's provider: it records what it sends, or fails every send.
type mailbox struct {
	sent []messaging.EmailMessage
	err  error
	from string // the From the provider defaults to, on the Workspace's verified domain
	// numbered makes the provider answer each message with an id of its own, which a Delivery notice names.
	numbered bool
	// whileSending runs when a message is handed to the provider, after its claim: what happens to
	// the Broadcast while a send is in flight.
	whileSending func()
}

func (m *mailbox) DefaultFrom() (address emailaddress.Address, name string) {
	return emailaddress.Address(m.from), "Sender"
}

var _ messaging.DefaultFromer = (*mailbox)(nil)

func (m *mailbox) Send(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	if m.err != nil {
		return messaging.Receipt{}, m.err
	}
	if m.whileSending != nil {
		m.whileSending()
	}
	m.sent = append(m.sent, msg)
	if m.numbered {
		return messaging.Receipt{MessageID: fmt.Sprintf("provider-%d", len(m.sent))}, nil
	}
	return messaging.Receipt{}, nil
}

// recipients is the address each sent message went to, in the order sent.
func (m *mailbox) recipients() []string {
	return lo.Map(m.sent, func(msg messaging.EmailMessage, _ int) string { return msg.To })
}

// provider resolves the Workspace's email provider: the mailbox, or err when set (no usable
// Integration).
type provider struct {
	onResolve func()
	sender    messaging.EmailSender
	err       error
}

func (p *provider) EmailSender(context.Context, *scoped.Scoped, *ent.Integration) (messaging.EmailSender, error) {
	if p.onResolve != nil {
		f := p.onResolve
		p.onResolve = nil
		f()
	}
	return p.sender, p.err
}

// delivery is a sending Broadcast (the fixture, with no recipients yet) over a mailbox, its sends
// queued in River.
type delivery struct {
	now func() time.Time
	t   *testing.T
	env *testhelper.TestEnv
	box *mailbox
	res *provider
	out *outboundmessages.Module
	del *broadcasts.Delivery
	s   *scoped.Scoped
	// broadcastID is the sending Broadcast the delivery is about: Acme's, with its audience of its own
	// to plan, or one of the Dispatch, Relay and other scenario Workspaces whose recipients the fixtures place.
	broadcastID int64
}

// newDelivery builds the delivery over an Outbound send module on a clock of the test's.
func newDelivery(t *testing.T, now func() time.Time, opts ...testhelper.Option) *delivery {
	t.Helper()
	return newDeliveryWith(t, now, fixtures.AcmeID, fixtures.BroadcastSendingID, outboundmessages.Config{}, opts...)
}

// newDispatchDelivery is newDelivery for a sending Broadcast of the Dispatch Workspace, whose recipients
// the fixtures have placed (BroadcastDispatchAC has Alice's and Carol's).
func newDispatchDelivery(t *testing.T, now func() time.Time, broadcastID int64) *delivery {
	t.Helper()
	return newDeliveryOf(t, now, fixtures.DispatchID, broadcastID)
}

// newRelayDelivery is newDelivery over Relay, whose Broadcasts are in the state each test needs.
func newRelayDelivery(t *testing.T, now func() time.Time) *delivery {
	t.Helper()
	return newDeliveryOf(t, now, fixtures.BcRelayID, fixtures.BroadcastBcRelayDraftID)
}

// providerFrom is the From the provider of a scenario Workspace defaults to, on its verified domain.
var providerFrom = map[int64]string{
	fixtures.DispatchID:   "hello@mail.dispatch.test",
	fixtures.BouncedID:    "hello@mail.bounced.test",
	fixtures.BcRelayID:    "hello@" + fixtures.SendingDomainBcRelayDomain,
	fixtures.BcThrottleID: "hello@" + fixtures.SendingDomainBcThrottleDomain,
	fixtures.BcPacerID:    "hello@" + fixtures.SendingDomainBcPacerDomain,
	fixtures.BcZonedCapID: "hello@" + fixtures.SendingDomainBcZonedCapDomain,

	fixtures.OrRelayFrozenID: "hello@" + fixtures.SendingDomainOrRelayFrozenDomain,
}

func newDeliveryOf(t *testing.T, now func() time.Time, workspaceID, broadcastID int64) *delivery {
	t.Helper()
	return newDeliveryWith(t, now, workspaceID, broadcastID, outboundmessages.Config{})
}

// newDeliveryWith is newDeliveryOf over an Outbound send configured as cfg: with SendCaps, a Workspace's
// Send cap is enforced.
func newDeliveryWith(t *testing.T, now func() time.Time, workspaceID, broadcastID int64, cfg outboundmessages.Config, opts ...testhelper.Option) *delivery {
	t.Helper()
	env := testhelper.Setup(t, append(opts, testhelper.WithClock(now))...)
	if cfg.Wait == nil {
		// The test's sends go on at once when they take a slot under a Provider limit.
		cfg.Wait = func(context.Context, time.Duration) error { return nil }
	}
	from, ok := providerFrom[workspaceID]
	if !ok {
		from = "hello@codebasics.dev"
	}
	box := &mailbox{from: from}
	res := &provider{sender: box}
	out := outboundmessages.New(
		outboundmessages.NewRouting(res, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), cfg, now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](env), now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	conditions := condition.New(now)
	return &delivery{
		now: now, t: t, env: env, box: box, res: res,
		out: out, del: broadcasts.NewDelivery(env.Bus, out, conditions, segments.New(env.Bus, conditions, now), now),
		s: scoped.New(env.DB, workspaceID), broadcastID: broadcastID,
	}
}

// newFrozenDelivery is newDelivery over Frozen, a Workspace the fixtures hold suspended, with its
// sending Broadcast and its one pending recipient (BroadcastRecipientFrozenPending).
func newFrozenDelivery(t *testing.T) *delivery {
	t.Helper()
	d := newDelivery(t, time.Now)
	d.s, d.broadcastID = scoped.New(d.env.DB, fixtures.FrozenID), fixtures.BroadcastFrozenSendingID
	return d
}

// broadcasts is the Broadcasts module over the delivery's Outbound send, whose clock it reads.
func (d *delivery) broadcasts() *broadcasts.Module {
	return d.broadcastsOver(condition.New(d.now))
}

// broadcastsOver is broadcasts compiling its audiences with conditions.
func (d *delivery) broadcastsOver(conditions *condition.Module) *broadcasts.Module {
	return broadcasts.New(d.env.Bus, d.out, conditions, broadcasts.ArmingOwners{Hosts: testhelper.Module[*knownhosts.Module](d.env), Rates: testhelper.Module[*reputation.Module](d.env), Segments: segments.New(d.env.Bus, conditions, d.now)}, d.now)
}

// detail is the sending Broadcast's figures and progress at now on the clock of the delivery's
// Outbound send, which paces it.
func (d *delivery) detail() (broadcasts.Detail, error) {
	return d.broadcasts().Detail(d.t.Context(), d.s, d.broadcastRow())
}

// recipient is the recipient row the fixtures give a Contact on the sending Broadcast.
func (d *delivery) recipient(contactID int64) int64 {
	return d.env.RecipientOf(d.t.Context(), d.broadcastID, contactID)
}

func (d *delivery) recipientRow(id int64) *ent.BroadcastRecipient {
	return d.env.Unscoped.BroadcastRecipient.GetX(d.t.Context(), id)
}

func (d *delivery) broadcastRow() *ent.Broadcast {
	return d.env.Unscoped.Broadcast.GetX(d.t.Context(), d.broadcastID)
}

// stats is the sending Broadcast's delivery figures, read from its rows.
func (d *delivery) stats() broadcasts.Stats {
	figures, err := d.broadcasts().StatsOf(d.t.Context(), d.s, d.broadcastID)
	require.NoError(d.t, err)
	return counts(figures[d.broadcastID])
}

// counts is the Stats without when the last tracked message went out, which depends on the clock
// of the send: the tests of the Revenue per recipient read it through the reports
// (internal/api/site).
func counts(st broadcasts.Stats) broadcasts.Stats {
	st.LastTrackedSentAt = nil
	return st
}

// pending reports whether the recipient's send has not ended.
func (d *delivery) pending(recipientID int64) bool {
	return d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.ID(recipientID), broadcasts.Pending()).ExistX(d.t.Context())
}

// messageOf is the one Outbound message of a recipient's send.
func (d *delivery) messageOf(recipientID int64) *ent.OutboundMessage {
	return d.env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastRecipientID(recipientID)).OnlyX(d.t.Context())
}

// dispatchClaimedAgo is how long before FixturesNow the fixtures' pending claims of Bob's messages
// in the Dispatch Workspace were taken: a clock standing there finds each of them live, and one
// past the lease finds it abandoned.
const dispatchClaimedAgo = 24 * time.Hour

// atBobsClaim stands the clock at the moment Bob's pending message in the Dispatch Workspace was
// claimed (dispatchClaimedAgo before FixturesNow): that claim is another attempt's, live there.
func (d *delivery) atBobsClaim(clock *testhelper.Clock) {
	clock.Set(d.env.FixturesNow().Add(-dispatchClaimedAgo))
}

// Relay's held Broadcast was held for a Workspace-level reason, which its send lifts.
func TestSentRecipientIsRecordedAndSettlesTheBroadcast(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelayHeldID)
	id := d.recipient(fixtures.ContactBcRelayAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.messageOf(id)
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	assert.NotNil(t, msg.SentAt)
	sentTo := d.box.recipients()
	assert.Equal(t, []string{fixtures.ContactBcRelayAliceEmail}, sentTo)
	b := d.broadcastRow()
	assert.Nil(t, b.HoldReason, "a send clears the hold reason")
	assert.Equal(t, sendstate.Sent, b.SendState, "the last pending recipient settles the Broadcast")
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Sent: 1}, d.stats())
}

func TestSendRecipientIsIdempotent(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	id := d.recipient(fixtures.ContactDispatchAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	sentTo := d.box.recipients()
	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail}, sentTo)
}

func TestRecipientWithoutEmailIsSkippedNoDestination(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelayNoEmailID)
	id := d.recipient(fixtures.ContactBcRelayNoEmailID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	assert.Equal(t, broadcasts.Stats{Recipients: 1, Skipped: 1, SkippedBy: map[skipreason.Reason]int{skipreason.NoDestination: 1}}, d.stats())
	assert.Empty(t, d.box.sent)

	msg := d.messageOf(id)
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState, "every recipient ends with exactly one message")
	assert.Equal(t, skipreason.NoDestination, *msg.SkippedReason)
	assert.Equal(t, d.broadcastID, *msg.BroadcastID)
}

func TestSuppressedRecipientIsSkippedNotFailed(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.MutedID, fixtures.BroadcastMutedAID) // Alice is suppressed in Muted
	id := d.recipient(fixtures.ContactMutedAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	assert.Equal(t, deliverystate.Skipped, d.messageOf(id).DeliveryState)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Skipped: 1, SkippedBy: map[skipreason.Reason]int{skipreason.Suppressed: 1}}, d.stats())
	assert.Empty(t, d.box.sent)
}

// A recipient in the Control group (ADR 0163) is Skipped with control_group: no marketing reaches
// it. Controlled's open period draws its Member into the group.
func TestRecipientInTheControlGroupIsSkipped(t *testing.T) {
	d := newDelivery(t, time.Now)
	s := scoped.New(d.env.DB, fixtures.ControlledID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), s, fixtures.BroadcastRecipientControlledMemberID))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(fixtures.BroadcastRecipientControlledMemberID)).OnlyX(d.t.Context())
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
	assert.Equal(t, skipreason.ControlGroup, *msg.SkippedReason)
	figures, err := d.broadcasts().StatsOf(d.t.Context(), s, fixtures.BroadcastControlledSendingID)
	require.NoError(t, err)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Skipped: 1, SkippedBy: map[skipreason.Reason]int{skipreason.ControlGroup: 1}}, counts(figures[fixtures.BroadcastControlledSendingID]))
	assert.Empty(t, d.box.sent)
}

func TestRecipientThatCannotRenderFails(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelaySendingBrokenID)
	id := d.recipient(fixtures.ContactBcRelayAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.messageOf(id)
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
	assert.NotNil(t, msg.Failure)
}

// The message goes out through the Integration the Broadcast names, not the default.
func TestRecipientIsSentThroughTheBroadcastsOwnIntegration(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelayMailgunID)
	id := d.recipient(fixtures.ContactBcRelayAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.messageOf(id)
	require.NotNil(t, msg.IntegrationID)
	stamped := *msg.IntegrationID
	assert.EqualValues(t, fixtures.IntegrationBcRelayMailgunID, stamped)
}

// A named Integration that cannot send holds the recipient: nothing falls back to the default.
func TestRecipientIsHeldWhenTheBroadcastsIntegrationIsDisabled(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelayOffID)
	id := d.recipient(fixtures.ContactBcRelayAliceID)

	err := d.del.SendRecipient(d.t.Context(), d.s, id)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.NoIntegration, held.Reason)
	assert.Empty(t, d.box.sent)
	assert.True(t, d.pending(id))
}

func TestHeldRecipientStaysPendingAndRecordsTheHold(t *testing.T) {
	d := newFrozenDelivery(t)
	id := int64(fixtures.BroadcastRecipientFrozenPendingID)

	err := d.del.SendRecipient(d.t.Context(), d.s, id)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.WorkspaceSuspended, held.Reason)
	assert.True(t, d.pending(id))
	b := d.broadcastRow()
	require.NotNil(t, b.HoldReason)
	assert.Equal(t, holdreason.WorkspaceSuspended, *b.HoldReason)
	assert.Equal(t, sendstate.Sending, b.SendState, "a hold keeps the status")
}

// A recipient that finds the Provider limit spent is deferred: it stays pending, sleeps until a
// token is due and puts no hold on the Broadcast. On a clock that stands still, so no token
// refills between the sends. Throttle's spent Integration is limited to 1 per second and its bucket is spent in the fixtures
// (IntegrationBcThrottleSpent, ProviderLimiterBcThrottleSpent, as three Transactional sends leave it at fixedNow).
func TestDeferredRecipientStaysPendingAndSleeps(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcThrottleID, fixtures.BroadcastBcThrottleSpentID)
	second := d.recipient(fixtures.ContactBcThrottleAliceID)

	err := d.del.SendRecipient(d.t.Context(), d.s, second)

	var deferred *broadcasts.DeferredError
	require.ErrorAs(t, err, &deferred)
	assert.Positive(t, deferred.Delay)
	assert.True(t, d.pending(second))
	rec := d.recipientRow(second)
	require.NotNil(t, rec.DeferredUntil)
	assert.WithinDuration(t, fixedNow.Add(deferred.Delay), *rec.DeferredUntil, time.Microsecond, "until its release moment")
	assert.Equal(t, deferralcause.ProviderLimit, lo.FromPtr(rec.DeferralCause), "why it waits")
	assert.Nil(t, d.broadcastRow().HoldReason, "busy is not a hold")
}

// A deferred recipient that is decided waits no more: its release moment and its cause are cleared.
func TestADecidedRecipientKeepsNoDeferral(t *testing.T) {
	clock := testhelper.NewClock(fixedNow)
	d := newDeliveryOf(t, clock.Now, fixtures.BcThrottleID, fixtures.BroadcastBcThrottleSpentID)
	id := d.recipient(fixtures.ContactBcThrottleAliceID)
	var deferred *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, id), &deferred)

	// The bucket refills, a minute on.
	clock.Advance(time.Minute)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	assert.Equal(t, deliverystate.Sent, d.messageOf(id).DeliveryState)
	rec := d.recipientRow(id)
	assert.Nil(t, rec.DeferredUntil)
	assert.Nil(t, rec.DeferralCause)
}

// The Provider limit that defers a recipient is the Broadcast's own Integration's: the
// default is unlimited, the named one has its capacity spent. On a clock that stands still, so no
// token refills between the sends.
func TestDeferralFollowsTheBroadcastsOwnIntegration(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelaySlow1ID)
	id := d.recipient(fixtures.ContactBcRelayAliceID)

	err := d.del.SendRecipient(d.t.Context(), d.s, id)

	var deferred *broadcasts.DeferredError
	require.ErrorAs(t, err, &deferred)
	assert.True(t, d.pending(id))
}

func TestUnknownRecipientIsNothingToSend(t *testing.T) {
	d := newDelivery(t, time.Now)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, 424242))
}

func TestHeldErrorMessage(t *testing.T) {
	assert.Equal(t, "send held: no_integration", (&broadcasts.HeldError{Reason: "no_integration"}).Error())
}
