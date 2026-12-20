package jobs_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/starttoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type fakeSender struct {
	sent []messaging.EmailMessage
}

// DefaultFrom is on the fixtures' verified Sending domain, so sends without an
// explicit From pass the verified-domain gate.
func (f *fakeSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

var _ messaging.DefaultFromer = (*fakeSender)(nil)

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

func (erroringSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

var _ messaging.DefaultFromer = (*erroringSender)(nil)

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
	// test writes: the send is the operation under test: only the eligible Contacts of the audience may receive it
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs)), fixtures.BroadcastDraftID)
	require.NoError(t, err)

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
	const sent = 31 // Acme's Contacts with an address the Broadcast may reach

	// Broadcast is marked sent with accurate counters.
	done := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Sent, done.SendState)
	figures := figuresOf(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, broadcasts.Stats{Recipients: sent, Sent: sent}, figures)
	require.NotNil(t, done.SentAt)

	// A recipient row exists per delivered contact and none for the email-less one.
	recs, err := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID)).
		All(ctx)
	require.NoError(t, err)
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastDraftID)).AllX(ctx)
	assert.ElementsMatch(t, got, lo.Map(msgs, func(m *ent.OutboundMessage, _ int) string { return m.Destination }), "one message per delivered contact")
	assert.ElementsMatch(t, lo.Map(recs, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID }),
		lo.Map(msgs, func(m *ent.OutboundMessage, _ int) int64 { return lo.FromPtr(m.BroadcastRecipientID) }), "a recipient row per delivered contact")
	assert.False(t, env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID), broadcastrecipient.ContactID(fixtures.ContactJobsNoEmailID)).
		ExistX(ctx), "a contact without an email is not a recipient")

	// Each send publishes an message.sent event, so the send fact reaches the Event log (Events
	// are the source of truth). One per sent recipient, no more (exactly-once).
	published := sentEmailsOf(t, env, fixtures.BroadcastDraftID)
	assert.ElementsMatch(t, got, published)
}

// messageDestinations is the destination of each Outbound message of the given broadcast.
func messageDestinations(t *testing.T, env *testhelper.TestEnv, broadcastID int64) []string {
	t.Helper()
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(broadcastID)).AllX(t.Context())
	return lo.Map(msgs, func(m *ent.OutboundMessage, _ int) string { return m.Destination })
}

// sentEmailsOf is the address of each message.sent the test published for the given broadcast, in
// the order they were published.
func sentEmailsOf(t *testing.T, env *testhelper.TestEnv, broadcastID int64) []string {
	t.Helper()
	published := env.QueuedMatching(t, systemevent.MessageSent, map[string]any{"broadcastId": broadcastID})
	return lo.Map(published, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["email"]) })
}

// A Workspace suspension that lands while a broadcast is mid-flight pauses it: the
// remaining recipients stay pending (not failed, not skipped) and send after the
// unsuspend. This is why a hold is a separate outcome scope from Skipped.
func TestSuspensionMidBroadcastPausesRecipientsAndResumes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}
	mod := newMod(env, resolvingTo(fs))

	ids := []int64{
		env.RecipientOf(ctx, fixtures.BroadcastDispatchACID, fixtures.ContactDispatchAliceID),
		env.RecipientOf(ctx, fixtures.BroadcastDispatchACID, fixtures.ContactDispatchCarolID),
	}
	require.NoError(t, deliverRecipient(ctx, env, mod, ids[0]))

	suspendWorkspace(t, env, fixtures.DispatchID) // a suspension landing between two deliveries is what the test checks
	err := deliverRecipient(ctx, env, mod, ids[1])
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.WorkspaceSuspended, held.Reason)
	assert.True(t, env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(ids[1]), broadcasts.Pending()).ExistX(ctx))
	require.NotNil(t, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDispatchACID).HoldReason)
	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail}, fs.recipients())

	unsuspendWorkspace(t, env, fixtures.DispatchID)
	require.NoError(t, deliverRecipient(ctx, env, mod, ids[1]))
	assert.False(t, env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(ids[1]), broadcasts.Pending()).ExistX(ctx))
	assert.Nil(t, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDispatchACID).HoldReason, "the hold clears when a send goes through")
}

// A recipient planned for a Contact who has unsubscribed is skipped at send time
// (Send-eligibility is checked per message, whenever the unsubscribe landed), and
// the broadcast reports it as skipped, not sent and not failed.
func TestUnsubscribeBetweenPlanAndSendSkipsTheRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}
	mod := newMod(env, resolvingTo(fs))

	id := env.RecipientOf(ctx, fixtures.BroadcastMutedUID, fixtures.ContactMutedUnaID)
	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactMutedUnaID) // unsubscribed from broadcasts in the fixtures

	require.NoError(t, deliverRecipient(ctx, env, mod, id))
	assert.Equal(t, deliverystate.Skipped, env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(ctx).DeliveryState)
	for _, m := range fs.sent {
		assert.NotEqual(t, c.Email.String(), m.To, "an unsubscribed destination is never sent to")
	}
}

func TestSendBroadcastSkipsSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bounced := env.Unscoped.Contact.GetX(ctx, fixtures.ContactBouncedID)
	complained := env.Unscoped.Contact.GetX(ctx, fixtures.ContactComplainedID)

	fs := &fakeSender{}
	// test writes: the send is the operation under test: the bounced and complained Contacts must be skipped
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs)), fixtures.BroadcastScheduledID)
	require.NoError(t, err)

	got := fs.recipients()
	assert.Contains(t, got, fixtures.ContactAliceEmail, "an unsuppressed contact still receives the broadcast")
	assert.NotContains(t, got, bounced.Email.String(), "an address suppressed for a bounce must not be sent to")
	assert.NotContains(t, got, complained.Email.String(), "an address suppressed for a complaint must not be sent to")

	// The figures count what was delivered, and a suppressed contact has no recipient row.
	messaged := messageDestinations(t, env, fixtures.BroadcastScheduledID)
	assert.ElementsMatch(t, got, messaged, "one message per delivered contact")
	const sent = 31 // Acme's reachable Contacts, the suppressed ones excepted
	figures := figuresOf(t, env, fixtures.BroadcastScheduledID)
	assert.Equal(t, broadcasts.Stats{Recipients: sent, Sent: sent}, figures)
	assert.False(t, env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastScheduledID), broadcastrecipient.ContactID(bounced.ID)).
		ExistX(ctx), "no recipient row for a suppressed contact")
}

// A destination unsubscribed from "everything" is excluded from broadcasts even
// though it carries no per-source ("broadcasts") opt-out.
func TestSendBroadcastSkipsUnsubscribedFromEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := env.Unscoped.Contact.GetX(ctx, fixtures.ContactUnsubscribedEverythingID)

	fs := &fakeSender{}
	// test writes: the send is the operation under test: a Contact unsubscribed from everything must be excluded
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs)), fixtures.BroadcastSendingID)
	require.NoError(t, err)

	// Positive control: the eligible audience (alice + carol; bob is broadcasts-
	// unsubscribed) is still delivered to, and the everything-opt-out is excluded.
	got := fs.recipients()
	assert.NotContains(t, got, gone.Email.String(), "everything-unsubscribed destination must not be sent to")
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
	liam := env.Unscoped.Contact.GetX(ctx, fixtures.ContactLiamID) // plan=pro
	noah := env.Unscoped.Contact.GetX(ctx, fixtures.ContactNoahID) // plan=free

	fs := &fakeSender{}
	// test writes: the send is the operation under test: only the Contacts of the Rule Segment (plan=pro) may receive it
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs)), fixtures.BroadcastProSegmentID)
	require.NoError(t, err)

	got := fs.recipients()
	require.NotEmpty(t, got, "pro-plan contacts are in the audience")
	assert.Contains(t, got, liam.Email.String(), "a pro-plan contact receives the broadcast")
	assert.NotContains(t, got, noah.Email.String(), "a free-plan contact is excluded by the segment")
	// recipients_total matches what was actually sent (all segment matches eligible).
	messaged := messageDestinations(t, env, fixtures.BroadcastProSegmentID)
	assert.ElementsMatch(t, got, messaged, "one message per delivered contact")
	const sent = 12 // the pro-plan Contacts the Segment matches and the Broadcast may reach
	figures := figuresOf(t, env, fixtures.BroadcastProSegmentID)
	assert.Equal(t, broadcasts.Stats{Recipients: sent, Sent: sent}, figures)
}

// A Broadcast whose Segment is "does not have Telegram" emails exactly the Contacts with no chat
// bound: Liam (own Binding) is left out, and Emma, whose only chat is her phone Visitor's, which is
// no Contact's (ADR 0171), is in.
func TestSendBroadcastToContactsWithoutTelegram(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	fs := &fakeSender{}
	// test writes: the send is the operation under test: only the Contacts with no chat bound may be emailed
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs)), fixtures.BroadcastWithoutTelegramID)
	require.NoError(t, err)

	got := fs.recipients()
	liam := env.Unscoped.Contact.GetX(ctx, fixtures.ContactLiamID)
	emma := env.Unscoped.Contact.GetX(ctx, fixtures.ContactEmmaID)
	noah := env.Unscoped.Contact.GetX(ctx, fixtures.ContactNoahID)
	assert.Contains(t, got, noah.Email.String(), "a Contact with no chat is in the audience")
	assert.NotContains(t, got, liam.Email.String(), "a Contact bound in person is left out")
	assert.Contains(t, got, emma.Email.String(), "a chat of a Contact's Visitor is not the Contact's")
}

// The start-link email of the spec: a Broadcast with {{ telegram_start_url }} to the "does not have
// Telegram" Segment issues tokens for exactly the Contacts it emails, none for Liam.
func TestABroadcastWithTheStartTagIssuesTokensOnlyForContactsWithoutTelegram(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	before := env.Unscoped.StartToken.Query().IDsX(ctx)

	// test writes: the send is the operation under test: it must issue start tokens for exactly the Contacts it emails
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastTelegramInviteID)
	require.NoError(t, err)

	sent := env.CustomerMail.Messages()
	require.NotEmpty(t, sent)
	issuedTo := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).AllX(ctx)
	for _, tok := range issuedTo {
		assert.Equal(t, testhelper.Key(bot.Integration.ID), tok.IntegrationID, "issued for the default bot")
		require.NotNil(t, tok.ContactID)
		assert.NotEqual(t, int64(fixtures.ContactLiamID), *tok.ContactID, "no start link for a Contact that has Telegram")
	}
	emailed := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.To })
	tokenHolders := lo.Map(issuedTo, func(tok *ent.StartToken, _ int) string {
		return lo.FromPtr(env.Unscoped.Contact.GetX(ctx, *tok.ContactID).Email).String()
	})
	assert.ElementsMatch(t, emailed, tokenHolders, "one token per email sent")
}

// refusingSender answers every send with err and counts the sends it was asked for.
type refusingSender struct {
	err   error
	asked int
	to    []string
}

func (*refusingSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

var _ messaging.DefaultFromer = (*refusingSender)(nil)

func (s *refusingSender) Send(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	s.asked++
	s.to = append(s.to, msg.To)
	return messaging.Receipt{}, s.err
}

// An email provider that refuses the account (SES's AccessDenied, an unverified identity) holds the
// Integration with provider_refused, as Telegram's and SMS's refusals do (ADR 0079): the recipients
// wait pending with their jobs, none is cancelled, and no later run asks the provider again.
func TestAnEmailProviderRefusalHoldsTheBroadcastInsteadOfEndingItsRecipients(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := &refusingSender{err: fmt.Errorf("ses: send: %w: AccessDeniedException", messaging.ErrRefused)}
	mod := newMod(env, resolvingTo(sender))

	// test writes: the send with an account-refusing provider is the operation under test: the Integration is held and the recipients wait, none cancelled
	err := env.SendBroadcastThrough(t, mod, fixtures.BroadcastScheduledID)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	assert.Equal(t, holdreason.ProviderRefused, *env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID).HoldReason)
	route, err := mod.Route(ctx, env.DB.Scoped(fixtures.AcmeID), channels.Email, nil)
	require.NoError(t, err)
	assert.Equal(t, holdreason.ProviderRefused, route.Hold, "the Integration is held")
	audience := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastScheduledID)).IDsX(ctx)
	require.NotEmpty(t, audience)
	pending := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastScheduledID), broadcasts.Pending()).IDsX(ctx)
	assert.ElementsMatch(t, audience, pending, "every recipient waits on the hold")
	for _, job := range env.JobRowsOf(t, jobs.SendRecipientArgs{}.Kind()) {
		assert.NotContains(t, []rivertype.JobState{rivertype.JobStateCancelled, rivertype.JobStateDiscarded}, job.State,
			"a held recipient keeps its job")
	}

	again := env.DeliverQueuedBroadcastsThrough(t, mod)
	require.ErrorIs(t, again, testhelper.ErrBroadcastWaits)
	assert.Equal(t, 1, sender.asked, "the held Integration asks the provider no more")

	// The Owner fixes the account at the provider and saves the Integration's settings again, no new
	// credentials among them.
	sender.err = nil
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: authorize the relay that the next write uses to recover the held sender.
	connection, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "SMTP relay", ProviderId: "smtp",
		Authorization: siteapi.ConnectionSettings{"host": "smtp.example.com", "port": "587"},
		Sender: testhelper.FirstSenderOf(siteapi.SiteGenericConfigInput{
			ProviderId: "smtp", Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{"from": "relay@codebasics.dev"},
		}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	// test writes: attaching the Connection lifts the Hold on the existing sender.
	_, err = owner.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
			siteapi.SiteGenericConfigInput{
				Kind: siteapi.SiteGenericConfigInputKindGeneric, ProviderId: "smtp", Channel: siteapi.IntegrationChannelEmail,
				ConnectionId: siteapi.NewOptEntityId(connection.ID), Values: siteapi.SiteSenderValues{"from": "hello@codebasics.dev", "fromName": "CodeBasics"},
			},
		)},
	}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: workspace, ID: testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeDefaultID)})
	require.NoError(t, err)

	resumed := env.DeliverQueuedBroadcastsThrough(t, mod)
	require.NoError(t, resumed)
	settled := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID)
	assert.Equal(t, sendstate.Sent, settled.SendState)
	assert.Nil(t, settled.HoldReason, "the save lifts the hold")
	sent := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastID(fixtures.BroadcastScheduledID), outboundmessage.DeliveryStateEQ(deliverystate.Sent)).AllX(ctx)
	assert.ElementsMatch(t, audience, lo.Map(sent, func(m *ent.OutboundMessage, _ int) int64 { return lo.FromPtr(m.BroadcastRecipientID) }),
		"every recipient is sent once the hold lifts")
}

// An email provider that refuses a message for its own sake (SES's MessageRejected: invalid content)
// fails that message alone (ADR 0079): each recipient fails on its first attempt, the Broadcast
// settles, and the Integration goes on sending.
func TestAnEmailProviderRefusalOfTheMessageFailsItAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := &refusingSender{err: fmt.Errorf("ses: send: %w: MessageRejected", messaging.ErrMessageRefused)}
	mod := newMod(env, resolvingTo(sender))

	// test writes: the send with a message-refusing provider is the operation under test: each message fails alone and the Integration goes on sending
	err := env.SendBroadcastThrough(t, mod, fixtures.BroadcastScheduledID)

	require.NoError(t, err)
	b := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID)
	assert.Equal(t, sendstate.Sent, b.SendState)
	assert.Nil(t, b.HoldReason)
	route, err := mod.Route(ctx, env.DB.Scoped(fixtures.AcmeID), channels.Email, nil)
	require.NoError(t, err)
	assert.Empty(t, route.Hold, "the Integration goes on sending")
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastScheduledID)).AllX(ctx)
	require.NotEmpty(t, msgs)
	for _, m := range msgs {
		assert.Equal(t, deliverystate.Failed, m.DeliveryState)
		assert.True(t, strings.HasPrefix(lo.FromPtr(m.Failure), outboundmessages.ReasonMessageRefused+":"), "failed alone: %v", lo.FromPtr(m.Failure))
	}
	failedTo := messageDestinations(t, env, fixtures.BroadcastScheduledID)
	assert.ElementsMatch(t, failedTo, sender.to, "one attempt each: a refusal is not retried")
}

// A refusal of a module, which the job runner ends on any attempt (ADR 0107), gives the recipient up
// on that attempt: the Broadcast settles instead of waiting on recipients no job will send.
func TestARefusedRecipientIsGivenUpOnTheAttemptThatEndsItsJob(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := &refusingSender{err: validation.Refuse("test: refused", i18n.ErrorsNameEmpty)}

	// test writes: the send with a refusing module is the operation under test: each recipient is given up on the attempt that ends its job, so the Broadcast settles
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(sender)), fixtures.BroadcastScheduledID)

	require.NoError(t, err)
	assert.Equal(t, sendstate.Sent, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID).SendState)
	const audience = 31 // Acme's Contacts with an address the Broadcast may reach
	figures := figuresOf(t, env, fixtures.BroadcastScheduledID)
	assert.Equal(t, broadcasts.Stats{Recipients: audience, Failed: audience}, figures)
	assert.Equal(t, audience, sender.asked, "one attempt each: a refusal is not retried")
}

// A send failure marks the recipient rows failed, finalizes the broadcast with
// failed_count == audience (and sent_count 0), and publishes no message.sent event.
func TestSendBroadcastMarksFailedOnSendError(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: the send with an erroring sender is the operation under test: the recipients fail, the Broadcast finalizes failed and no message.sent is published
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(erroringSender{})), fixtures.BroadcastScheduledID)
	require.NoError(t, err)

	got := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID)
	assert.Equal(t, sendstate.Sent, got.SendState, "broadcast finalizes even when every send fails")
	require.NotNil(t, got.SentAt)

	recs, err := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastScheduledID)).
		All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, recs, "the broadcast has an audience")
	const audience = 31 // Acme's Contacts with an address the Broadcast may reach
	figures := figuresOf(t, env, fixtures.BroadcastScheduledID)
	assert.Equal(t, broadcasts.Stats{Recipients: audience, Failed: audience}, figures)
	msgs, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastID(fixtures.BroadcastScheduledID)).
		All(ctx)
	require.NoError(t, err)
	recipientIDs := lo.Map(recs, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	messaged := lo.Map(msgs, func(m *ent.OutboundMessage, _ int) int64 { return lo.FromPtr(m.BroadcastRecipientID) })
	assert.ElementsMatch(t, recipientIDs, messaged, "every recipient ends with one message, each failed with its cause")
	for _, m := range msgs {
		assert.Equal(t, deliverystate.Failed, m.DeliveryState)
		require.NotNil(t, m.Failure)
	}

	published := sentEmailsOf(t, env, fixtures.BroadcastScheduledID)
	assert.Empty(t, published, "no message.sent event when the send fails")
}

func TestSendBroadcastHoldsWithoutProvider(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// Fixture broadcast 100; the resolver reports no usable provider. That is a
	// reversible hold on the source, not a failed broadcast.
	// test writes: the send with no usable provider is the operation under test: it holds the source reversibly instead of failing the Broadcast
	err := env.SendBroadcastThrough(t, newMod(env, failingResolver(messaging.ErrNoProvider)), fixtures.BroadcastDraftID)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)

	got := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.NotEqual(t, sendstate.Failed, got.SendState)
	require.NotNil(t, got.HoldReason)
	assert.Equal(t, holdreason.NoIntegration, *got.HoldReason)
}

// newMod builds the Outbound send module over a test resolver on the Instance clock, with a real
// tracker so marketing sends carry their unsubscribe footer and header.
func newMod(env *testhelper.TestEnv, resolver outboundmessages.Senders) *outboundmessages.Module {
	return outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolver, messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, testhelper.Module[app.Clock](env))
}

// A Send delivered by the real workers runs the production sequence: the module plans, paces and settles
// the Broadcast, so the pacing it records is what the river adapter would schedule by.
func TestSendBroadcastRunsTheProductionSequence(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}

	// test writes: the send through the real workers is the operation under test: the module plans, paces and settles, and the pacing it records is asserted
	err := env.SendBroadcastThrough(t, newMod(env, resolvingTo(fs)), fixtures.BroadcastPacedFastID)
	require.NoError(t, err)

	got := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacedFastID)
	assert.Equal(t, sendstate.Sent, got.SendState)
	assert.NotNil(t, got.LastScheduledAt, "paced like production")
	recipients := fs.recipients()
	published := sentEmailsOf(t, env, fixtures.BroadcastPacedFastID)
	assert.ElementsMatch(t, recipients, published)
	const sent = 4 // Paced's Contacts, each with an address the Broadcast may reach
	figures := figuresOf(t, env, fixtures.BroadcastPacedFastID)
	assert.Equal(t, broadcasts.Stats{Recipients: sent, Sent: sent}, figures)
}

// A Send delivered by the real workers paces from Outbound send's clock (the Instance clock), as the river
// adapter does, not from the wall.
func TestSendBroadcastPacesFromOutboundSendsClock(t *testing.T) {
	at := time.Now().Add(time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	ctx := t.Context()
	mod := newMod(env, resolvingTo(&fakeSender{}))

	// test writes: the send through the real workers is the operation under test: it must pace from the Instance clock, not the wall
	err := env.SendBroadcastThrough(t, mod, fixtures.BroadcastPacedFastID)
	require.NoError(t, err)

	got := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacedFastID)
	require.NotNil(t, got.LastScheduledAt)
	assert.WithinDuration(t, at, *got.LastScheduledAt, time.Second, "the last send is a fraction of a second after the clock's time")
}

// A plan job queued for a Broadcast that is already sent is stale: it sends nothing and the
// Broadcast stays sent.
func TestAPlanJobOfASentBroadcastSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	fs := &fakeSender{}
	sent := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSentID)
	env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: sent.WorkspaceID, BroadcastID: sent.ID})

	err := env.DeliverQueuedBroadcastsThrough(t, newMod(env, resolvingTo(fs)))

	require.NoError(t, err, "a stale plan job ends quietly")
	assert.Equal(t, sendstate.Sent, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSentID).SendState)
	assert.Empty(t, fs.sent)
}

// figuresOf is a Broadcast's delivery figures, derived from its rows in its Workspace.
func figuresOf(t *testing.T, env *testhelper.TestEnv, broadcastID int64) broadcasts.Stats {
	t.Helper()
	ctx := t.Context()
	b := env.Unscoped.Broadcast.GetX(ctx, broadcastID)
	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(ctx, env.DB.Scoped(b.WorkspaceID), broadcastID)
	require.NoError(t, err)
	return counts(got[broadcastID])
}

// counts is the Stats without when the last tracked message went out, which depends on the clock
// of the send: the tests of the Revenue per recipient read it through the reports
// (internal/api/site).
func counts(st broadcasts.Stats) broadcasts.Stats {
	st.LastTrackedSentAt = nil
	return st
}

// stillPending reports whether the recipient's send has not ended (see broadcasts.Pending).
func stillPending(ctx context.Context, unscoped *ent.Unscoped, recipientID int64) bool {
	return unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.ID(recipientID), broadcasts.Pending()).ExistX(ctx)
}
