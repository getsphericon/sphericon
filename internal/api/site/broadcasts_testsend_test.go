package site_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/outboundmessage"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// testSendAsJane is a Test send of Globex's draft by Jane, its owner, for the tests of the System
// sender's own provider (system_sender_test.go).
func testSendAsJane(_ *testhelper.TestEnv, c *siteapi.Client, to string) (*siteapi.TestSendEmailBroadcastResult, error) {
	// test writes: the test send is the operation under test: every caller asserts the message it sends
	return c.SiteEmailBroadcastsTestSend(context.Background(), &siteapi.SiteTestSendEmailBroadcastInput{Email: siteapi.EmailAddress(to)}, globexTestSend)
}

// globexTestSend is the Test send of Globex's draft. Globex has no verified Sending domain and Jane owns
// it: the Test send falls back to the System sender (ADR 0041).
var globexTestSend = siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(fixtures.BroadcastGlobexID)}

// asJane is the scope of Globex acting as Jane, as her session does.
func asJane(env *testhelper.TestEnv) *ent.Scoped {
	return env.Bus.Act(env.DB.Scoped(fixtures.GlobexID), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJaneID)})
}

// spendJanesHour makes the Test sends from the System sender that Jane may ask for in an hour.
func spendJanesHour(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	for range throttle.TestSendPerUserHour {
		// test writes: the spent budget is the input of the Test send under test
		_, err := testhelper.Module[*broadcasts.Module](env).SendEmailTest(t.Context(), asJane(env), fixtures.BroadcastGlobexID, outboundmessages.EmailTestAddress{Email: fixtures.OwnerJaneEmail})
		require.NoError(t, err)
	}
}

// Without a verified Sending domain the System sender makes the Test send, to the User who asks. It
// leaves no Outbound message and no message.sent Event, and does not complete the setup.
func TestSiteTestSendWithoutAVerifiedDomainGoesFromTheSystemSender(t *testing.T) {
	env := testhelper.Setup(t)
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	sentEvents := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.GlobexID), event.Action(systemevent.MessageSent)).IDsX(t.Context())
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJaneEmail}

	result, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFrom), result.From)
	assert.Equal(t, siteapi.TestSendSenderSystem, result.Sender)
	mails := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(mails))
	assert.Equal(t, testhelper.SystemFrom, mails[0].From.String())
	customerMail := env.CustomerMail.Messages()
	assert.Empty(t, customerMail)
	messagesAfter := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	assert.ElementsMatch(t, messages, messagesAfter)
	recordedAfter := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.GlobexID), event.Action(systemevent.MessageSent)).IDsX(t.Context())
	assert.ElementsMatch(t, sentEvents, recordedAfter)
	completedAt, err := testhelper.Module[*workspaces.Module](env).SetupCompletedAt(t.Context(), env.DB.Scoped(fixtures.GlobexID))
	require.NoError(t, err)
	assert.Empty(t, completedAt)
}

func TestSiteTestSendWithoutAVerifiedDomainMatchesTheAskersAddressCaseInsensitively(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "JANE@Globex.test"}

	_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, recipients)
}

func TestSiteTestSendWithoutAVerifiedDomainRefusesAnyOtherRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"}

	_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "your own address")
	systemMail := env.SystemMail.Messages()
	assert.Empty(t, systemMail)
	customerMail := env.CustomerMail.Messages()
	assert.Empty(t, customerMail)
}

// A User asks the System sender for five Test sends an hour; the refusal says when a slot frees.
func TestSiteTestSendFromTheSystemSenderIsCappedPerUserPerHour(t *testing.T) {
	env := testhelper.Setup(t)
	spendJanesHour(t, env)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJaneEmail}

	_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	var limited *siteapi.SiteErrorStatusCodeWithHeaders
	require.ErrorAs(t, err, &limited)
	assert.Equal(t, http.StatusTooManyRequests, limited.StatusCode)
	assert.NotEmpty(t, testhelper.SiteMessage(limited.Response))
	assert.Equal(t, `"test-send";q=5`, limited.RateLimitPolicy.Value)
	assert.Positive(t, limited.RetryAfter.Value)
	recipients := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, slices.Repeat([]string{fixtures.OwnerJaneEmail}, 5), recipients, "the refused one sent nothing")
}

// A Workspace asks for twenty a day, whoever asks: Jane spends her hourly budget four times over, an
// hour apart, and Mary, with a budget of her own, is the twenty-first.
func TestSiteTestSendFromTheSystemSenderIsCappedPerWorkspacePerDay(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	for range 4 {
		spendJanesHour(t, env)
		clock.Advance(61 * time.Minute)
	}
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.MemberMaryEmail}

	_, err := mary.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	var limited *siteapi.SiteErrorStatusCodeWithHeaders
	require.ErrorAs(t, err, &limited)
	assert.Equal(t, http.StatusTooManyRequests, limited.StatusCode)
	assert.NotEmpty(t, testhelper.SiteMessage(limited.Response))
	assert.Equal(t, `"test-send";q=20`, limited.RateLimitPolicy.Value)
	recipients := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, slices.Repeat([]string{fixtures.OwnerJaneEmail}, 20), recipients, "the refused one sent nothing")
}

func TestSiteTestSendFromASuspendedWorkspaceIsRefusedWithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	fran := env.SiteActor(t, fixtures.TestSendFrozenOwnerFranEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.TestSendFrozenID), BroadcastID: eid(fixtures.BroadcastTestSendFrozenDraftID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.TestSendFrozenOwnerFranEmail}

	_, err := fran.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "suspended")
	// The notice of the suspension itself is the only mail.
	tests := lo.Reject(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) bool { return strings.Contains(m.Subject, "suspended") })
	assert.Empty(t, tests)
}

// An Instance with no System sender, or with one that names no From, says that it sends no mail.
func TestSiteTestSendOnAnInstanceThatCannotSendIsRefusedWithItsReason(t *testing.T) {
	for name, option := range map[string]testhelper.Option{
		"no System sender":               testhelper.WithoutSystemSender(),
		"a System sender without a From": testhelper.WithSystemSenderWithoutFrom(),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, option)
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJaneEmail}

			_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), "outbound mail is not configured")
			systemMail := env.SystemMail.Messages()
			assert.Empty(t, systemMail)
		})
	}
}

// With a verified domain the Test send goes from it, through the Workspace's Integration, to any address
// the author names. It does not complete the setup.
func TestSiteTestSendWithAVerifiedDomainGoesThroughTheWorkspacesIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "anyone@example.com"}

	result, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EmailAddress("hello@codebasics.dev"), result.From)
	assert.Equal(t, siteapi.TestSendSenderIntegration, result.Sender)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{"anyone@example.com"}, recipients)
	systemMail := env.SystemMail.Messages()
	assert.Empty(t, systemMail)
	completedAt, err := testhelper.Module[*workspaces.Module](env).SetupCompletedAt(t.Context(), env.DB.Scoped(fixtures.AcmeID))
	require.NoError(t, err)
	assert.Empty(t, completedAt)
}

// The Broadcast's own Test inbox keeps the Test send, whoever it is addressed to, and not the System
// sender. A captured preview still names the From it went out from.
func TestSiteTestSendOfABroadcastOnATestInboxIsCapturedEvenToAnotherAddress(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(fixtures.BroadcastGlobexOnInboxID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"}

	result, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, result.Captured)
	assert.Equal(t, siteapi.TestSendSenderIntegration, result.Sender)
	assert.NotEmpty(t, result.From)
	systemMail := env.SystemMail.Messages()
	assert.Empty(t, systemMail)
}
