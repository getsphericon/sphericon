package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type fakeSender struct {
	sent []messaging.EmailMessage
}

// DefaultFrom is on the fixtures' verified Sending domain, so sends without an
// explicit From pass the verified-domain gate.
func (f *fakeSender) DefaultFrom() (address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

func (f *fakeSender) Send(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	f.sent = append(f.sent, msg)
	return messaging.Receipt{}, nil
}

// recipients is the address of every message sent, in order.
func (f *fakeSender) recipients() []string {
	return lo.Map(f.sent, func(m messaging.EmailMessage, _ int) string { return m.To })
}

// erroringSender fails every send, to exercise the delivery-failure path.
type erroringSender struct{}

func (erroringSender) DefaultFrom() (address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

func (erroringSender) Send(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
	return messaging.Receipt{}, errors.New("smtp unavailable")
}

// resolvingTo is the Workspace's email provider lookup answering with sender.
func resolvingTo(sender messaging.EmailSender) *SendersMock {
	return &SendersMock{EmailSenderFunc: func(context.Context, *ent.Scoped, *ent.Integration) (messaging.EmailSender, error) {
		return sender, nil
	}}
}

// failingResolver is the provider lookup failing with err (no usable Integration).
func failingResolver(err error) *SendersMock {
	return &SendersMock{EmailSenderFunc: func(context.Context, *ent.Scoped, *ent.Integration) (messaging.EmailSender, error) {
		return nil, err
	}}
}

func TestSendBroadcastDeliversToEligibleContacts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// Eligibility is derived (ADR 0001): the audience is the workspace contacts minus the
	// ineligible. Bob is unsubscribed from "broadcasts" in the fixtures, the email-less
	// contact has no destination.
	fs := &fakeSender{}
	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs), time.Now), fixtures.BroadcastDraftID))

	// One message per delivered contact; no unrendered merge tags leak through
	// (substitution itself is covered by the emailrender tests).
	got := make([]string, len(fs.sent))
	for i, m := range fs.sent {
		got[i] = m.To
		assert.NotContains(t, m.Subject, "{{")
		assert.NotContains(t, m.HTML, "{{")
		assert.NotEmpty(t, m.Text, "text part derived from HTML")
	}
	assert.Contains(t, got, fixtures.ContactAliceEmail)
	assert.Contains(t, got, fixtures.ContactCarolEmail)
	assert.NotContains(t, got, fixtures.ContactBobEmail, "unsubscribed destination must not be sent to")
	sent := len(fs.sent)

	// Broadcast is marked sent with accurate counters.
	done := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.StatusSent, done.Status)
	assert.Equal(t, broadcasts.Stats{Recipients: sent, Sent: sent}, figuresOf(t, env, fixtures.BroadcastDraftID))
	require.NotNil(t, done.SentAt)

	// A recipient row exists per delivered contact and none for the email-less one.
	recs, err := env.DB.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID)).
		All(ctx)
	require.NoError(t, err)
	assert.Len(t, recs, sent)
	assert.False(t, env.DB.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID), broadcastrecipient.ContactID(fixtures.ContactJobsNoEmailID)).
		ExistX(ctx), "a contact without an email is not a recipient")

	// Each send publishes an email.sent event, so the send fact reaches the Event log (Events
	// are the source of truth). One per sent recipient, no more (exactly-once).
	assert.Equal(t, sent, countPublished(t, env, systemevent.EmailSent, fixtures.BroadcastDraftID))
}

// countPublished returns how many events of the given name for the given broadcast the
// test published.
func countPublished(t *testing.T, env *testhelper.TestEnv, name string, broadcastID int64) int {
	t.Helper()
	return env.QueuedCount(t, name, map[string]any{"broadcastId": broadcastID})
}

// A Workspace suspension that lands while a broadcast is mid-flight pauses it: the
// remaining recipients stay pending (not failed, not skipped) and send after the
// unsuspend. This is why a hold is a separate outcome scope from Skipped.
func TestSuspensionMidBroadcastPausesRecipientsAndResumes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}
	mod := newMod(env, resolvingTo(fs), time.Now)

	ids := []int64{
		env.PlaceRecipient(ctx, fixtures.BroadcastSendingID, fixtures.ContactAliceID),
		env.PlaceRecipient(ctx, fixtures.BroadcastSendingID, fixtures.ContactCarolID),
	}
	require.NoError(t, deliverRecipient(ctx, env.DB, mod, ids[0]))

	env.SuspendWorkspace(ctx, fixtures.AcmeID, time.Now())
	err := deliverRecipient(ctx, env.DB, mod, ids[1])
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.WorkspaceSuspended, held.Reason)
	assert.True(t, env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.ID(ids[1]), broadcasts.Pending()).ExistX(ctx))
	require.NotNil(t, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastSendingID).HoldReason)
	assert.Len(t, fs.sent, 1)

	env.UnsuspendWorkspace(ctx, fixtures.AcmeID)
	require.NoError(t, deliverRecipient(ctx, env.DB, mod, ids[1]))
	assert.False(t, env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.ID(ids[1]), broadcasts.Pending()).ExistX(ctx))
	assert.Nil(t, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastSendingID).HoldReason, "the hold clears when a send goes through")
}

// An unsubscribe that lands after planning but before the send still wins: the
// recipient is skipped at send time (Send-eligibility is checked per message), and
// the broadcast reports it as skipped, not sent and not failed.
func TestUnsubscribeBetweenPlanAndSendSkipsTheRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}
	mod := newMod(env, resolvingTo(fs), time.Now)

	id := env.PlaceRecipient(ctx, fixtures.BroadcastSendingID, fixtures.ContactAliceID)
	c := env.DB.Contact.GetX(ctx, fixtures.ContactAliceID)
	env.UnsubscribeFromBroadcasts(ctx, emailcase.Of(*c.Email))

	require.NoError(t, deliverRecipient(ctx, env.DB, mod, id))
	assert.Equal(t, outboundmessage.StatusSkipped, env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(ctx).Status)
	for _, m := range fs.sent {
		assert.NotEqual(t, *c.Email, m.To, "an unsubscribed destination is never sent to")
	}
}

func TestSendBroadcastSkipsSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bounced := env.DB.Contact.GetX(ctx, fixtures.ContactBouncedID)
	complained := env.DB.Contact.GetX(ctx, fixtures.ContactComplainedID)

	fs := &fakeSender{}
	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs), time.Now), fixtures.BroadcastScheduledID))

	got := fs.recipients()
	assert.Contains(t, got, fixtures.ContactAliceEmail, "an unsuppressed contact still receives the broadcast")
	assert.NotContains(t, got, *bounced.Email, "an address suppressed for a bounce must not be sent to")
	assert.NotContains(t, got, *complained.Email, "an address suppressed for a complaint must not be sent to")

	// The figures count what was delivered, and a suppressed contact has no recipient row.
	assert.Equal(t, broadcasts.Stats{Recipients: len(fs.sent), Sent: len(fs.sent)}, figuresOf(t, env, fixtures.BroadcastScheduledID))
	assert.False(t, env.DB.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastScheduledID), broadcastrecipient.ContactID(bounced.ID)).
		ExistX(ctx), "no recipient row for a suppressed contact")
}

// A destination unsubscribed from "everything" is excluded from broadcasts even
// though it carries no per-source ("broadcasts") opt-out.
func TestSendBroadcastSkipsUnsubscribedFromEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := env.DB.Contact.GetX(ctx, fixtures.ContactUnsubscribedEverythingID)

	fs := &fakeSender{}
	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs), time.Now), fixtures.BroadcastSendingID))

	// Positive control: the eligible audience (alice + carol; bob is broadcasts-
	// unsubscribed) is still delivered to, and the everything-opt-out is excluded.
	got := fs.recipients()
	assert.NotContains(t, got, *gone.Email, "everything-unsubscribed destination must not be sent to")
	assert.Contains(t, got, fixtures.ContactAliceEmail)
	assert.Contains(t, got, fixtures.ContactCarolEmail)
	assert.NotContains(t, got, fixtures.ContactBobEmail)

	// Every broadcast carries an RFC 8058 one-click unsubscribe URL (ADR 0012),
	// scoped to the "broadcasts" source (the /e/u/ token endpoint).
	for _, m := range fs.sent {
		assert.Contains(t, m.ListUnsubscribeURL, "/e/u/", "broadcast sets a one-click unsubscribe URL")
	}
}

func TestSendBroadcastToRuleSegment(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// Fixture broadcast 105 targets fixture rule segment 100 ("plan = pro"), so the
	// audience is exactly the pro-plan fixture contacts (e.g. liam id 100), not the
	// free-plan ones (e.g. noah id 102).
	liam := env.DB.Contact.GetX(ctx, fixtures.ContactLiamID) // plan=pro
	noah := env.DB.Contact.GetX(ctx, fixtures.ContactNoahID) // plan=free

	fs := &fakeSender{}
	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs), time.Now), fixtures.BroadcastProSegmentID))

	got := fs.recipients()
	require.NotEmpty(t, got, "pro-plan contacts are in the audience")
	assert.Contains(t, got, *liam.Email, "a pro-plan contact receives the broadcast")
	assert.NotContains(t, got, *noah.Email, "a free-plan contact is excluded by the segment")
	// recipients_total matches what was actually sent (all segment matches eligible).
	assert.Equal(t, len(fs.sent), figuresOf(t, env, fixtures.BroadcastProSegmentID).Recipients)
}

// A Broadcast whose Segment is "does not have Telegram" emails exactly the Contacts with no chat
// bound: Liam (own Binding) is left out, and Emma, whose only chat is her phone Visitor's, which is
// no Contact's (ADR 0171), is in.
func TestSendBroadcastToContactsWithoutTelegram(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	fs := &fakeSender{}
	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs), time.Now), fixtures.BroadcastWithoutTelegramID))

	got := fs.recipients()
	liam := env.DB.Contact.GetX(ctx, fixtures.ContactLiamID)
	emma := env.DB.Contact.GetX(ctx, fixtures.ContactEmmaID)
	noah := env.DB.Contact.GetX(ctx, fixtures.ContactNoahID)
	assert.Contains(t, got, *noah.Email, "a Contact with no chat is in the audience")
	assert.NotContains(t, got, *liam.Email, "a Contact bound in person is left out")
	assert.Contains(t, got, *emma.Email, "a chat of a Contact's Visitor is not the Contact's")
}

// The start-link email of the spec: a Broadcast with {{ telegram_start_url }} to the "does not have
// Telegram" Segment issues tokens for exactly the Contacts it emails, none for Liam.
func TestABroadcastWithTheStartTagIssuesTokensOnlyForContactsWithoutTelegram(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	before := env.DB.StartToken.Query().IDsX(ctx)

	require.NoError(t, env.SendBroadcastThrough(t, env.OutboundModule(), fixtures.BroadcastTelegramInviteID))

	sent := env.CustomerMail.Messages()
	require.NotEmpty(t, sent)
	issuedTo := env.DB.StartToken.Query().Where(starttoken.IDNotIn(before...)).AllX(ctx)
	require.Len(t, issuedTo, len(sent), "one token per email sent")
	for _, tok := range issuedTo {
		assert.Equal(t, int64(bot.Integration.ID), tok.IntegrationID, "issued for the default bot")
		require.NotNil(t, tok.ContactID)
		assert.NotEqual(t, int64(fixtures.ContactLiamID), *tok.ContactID, "no start link for a Contact that has Telegram")
	}
}

// A send failure marks the recipient rows failed, finalizes the broadcast with
// failed_count == audience (and sent_count 0), and publishes no email.sent event.
func TestSendBroadcastMarksFailedOnSendError(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(erroringSender{}), time.Now), fixtures.BroadcastScheduledID))

	got := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID)
	assert.Equal(t, broadcast.StatusSent, got.Status, "broadcast finalizes even when every send fails")
	require.NotNil(t, got.SentAt)

	recs, err := env.DB.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastScheduledID)).
		All(ctx)
	require.NoError(t, err)
	audience := len(recs)
	require.Positive(t, audience, "the broadcast has an audience")
	assert.Equal(t, broadcasts.Stats{Recipients: audience, Failed: audience}, figuresOf(t, env, fixtures.BroadcastScheduledID))
	msgs, err := env.DB.OutboundMessage.Query().
		Where(outboundmessage.BroadcastID(fixtures.BroadcastScheduledID)).
		All(ctx)
	require.NoError(t, err)
	assert.Len(t, msgs, audience, "every recipient ends with one message, each failed with its cause")
	for _, m := range msgs {
		assert.Equal(t, outboundmessage.StatusFailed, m.Status)
		require.NotNil(t, m.Failure)
	}

	assert.Zero(t, countPublished(t, env, systemevent.EmailSent, fixtures.BroadcastScheduledID), "no email.sent event when the send fails")
}

func TestSendBroadcastHoldsWithoutProvider(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// Fixture broadcast 100; the resolver reports no usable provider. That is a
	// reversible hold on the source, not a failed broadcast.
	err := env.SendBroadcastThrough(t, newMod(env, failingResolver(messaging.ErrNoProvider), time.Now), fixtures.BroadcastDraftID)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)

	got := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.NotEqual(t, broadcast.StatusFailed, got.Status)
	require.NotNil(t, got.HoldReason)
	assert.Equal(t, holdreason.NoIntegration, *got.HoldReason)
}

// newMod builds the Outbound send module over a test resolver, with a real tracker
// so marketing sends carry their unsubscribe footer and header.
func newMod(env *testhelper.TestEnv, resolver outboundmessages.Senders, now func() time.Time) *outboundmessages.Module {
	return outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolver, messagetoken.New("test-secret", "http://local", time.Now), env.OutboundModules(env.Bus, now), outboundmessages.Deps{}, outboundmessages.Config{}, now)
}

// A Send delivered by the real workers runs the production sequence: the module plans, paces and settles
// the Broadcast, so the pacing it records is what the river adapter would schedule by.
func TestSendBroadcastRunsTheProductionSequence(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.DB.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(10000).ExecX(ctx)
	fs := &fakeSender{}

	require.NoError(t, env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs), time.Now), fixtures.BroadcastDraftID))

	got := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.StatusSent, got.Status)
	assert.NotNil(t, got.LastScheduledAt, "paced like production")
	assert.Len(t, fs.sent, figuresOf(t, env, fixtures.BroadcastDraftID).Sent)
}

// A Send delivered by the real workers paces from Outbound send's clock (the Instance clock), as the river
// adapter does, not from the wall.
func TestSendBroadcastPacesFromOutboundSendsClock(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.DB.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(10000).ExecX(ctx)
	at := time.Now().Add(time.Hour)
	mod := newMod(env, resolvingTo(&fakeSender{}), func() time.Time { return at })

	require.NoError(t, env.SendBroadcastThrough(t, mod, fixtures.BroadcastDraftID))

	got := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	require.NotNil(t, got.LastScheduledAt)
	assert.WithinDuration(t, at, *got.LastScheduledAt, time.Second, "the last send is a fraction of a second after the clock's time")
}

// A plan job queued for a Broadcast that is already sent is stale: it sends nothing and the
// Broadcast stays sent.
func TestAPlanJobOfASentBroadcastSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}
	sent := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastSentID)
	env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: sent.WorkspaceID, BroadcastID: sent.ID})

	err := env.DeliverQueuedBroadcastsThrough(t, newMod(env, resolvingTo(fs), time.Now))

	require.NoError(t, err, "a stale plan job ends quietly")
	assert.Equal(t, broadcast.StatusSent, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastSentID).Status)
	assert.Empty(t, fs.sent)
}

// figuresOf is a Broadcast's delivery figures, derived from its rows in its Workspace.
func figuresOf(t *testing.T, env *testhelper.TestEnv, broadcastID int64) broadcasts.Stats {
	t.Helper()
	ctx := t.Context()
	b := env.DB.Broadcast.GetX(ctx, broadcastID)
	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(ctx, env.DB.Scoped(b.WorkspaceID), broadcastID)
	require.NoError(t, err)
	return counts(got[broadcastID])
}

// counts is the Stats without when the last tracked message went out and the Revenue per recipient
// read from it, which depend on the clock of the send: the tests of the figure read them through the
// reports (internal/api/site).
func counts(st broadcasts.Stats) broadcasts.Stats {
	st.LastTrackedSentAt = nil
	st.RevenuePerRecipient = orders.PerRecipient{}
	return st
}

// stillPending reports whether the recipient's send has not ended (see broadcasts.Pending).
func stillPending(ctx context.Context, client *ent.Client, recipientID int64) bool {
	return client.BroadcastRecipient.Query().
		Where(broadcastrecipient.ID(recipientID), broadcasts.Pending()).ExistX(ctx)
}
