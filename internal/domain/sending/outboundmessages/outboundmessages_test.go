package outboundmessages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Fixtures: Acme workspace; alice (clean), bob (unsubscribed
// from "broadcasts"), contact 104 ethan.data@codebasics.dev (suppressed). The
// default integration's From is on codebasics.dev (verified); news.acme.com is an
// unverified Sending domain.
const (
	suppressd = fixtures.ContactBouncedEmail
)

const htmlBody = `<p>Hi {{ first_name }}</p>`

type senders struct {
	sender messaging.EmailSender
	err    error
}

func (s senders) EmailSender(context.Context, *scoped.Scoped, *ent.Integration) (messaging.EmailSender, error) {
	return s.sender, s.err
}

// startClock starts a clock at the real time, so the fixtures' times keep their meaning.
func startClock() *testhelper.Clock {
	return testhelper.NewClock(time.Now().Truncate(time.Microsecond))
}

// noWaits is cfg whose sends go on at once when they take a slot, unless it says how they wait: the
// test's clock stands.
func noWaits(cfg outboundmessages.Config) outboundmessages.Config {
	if cfg.Wait == nil {
		cfg.Wait = func(context.Context, time.Duration) error { return nil }
	}
	return cfg
}

// newModule is the Outbound send module over env's CustomerMail, on the Instance clock (a test that
// moves the clock builds env WithClock).
func newModule(env *testhelper.TestEnv) *outboundmessages.Module {
	return configured(env, outboundmessages.Config{})
}

// moduleOn is newModule on a clock of its own, for a test of two workers whose clocks differ: the
// modules a send reads the clock through (Chats, Limits, Standing, Caps) read now too.
func moduleOn(env *testhelper.TestEnv, now func() time.Time) *outboundmessages.Module {
	return outboundmessages.New(
		outboundmessages.NewRouting(senders{sender: env.CustomerMail}, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), integrations.NewStanding(testhelper.Module[*connections.Module](env), now)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, frequencycap.New(env.Bus, now), providerlimit.New(env.Unscoped, now), noWaits(outboundmessages.Config{}), now),
		outboundmessages.NewRecipients(testhelper.Module[*contacts.Module](env), bindings.NewChats(env.Bus, now), testhelper.Module[*engagementtracking.Module](env)),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](env), now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
}

// configured is newModule with the settings cfg.
func configured(env *testhelper.TestEnv, cfg outboundmessages.Config) *outboundmessages.Module {
	cfg = noWaits(cfg)
	return emailModule(env, senders{sender: env.CustomerMail}, messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), cfg, testhelper.Module[app.Clock](env))
}

func transactional(key, to string) outboundmessages.Request {
	return outboundmessages.Request{
		Key:         key,
		Destination: to,
		Content:     outboundmessages.EmailContent{Subject: "Receipt {{ order }}", Body: htmlBody},
		Variables:   map[string]any{"order": "42"},
		Ref:         outboundmessages.TransactionalRef{},
	}
}

func marketing(t *testing.T, env *testhelper.TestEnv, key string, contactID int64) outboundmessages.Request {
	t.Helper()
	c := env.Unscoped.Contact.GetX(t.Context(), contactID)
	return outboundmessages.Request{
		Key:         key,
		Destination: c.Email.String(),
		Contact:     c,
		Content:     outboundmessages.EmailContent{Subject: "News", Body: htmlBody},
		Ref:         broadcastIn(t, c.WorkspaceID),
	}
}

// broadcastIn is the Ref of a Broadcast message of the Workspace: a test's own Broadcast send names
// one of the Workspace's sent Broadcasts from the fixtures.
func broadcastIn(t *testing.T, ws int64) outboundmessages.BroadcastRef {
	t.Helper()
	ids := map[int64]int64{
		fixtures.AcmeID:          fixtures.BroadcastRecentSendsID,
		fixtures.DomOptInID:      fixtures.BroadcastDomOptInID,
		fixtures.DomCap1ID:       fixtures.BroadcastDomCap1ID,
		fixtures.DomCap2ID:       fixtures.BroadcastDomCap2ID,
		fixtures.DomCap1Day2ID:   fixtures.BroadcastDomCap1Day2ID,
		fixtures.DomCap2Sec1ID:   fixtures.BroadcastDomCap2Sec1ID,
		fixtures.DomNoCapID:      fixtures.BroadcastDomNoCapID,
		fixtures.DomRouteID:      fixtures.BroadcastDomRouteID,
		fixtures.DomWindow820ID:  fixtures.BroadcastDomWindow820ID,
		fixtures.DmSuspendedID:   fixtures.BroadcastDmSuspendedID,
		fixtures.DomInboxCapID:   fixtures.BroadcastDomInboxCapID,
		fixtures.DomInboxLimitID: fixtures.BroadcastDomInboxLimitID,
		fixtures.NobotID:         fixtures.BroadcastNobotDraftID,
		fixtures.DoomedID:        fixtures.BroadcastDoomedDraftID,
		fixtures.InitechID:       fixtures.BroadcastInitechID,
		fixtures.BrightpathID:    fixtures.BroadcastBrightpathWelcomeID,
		fixtures.UmbrellaID:      fixtures.BroadcastUmbrellaTestSendsID,
		fixtures.PinewoodID:      fixtures.BroadcastPinewoodTestSendsID,
		fixtures.CapEmail1ID:     fixtures.BroadcastCapEmail1ID,
		fixtures.CapEmail3ID:     fixtures.BroadcastCapEmail3ID,
		fixtures.JcNoTrackID:     fixtures.BroadcastJcNoTrackID,
	}
	id, ok := ids[ws]
	require.True(t, ok, "no fixture Broadcast for workspace %d", ws)
	return outboundmessages.BroadcastRef{BroadcastID: id}
}

// withEmail is the email req with its content changed by change.
func withEmail(req outboundmessages.Request, change func(*outboundmessages.EmailContent)) outboundmessages.Request {
	content := req.Content.(outboundmessages.EmailContent)
	change(&content)
	req.Content = content
	return req
}

// sentFrom is the email req sent from the address from instead of its Integration's.
func sentFrom(req outboundmessages.Request, from string) outboundmessages.Request {
	return withEmail(req, func(c *outboundmessages.EmailContent) { c.FromEmail = addr(from) })
}

// withSubject is the email req with the subject subject.
func withSubject(req outboundmessages.Request, subject string) outboundmessages.Request {
	return withEmail(req, func(c *outboundmessages.EmailContent) { c.Subject = subject })
}

// withBody is the email req with the HTML body body.
func withBody(req outboundmessages.Request, body string) outboundmessages.Request {
	return withEmail(req, func(c *outboundmessages.EmailContent) { c.Body = body })
}

// byKey loads the Outbound message recorded under key (the fixtures already hold
// other rows, so tests never assume an empty table).
func byKey(t *testing.T, env *testhelper.TestEnv, key string) *ent.OutboundMessage {
	t.Helper()
	return byKeyIn(t, env, fixtures.AcmeID, key)
}

// byKeyIn is byKey in the Workspace ws.
func byKeyIn(t *testing.T, env *testhelper.TestEnv, ws int64, key string) *ent.OutboundMessage {
	t.Helper()
	return env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(ws), outboundmessage.IdempotencyKey(key)).
		OnlyX(t.Context())
}

// sentEvents are the queued message.sent events of the Outbound message messageID, in the order they
// were published.
func sentEvents(t *testing.T, env *testhelper.TestEnv, messageID int64) []testhelper.QueuedMessage {
	t.Helper()
	return env.QueuedMatching(t, systemevent.MessageSent, map[string]any{"outboundMessageId": messageID})
}

// sentEvent is the one queued message.sent event of the Outbound message messageID: the test fails
// when there is none or more than one.
func sentEvent(t *testing.T, env *testhelper.TestEnv, messageID int64) testhelper.QueuedMessage {
	t.Helper()
	return env.QueuedOne(t, systemevent.MessageSent, map[string]any{"outboundMessageId": messageID})
}

func TestTransactionalSendRecordsMessageAndEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:1", "Someone@Example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)

	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	require.NotNil(t, msgs[0].DKIMKey)
	assert.Equal(t, fixtures.SendingDomainCodebasicsDomain, msgs[0].DKIMKey.Domain)
	assert.Equal(t, "someone@example.com", msgs[0].To, "destination is normalized")
	assert.Equal(t, "Receipt 42", msgs[0].Subject)
	assert.Equal(t, "hello@codebasics.dev", msgs[0].From.String(), "effective From is the integration's")
	assert.Empty(t, msgs[0].ListUnsubscribeURL, "transactional carries no unsubscribe header")
	assert.NotContains(t, msgs[0].HTML, "unsubscribe")

	row := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	assert.Equal(t, deliverystate.Sent, row.DeliveryState)
	assert.Equal(t, messagekind.Transactional, row.Kind)
	require.NotNil(t, row.SendingDomain)
	assert.Equal(t, "codebasics.dev", *row.SendingDomain)
	require.NotNil(t, row.ProviderMessageID)
	assert.NotEmpty(t, *row.ProviderMessageID)
	assert.Nil(t, row.SendingSource)
	sentEvent(t, env, res.MessageID) // one message.sent event, in the same transaction
}

func TestSameKeyReplaysAndSendsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	first, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:replay", "a@example.com"))
	require.NoError(t, err)
	second, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:replay", "a@example.com"))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, second.Outcome)
	assert.True(t, second.Replayed)
	assert.Equal(t, first.MessageID, second.MessageID)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{first.MessageID}, outboundIDs(sent), "the provider is called once")
	sentEvent(t, env, first.MessageID)
}

func TestSuppressedDestinationIsSkippedEvenForTransactional(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:sup", suppressd))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.Suppressed, res.SkippedReason)
	assert.Empty(t, env.CustomerMail.Messages())
	row := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	assert.Equal(t, deliverystate.Skipped, row.DeliveryState, "the skip is recorded")
	sent := sentEvents(t, env, res.MessageID)
	assert.Empty(t, sent)
}

// The reason Send-eligibility is checked per message: an unsubscribe that exists at
// send time wins, whatever the audience looked like when it was planned.
func TestUnsubscribedContactIsSkippedForMarketingButNotTransactional(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	res, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), marketing(t, env, "bc:bob", fixtures.ContactBobID))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.UnsubscribedSource, res.SkippedReason)

	// Bob can still receive his own transactional mail (no Sending source).
	res, err = m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:bob", fixtures.ContactBobEmail))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

func TestMarketingCarriesFooterAndOneClickHeader(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), marketing(t, env, "bc:alice", fixtures.ContactAliceID))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	msg := env.CustomerMail.Messages()[0]
	assert.Contains(t, msg.HTML, "unsubscribe", "footer link")
	assert.Contains(t, msg.ListUnsubscribeURL, "/e/u/", "RFC 8058 one-click URL")
	row := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	require.NotNil(t, row.SendingSource)
	assert.Equal(t, sendingsource.KindBroadcasts, *row.SendingSource)
	require.NotNil(t, row.ContactID)
	assert.Equal(t, int64(fixtures.ContactAliceID), *row.ContactID)
	require.NotNil(t, row.LinkOrigin, "the origin its links were built on, for `sphericon doctor` (ADR 0036)")
	assert.Equal(t, "http://local", *row.LinkOrigin)
}

func TestMarketingWithoutTrackerFailsClosed(t *testing.T) {
	env := testhelper.Setup(t)
	m := emailModule(env, senders{sender: env.CustomerMail}, nil, outboundmessages.Config{}, time.Now)

	_, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), marketing(t, env, "bc:notracker", fixtures.ContactAliceID))
	require.ErrorIs(t, err, outboundmessages.ErrNoTracker)
	assert.Empty(t, env.CustomerMail.Messages(), "never sent without an unsubscribe link")
}

func TestRenderErrorIsAPermanentFailureOfThatMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	req := transactional("tx:badliquid", "a@example.com")
	req = withSubject(req, "{% if %}broken")
	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Failed, res.Outcome)
	assert.Empty(t, env.CustomerMail.Messages(), "the raw template is never sent")
	assert.Equal(t, deliverystate.Failed, env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID).DeliveryState)
}

// DmSuspended is suspended by the system: its Request is held, and goes out once the production
// suspension is lifted. (Frozen also carries a Staff hold that outlives the lift.)
func TestSuspendedWorkspaceIsHeldNotConsumed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	suspended := scoped.New(env.DB, fixtures.DmSuspendedID)

	res, err := m.Send(ctx, suspended, marketing(t, env, "bc:held", fixtures.ContactDmSuspendedID))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.WorkspaceSuspended, res.Hold)
	assert.Zero(t, res.MessageID, "nothing is recorded for a hold")
	assert.Empty(t, env.CustomerMail.Messages())

	// Reversible: after the unfreeze the same Request goes out.
	// test writes: the lift is what the test checks: the same Request is held before it and goes out after it
	_, err = testhelper.Module[*suspension.Suspender](env).Unsuspend(ctx, fixtures.DmSuspendedID, suspension.System)
	require.NoError(t, err)
	res, err = m.Send(ctx, suspended, marketing(t, env, "bc:held", fixtures.ContactDmSuspendedID))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

// A pending-deletion Workspace is frozen by its own Hold source (ADR 0043), not the
// suspension: nothing is consumed, and restoring lets the same Request go out.
func TestPendingDeletionWorkspaceIsHeldNotConsumed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	res, err := m.Send(ctx, scoped.New(env.DB, fixtures.DoomedID), marketing(t, env, "bc:deleted", fixtures.ContactDoomedID))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.WorkspacePendingDeletion, res.Hold)
	assert.Zero(t, res.MessageID)
	assert.Empty(t, env.CustomerMail.Messages())

	// The owner's Hold is the same rule: the send gate's reason and wording.
	standing, err := testhelper.Module[*holds.Holds](env).Standing(ctx, scoped.New(env.DB, fixtures.DoomedID))
	require.NoError(t, err)
	owner := standing.Holds()
	reasons := lo.Map(owner, func(h *ent.Hold, _ int) string { return h.ReasonCode })
	require.Equal(t, []string{string(res.Hold)}, reasons)
	assert.Equal(t, string(res.Hold), owner[0].ReasonCode)
	assert.Equal(t, outboundmessages.HoldDetail(res.Hold).In(i18n.English), owner[0].Message)

	tx, err := m.Send(ctx, scoped.New(env.DB, fixtures.DoomedID), transactional("tx:deleted", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, tx.Outcome, "transactional sends are refused too")

	// test writes: the restore lifting the hold is what the test checks
	env.RestoreDoomed(t)
	req := sentFrom(marketing(t, env, "bc:deleted", fixtures.ContactDoomedID), "hello@"+fixtures.SendingDomainDoomedDomain)
	res, err = m.Send(ctx, scoped.New(env.DB, fixtures.DoomedID), req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

func TestUnverifiedFromDomainIsHeld(t *testing.T) {
	env := testhelper.Setup(t)

	req := transactional("tx:unverified", "a@example.com")
	req = sentFrom(req, "noreply@news.acme.com") // fixture domain id 2: unverified
	res, err := newModule(env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.UnverifiedDomain, res.Hold)
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestDomainLosingVerificationAtSignTimeIsHeldAndFreesTheClaim(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	env.CustomerMail.SetErr(messaging.ErrUnverifiedSendingDomain)
	res, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:race", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)

	env.CustomerMail.SetErr(nil)
	res, err = m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:race", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome, "the same Request can run again")
}

func TestNoIntegrationIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	m := emailModule(env, senders{err: messaging.ErrNoProvider}, messagetoken.New(env.Cipher, "s", "http://local", time.Now), outboundmessages.Config{}, time.Now)

	res, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), transactional("tx:noint", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.NoIntegration, res.Hold)
}

// Fixtures: Meridian's stopped relay is shut down by its provider; the send is from the verified
// domain it keeps. New credentials lift the provider's refusal of the old ones.
func TestStoppedProviderAccountIsHeldUntilItSendsAgain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	meridian := scoped.New(env.DB, fixtures.MeridianID)
	req := withEmail(transactional("tx:stopped", "a@example.com"), func(c *outboundmessages.EmailContent) {
		c.FromEmail = "hello@" + fixtures.SendingDomainMeridianKeptDomain
	})
	req.IntegrationID = new(int64(fixtures.IntegrationMeridianStoppedID))

	res, err := m.Send(ctx, meridian, req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.ProviderStopped, res.Hold)
	assert.Empty(t, env.CustomerMail.Messages(), "nothing is handed to a stopped account")

	// The transition under test: new credentials lift the provider's refusal of the old ones.
	// test writes: the Integration update is the step under test: a stopped provider account must be held until it sends again
	_, err = testhelper.Module[*integrations.Module](env).Update(ctx, meridian, fixtures.IntegrationMeridianStoppedID, integrations.UpdateInput{
		Config: patch.Set(integrations.ConfigInput{Generic: &integrations.GenericConfig{
			ProviderID: providers.ID("smtp"), ConnectionID: new(int64(fixtures.ConnectionMeridianSmtpID)), Channel: channels.Email,
			Values: map[string]string{"from": "hello@" + fixtures.SendingDomainMeridianKeptDomain},
		}}),
	})
	require.NoError(t, err)
	res, err = m.Send(ctx, meridian, req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome, "the same Request goes out once the account sends again")
}

// Fixtures: Meridian's default is on probation and in its provider's sandbox; the send is from
// Meridian's verified domain.
func TestProviderOnProbationStillSends(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	req := withEmail(transactional("tx:probation", "a@example.com"), func(c *outboundmessages.EmailContent) {
		c.FromEmail = "hello@" + fixtures.SendingDomainMeridianDomain
	})

	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.MeridianID), req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome, "probation and the sandbox are warnings, not holds")
}

func TestProviderErrorIsRetryableAndReleasesTheClaim(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	env.CustomerMail.SetErr(errors.New("smtp unavailable"))
	_, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:retry", "a@example.com"))
	require.ErrorContains(t, err, "smtp unavailable")
	row := byKey(t, env, "tx:retry")
	assert.Equal(t, deliverystate.Pending, row.DeliveryState)
	assert.Nil(t, row.HandedOverAt, "the claim may be retried: nothing was handed over")
	assert.Nil(t, row.LeaseEndsAt)

	env.CustomerMail.SetErr(nil)
	res, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:retry", "a@example.com"))
	require.NoError(t, err, "a definite provider failure frees the claim immediately")
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.Equal(t, row.ID, res.MessageID, "the same row is reused")
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{row.ID}, outboundIDs(sent))
}

// setupAtStaleClaim is Setup with the Instance's clock, returned, standing at the moment the
// fixture OutboundMessageStaleClaim was claimed (a day before FixturesNow): its claim is live
// there, and lapses as the clock moves on past the lease.
func setupAtStaleClaim(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow().AddDate(0, 0, -1))
	return env, clock
}

func TestLiveClaimBlocksAndStaleClaimIsTakenOver(t *testing.T) {
	env, clock := setupAtStaleClaim(t)
	ctx := t.Context()
	const key = "transactional:fixture-stale-claim"
	req := transactional(key, "lease.demo@codebasics.dev")

	// The fixture claim, just taken by another attempt (within the lease), blocks us.
	_, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), req)
	require.ErrorIs(t, err, outboundmessages.ErrInProgress)
	assert.Empty(t, env.CustomerMail.Messages(), "never two concurrent sends")

	// Abandoned long ago (an hour on, past the lease), it is adopted.
	clock.Advance(time.Hour)
	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{fixtures.OutboundMessageStaleClaimID}, outboundIDs(sent))
}

func TestTheVerifiedAddressRuleIsReadInsideTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.DomOptInID), marketing(t, env, "bc:unverified", fixtures.ContactDomOptInID))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.AddressNotVerified, res.SkippedReason)
}

func TestPreflightReportsHoldsWithoutRecording(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)

	before := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	hold, err := m.Preflight(ctx, scoped.New(env.DB, fixtures.AcmeID), outboundmessages.EmailContent{}, nil)
	require.NoError(t, err)
	assert.Empty(t, hold)
	hold, err = m.Preflight(ctx, scoped.New(env.DB, fixtures.AcmeID), outboundmessages.EmailContent{FromEmail: "x@news.acme.com"}, nil)
	require.NoError(t, err)
	assert.Equal(t, holdreason.UnverifiedDomain, hold)
	after := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	assert.ElementsMatch(t, before, after, "a preflight records nothing")
}

func TestSendTestSkipsEligibilityAndRecordsNothingButHonorsTheFreeze(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	before := env.Unscoped.OutboundMessage.Query().IDsX(ctx)

	// Even a suppressed address can be the target of an explicit author preview.
	res, err := m.SendTest(ctx, scoped.New(env.DB, fixtures.AcmeID), outboundmessages.TestRequest{To: suppressd,
		Content:   outboundmessages.EmailContent{Subject: "[Test] Hi", Body: htmlBody},
		Variables: map[string]any{"first_name": "Alex"}})
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	require.Equal(t, []string{suppressd}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].ListUnsubscribeURL, "/e/u/", "a Test send carries the one-click header of a send (ADR 0256)")
	after := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	assert.ElementsMatch(t, before, after, "a test send records no Outbound message")
	sent := sentEvents(t, env, 0)
	assert.Empty(t, sent)

	// But a suspended Workspace sends nothing, test or not (Frozen is suspended).
	res, err = m.SendTest(ctx, scoped.New(env.DB, fixtures.FrozenID), outboundmessages.TestRequest{To: "a@example.com",
		Content: outboundmessages.EmailContent{Subject: "s", Body: htmlBody}})
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.WorkspaceSuspended, res.Hold)
	msgs = env.CustomerMail.Messages()
	assert.Equal(t, []string{suppressd}, testhelper.MailRecipients(msgs))
}

// reentrantSender lets a test run code from inside the provider call, i.e. while the
// attempt holds its claim — the window in which a slow attempt can outlive its lease.
type reentrantSender struct {
	messaging.EmailSender

	onSend func()
}

func (s *reentrantSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

var _ messaging.DefaultFromer = (*reentrantSender)(nil)

func (s *reentrantSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	if s.onSend != nil {
		hook := s.onSend
		s.onSend = nil // only the first (outer) call re-enters
		hook()
	}
	return s.EmailSender.Send(ctx, msg)
}

// A slow attempt that outlives its lease must not record over the attempt that took
// the claim over: every write is fenced on the claim the attempt holds, so there is
// exactly one record and no message.sent Event of its own: the claim carried the hand-over mark, so
// the takeover recorded Unconfirmed and made no provider call (ADR 0245).
func TestSlowAttemptCannotRecordOverATakeover(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	var second outboundmessages.Result
	var secondErr error

	var m *outboundmessages.Module
	s := &reentrantSender{EmailSender: env.CustomerMail}
	s.onSend = func() {
		// The outer attempt is "slow": its lease is expired, and a retry takes over.
		// test writes: the slow attempt's lease lapsing while it sends is the race the fence guards against.
		env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey("tx:fence")).
			SetLeaseEndsAt(time.Now().Add(-time.Hour)).ExecX(ctx)
		second, secondErr = m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:fence", "a@example.com"))
	}
	m = emailModule(env, senders{sender: s}, messagetoken.New(env.Cipher, "s", "http://local", time.Now), outboundmessages.Config{}, time.Now)

	_, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:fence", "a@example.com"))
	require.ErrorIs(t, err, outboundmessages.ErrInProgress, "the slow attempt lost its claim and must not record")

	require.NoError(t, secondErr)
	assert.Equal(t, outboundmessages.Unconfirmed, second.Outcome, "the claim was handed to the provider: it is not sent again")
	row := byKey(t, env, "tx:fence")
	assert.Equal(t, deliverystate.Unconfirmed, row.DeliveryState)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{row.ID}, outboundIDs(sent), "the takeover made no provider call: only the slow attempt's")
	events := sentEvents(t, env, row.ID)
	assert.Empty(t, events, "the slow attempt recorded no acceptance")
	env.QueuedOne(t, systemevent.MessageUnconfirmed, map[string]any{"outboundMessageId": row.ID, "channel": "email", "reason": "lease_expired"})
}

// The claim row is written through the scoped client, so a Contact of another
// Workspace cannot be attributed to the send.
func TestSendRefusesAForeignContactReference(t *testing.T) {
	env := testhelper.Setup(t)
	req := transactional("tx:foreign-contact", "a@example.com")
	req.ContactID = fixtures.ContactGlobexID

	_, err := newModule(env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)
	require.ErrorIs(t, err, scoped.ErrNotInWorkspace)
	claimed := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.IdempotencyKey("tx:foreign-contact")).IDsX(t.Context())
	assert.Empty(t, claimed)
}

func TestAnAcceptedSendStaysAnonymousAfterErasureDuringTheProviderCall(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsErase))
	sender := &reentrantSender{EmailSender: env.CustomerMail, onSend: func() {
		// test writes: the Erasure during the provider call is the operation under test: the accepted send must stay anonymous
		require.NoError(t, client.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactAliceID)}))
	}}
	m := emailModule(env, senders{sender: sender}, messagetoken.New(env.Cipher, "s", "http://local", time.Now), outboundmessages.Config{}, time.Now)
	req := transactional("tx:erased", fixtures.ContactAliceEmail)
	req.ContactID = fixtures.ContactAliceID

	res, err := m.Send(ctx, acme(env), req)

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	row := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	assert.Nil(t, row.ContactID)
	assert.Empty(t, row.Destination)
	assert.Nil(t, row.Subject)
	queued := sentEvent(t, env, row.ID)
	envelopes := env.QueuedMessages(t, systemevent.MessageSent)
	envelopeIDs := lo.Map(envelopes, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.ID })
	require.Equal(t, []string{queued.Envelope.ID}, envelopeIDs)
	sent := env.Unscoped.Event.Query().Where(event.SourceID(queued.Envelope.SourceID())).OnlyX(ctx)
	assert.Nil(t, sent.ContactID)
	assert.Empty(t, sent.Email)
}

// A release clears the lease end and a takeover raises the attempt and sets a new lease end, but
// claimed_at is the first claim's and never moves (ADR 0245).
func TestClaimedAtIsTheFirstClaimAfterAReleaseAndATakeover(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const key = "tx:first-claim"
	req := transactional(key, "a@example.com")

	env.CustomerMail.SetErr(errors.New("down"))
	_, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), req)
	require.ErrorContains(t, err, "send: down")
	released := byKey(t, env, key)
	require.Equal(t, deliverystate.Pending, released.DeliveryState)
	assert.Nil(t, released.LeaseEndsAt, "a release clears the lease end")
	assert.Equal(t, 1, released.Attempt)

	env.CustomerMail.SetErr(nil)
	res, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	taken := byKey(t, env, key)
	assert.Equal(t, 2, taken.Attempt, "a takeover raises the attempt number")
	assert.True(t, released.ClaimedAt.Equal(taken.ClaimedAt), "claimed_at is unchanged by a release and a takeover")
}

// A takeover of a lapsed claim raises the attempt and sets a new lease end; the attempt that held
// the old number writes nothing.
func TestATakeoverRaisesTheAttemptAndSetsANewLeaseEnd(t *testing.T) {
	env, clock := setupAtStaleClaim(t)
	ctx := t.Context()
	const key = "transactional:fixture-stale-claim"
	before := byKey(t, env, key)
	clock.Advance(time.Hour)

	_, err := newModule(env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional(key, "lease.demo@codebasics.dev"))
	require.NoError(t, err)

	after := byKey(t, env, key)
	assert.Equal(t, before.Attempt+1, after.Attempt)
	assert.True(t, before.ClaimedAt.Equal(after.ClaimedAt))
	require.NotNil(t, after.LeaseEndsAt)
	assert.True(t, after.LeaseEndsAt.After(*before.LeaseEndsAt), "a new lease end")
}

// Failing a lapsed claim reads the lease end: a released claim (no lease end) is failed, a live
// one is not and is reported in progress.
func TestMarkFailedReadsTheLeaseEnd(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	env.CustomerMail.SetErr(errors.New("down"))
	_, err := newModule(env).Send(ctx, s, transactional("tx:lapse-live", "a@example.com"))
	require.ErrorContains(t, err, "send: down")
	// test writes: another attempt's live lease on a released claim is the state under test
	env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey("tx:lapse-live")).
		SetLeaseEndsAt(time.Now().Add(time.Hour)).ExecX(ctx)

	_, err = newModule(env).MarkFailed(ctx, s, "tx:lapse-live", errors.New("spent"))
	require.ErrorIs(t, err, outboundmessages.ErrInProgress)
	live := byKey(t, env, "tx:lapse-live")
	assert.Equal(t, deliverystate.Pending, live.DeliveryState, "a live lease is not failed")

	// test writes: the lease ending (a release) is the state under test
	env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey("tx:lapse-live")).ClearLeaseEndsAt().ExecX(ctx)
	res, err := newModule(env).MarkFailed(ctx, s, "tx:lapse-live", errors.New("spent"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Failed, res.Outcome)
	lapsed := byKey(t, env, "tx:lapse-live")
	assert.Equal(t, deliverystate.Failed, lapsed.DeliveryState)
	require.NotNil(t, lapsed.Failure)
	assert.Equal(t, "spent", *lapsed.Failure)
}

func emailModule(env *testhelper.TestEnv, sender outboundmessages.Senders, tracker *messagetoken.Tracker, cfg outboundmessages.Config, now func() time.Time) *outboundmessages.Module {
	return outboundmessages.New(
		outboundmessages.NewRouting(sender, nil, nil, testhelper.Module[*integrations.Module](env),
			testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(tracker, testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), cfg, now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](env), now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
}
