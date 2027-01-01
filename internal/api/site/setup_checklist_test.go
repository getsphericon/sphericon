package site_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/foxcpp/go-mockdns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// kickoffCompleted is when Kickoff completed its Setup.
var kickoffCompleted = time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)

// setupCompletedAt is when the Workspace completed its Setup, nil before it did. Which sends complete it is
// TestTheFirstRealSendOfASurfaceThatCountsCompletesTheSetup.
func setupCompletedAt(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *time.Time {
	t.Helper()
	at, err := testhelper.Module[*workspaces.Module](env).SetupCompletedAt(t.Context(), scoped.New(env.DB, workspaceID))
	require.NoError(t, err)
	return momentInUTC(at)
}

func momentInUTC(at *time.Time) *time.Time {
	if at == nil {
		return nil
	}
	return new(at.UTC())
}

// setupDismissedAt is when the Member dismissed the checklist of the Workspace, nil before they did.
func setupDismissedAt(t *testing.T, env *testhelper.TestEnv, workspaceID, userID int64) *time.Time {
	t.Helper()
	row, err := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(workspaceID), membership.UserID(userID)).Only(t.Context())
	require.NoError(t, err)
	return momentInUTC(row.SetupDismissedAt)
}

func TestSiteSetupChecklistGetHidesAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.GlobexID)}

	_, err := john.SiteSetupChecklistGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSetupChecklistDismissHidesAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSetupChecklistDismissParams{WorkspaceID: eid(fixtures.GlobexID)}

	err := john.SiteSetupChecklistDismiss(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	dismissed := setupDismissedAt(t, env, fixtures.GlobexID, fixtures.OwnerJaneID)
	assert.Nil(t, dismissed)
}

// A dismissal hides the checklist from the Member who made it only.
func TestSiteSetupChecklistDismissBelongsToTheMember(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	maxim := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	params := siteapi.SiteSetupChecklistDismissParams{WorkspaceID: eid(fixtures.InitechID)}

	err := maxim.SiteSetupChecklistDismiss(t.Context(), params)

	require.NoError(t, err)
	byMax := setupDismissedAt(t, env, fixtures.InitechID, fixtures.InitechMemberMaxID)
	assert.Equal(t, &at, byMax)
	byOlga := setupDismissedAt(t, env, fixtures.InitechID, fixtures.InitechOwnerOlgaID)
	assert.Nil(t, byOlga)
	completed := setupCompletedAt(t, env, fixtures.InitechID)
	assert.Nil(t, completed)
}

func TestSiteSetupChecklistDismissAgainKeepsTheFirst(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteSetupChecklistDismissParams{WorkspaceID: eid(fixtures.ForklessID)}

	err := fern.SiteSetupChecklistDismiss(t.Context(), params)

	require.NoError(t, err)
	dismissed := setupDismissedAt(t, env, fixtures.ForklessID, fixtures.ForktonOwnerFernID)
	assert.Equal(t, new(time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC)), dismissed)
}

func TestSiteSetupChecklistGetSaysWhetherTheMemberDismissedIt(t *testing.T) {
	for email, dismissed := range map[string]bool{fixtures.ForktonOwnerFernEmail: true, fixtures.ForktonMemberFinnEmail: false} {
		t.Run(email, func(t *testing.T) {
			env := testhelper.Setup(t)
			member := env.SiteActor(t, email)
			params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.ForklessID)}

			checklist, err := member.SiteSetupChecklistGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, dismissed, checklist.Dismissed)
		})
	}
}

// Contacts are no sender, and neither is a test inbox or an archived Integration.
func TestSiteSetupChecklistGetWithoutASender(t *testing.T) {
	for name, tc := range map[string]struct {
		email     string
		workspace int64
	}{
		"empty Workspace":                   {fixtures.OwnerSallyEmail, fixtures.HooliID},
		"Contacts":                          {fixtures.InitechOwnerOlgaEmail, fixtures.InitechID},
		"test inbox, archived Integrations": {fixtures.HollowOwnerEmail, fixtures.HollowID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(tc.workspace)}

			checklist, err := owner.SiteSetupChecklistGet(t.Context(), params)

			require.NoError(t, err)
			assert.Empty(t, checklist.Senders)
			assert.True(t, checklist.CompletedAt.Null)
		})
	}
}

func TestSiteSetupChecklistGetOfACompletedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.KickoffID)}

	checklist, err := fern.SiteSetupChecklistGet(t.Context(), params)

	require.NoError(t, err)
	completed := time.Time(checklist.CompletedAt.Value).UTC()
	assert.Equal(t, kickoffCompleted, completed)
}

// readinessOf is the sender in the checklist.
func readinessOf(t *testing.T, checklist *siteapi.SiteSetupProgress, id int64) siteapi.SiteSetupSender {
	t.Helper()
	for _, sender := range checklist.Senders {
		if sender.ID == eid(id) {
			return sender
		}
	}
	t.Fatalf("sender %d missing from the Setup checklist", id)
	return siteapi.SiteSetupSender{}
}

// A sender whose domain is not verified holds every route.
func TestSiteSetupChecklistGetHoldsAnUnverifiedSender(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.GlobexID)}

	checklist, err := jane.SiteSetupChecklistGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, checklist.CompletedAt.Null)
	sender := readinessOf(t, checklist, fixtures.IntegrationGlobexID)
	assert.Equal(t, siteapi.SiteSetupSenderStatusPendingDNS, sender.Status)
	assert.False(t, sender.RouteReady)
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonUnverifiedDomain), sender.RouteHold)
	assert.False(t, sender.TransactionalReady)
}

// Transactional email goes through the default sender, so another one is ready for the rest only.
func TestSiteSetupChecklistGetReadsTheReadinessOfEachSender(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: acme()}

	checklist, err := john.SiteSetupChecklistGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, checklist.CompletedAt.Null)
	byDefault := readinessOf(t, checklist, fixtures.IntegrationAcmeDefaultID)
	assert.True(t, byDefault.RouteReady)
	assert.True(t, byDefault.RouteHold.Null)
	assert.True(t, byDefault.TransactionalReady)
	other := readinessOf(t, checklist, fixtures.IntegrationAcmePostmarkID)
	assert.True(t, other.RouteReady)
	assert.False(t, other.TransactionalReady)
}

func TestSiteSetupChecklistGetIncludesATelegramBot(t *testing.T) {
	env := testhelper.Setup(t)
	sue := env.SiteActor(t, fixtures.SabreOwnerSueEmail)
	params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.SabreID)}

	checklist, err := sue.SiteSetupChecklistGet(t.Context(), params)

	require.NoError(t, err)
	bot := readinessOf(t, checklist, fixtures.IntegrationSabreTelegramID)
	assert.Equal(t, siteapi.IntegrationChannelTelegram, bot.Channel)
}

// A Contact completes nothing.
func TestSiteContactsCreateLeavesTheSetupIncomplete(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := &siteapi.SiteCreateContactInput{Phone: siteapi.NewOptString("+14155550123")}

	_, err := jane.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	completed := setupCompletedAt(t, env, fixtures.GlobexID)
	assert.Nil(t, completed)
}

func TestATransactionalEmailTheProviderTakesCompletesTheSetup(t *testing.T) {
	env := testhelper.Setup(t)
	shop := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	form := fakeTransactionalEmailForm(gofakeit.New(1), fixtures.TemplateWithVariablesID)

	// test writes: the send is the operation under test, which completes the Setup or does not
	message, err := shop.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	require.Equal(t, externalapi.MessageDeliveryStateSent, message.DeliveryState)
	completed := setupCompletedAt(t, env, fixtures.AcmeID)
	require.NotNil(t, completed)
	// The response says it to the second.
	sentAt := time.Time(message.SentAt.Value).UTC()
	assert.Equal(t, sentAt, completed.Truncate(time.Second))
}

func TestATransactionalEmailTheProviderRefusesLeavesTheSetupIncomplete(t *testing.T) {
	env := testhelper.Setup(t)
	env.CustomerMail.SetErr(messaging.ErrUnverifiedSendingDomain)
	shop := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	form := fakeTransactionalEmailForm(gofakeit.New(1), fixtures.TemplateWithVariablesID)

	// test writes: the send is the operation under test, which completes the Setup or does not
	_, err := shop.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	completed := setupCompletedAt(t, env, fixtures.AcmeID)
	assert.Nil(t, completed)
}

// The Setup completes once (ADR 0298): a later send does not move it.
func TestALaterSendKeepsWhenTheSetupCompleted(t *testing.T) {
	env := testhelper.Setup(t)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KickoffID, apitokens.ScopeEmailsSend))
	form := fakeTransactionalEmailForm(gofakeit.New(1), fixtures.TemplateKickoffReceiptID)

	// test writes: the send is the operation under test, which completes the Setup or does not
	message, err := shop.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	require.Equal(t, externalapi.MessageDeliveryStateSent, message.DeliveryState)
	completed := setupCompletedAt(t, env, fixtures.KickoffID)
	assert.Equal(t, &kickoffCompleted, completed)
}

// Nor does a sender that broke undo it.
func TestALostVerificationKeepsTheSetupComplete(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: eid(fixtures.KickoffID), SendingDomainID: eid(fixtures.SendingDomainKickoffID)}

	domain, err := fern.SiteSendingDomainsVerify(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, domain.Verified)
	completed := setupCompletedAt(t, env, fixtures.KickoffID)
	assert.Equal(t, &kickoffCompleted, completed)
}

// Nor a bounce of what was sent.
func TestABounceKeepsTheSetupComplete(t *testing.T) {
	env := testhelper.Setup(t)
	body := testhelper.Document(t, map[string]any{
		"RecordType": "Bounce", "ID": 3009, "Type": "HardBounce", "Email": "bea@kickoff.test", "MessageID": "<kickoff-bea@mail.kickoff.test>",
	})
	notice := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationKickoffPostmarkIngestKey).String(), strings.NewReader(body))
	notice.SetBasicAuth("postmark-user", "postmark-test-token-"+"0123456789")

	reply := env.Serve(notice)

	require.Equal(t, http.StatusOK, reply.Code, reply.Body.String())
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), fixtures.OutboundMessageKickoffBeaID)
	require.NoError(t, err)
	assert.NotNil(t, message.BouncedAt)
	completed := setupCompletedAt(t, env, fixtures.KickoffID)
	assert.Equal(t, &kickoffCompleted, completed)
}

// A queued Broadcast does not complete the Setup, and the Telegram API's acceptance does: it needs no delivery
// receipt.
func TestATelegramBroadcastCompletesTheSetupWhenItIsSent(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	env.Telegram.AddBotToken(testhelper.LacunaTelegramBotID, testhelper.LacunaTelegramUsername, testhelper.LacunaTelegramToken)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.LacunaID), BroadcastID: eid(fixtures.BroadcastLacunaTelegramHelloID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := lena.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	queued := setupCompletedAt(t, env, fixtures.LacunaID)
	assert.Nil(t, queued)
	env.DeliverQueuedBroadcasts(t)
	sent := setupCompletedAt(t, env, fixtures.LacunaID)
	assert.Equal(t, &at, sent)
}

// Firsthail has turned the verified address rule off, so the Contact the Event itself creates, whose address
// nothing verified, is mailed (ADR 0428).
func TestAnAutomationThatMailsTheRecipientOfAnEventCompletesTheSetup(t *testing.T) {
	resolver := dnstest.Resolver(t, map[string]mockdns.Zone{
		"example.com.": {MX: []net.MX{{Host: "mail.example.com.", Pref: 10}}},
	})
	// A send step holds its Enrollment fence while the provider send uses a separate transaction.
	at := time.Now().UTC().Truncate(time.Second)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithMailResolver(resolver), testhelper.WithClock(func() time.Time { return at }))
	event := testhelper.Document(t, map[string]any{
		"type": "track", "channel": "server", "userId": "new-recipient", "messageId": "first-event",
		"event": "first_hail", "context": map[string]any{"traits": map[string]any{"email": "new-recipient@example.com"}},
	})
	track := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(event))
	track.Header.Set("Content-Type", "application/json")
	track.Header.Set("Authorization", "Bearer omes_firsthailseg_"+"firsthail-segment-secret-000000000000000")

	reply := env.Serve(track)

	require.Equal(t, http.StatusOK, reply.Code, reply.Body.String())
	recorded := setupCompletedAt(t, env, fixtures.FirsthailID)
	assert.Nil(t, recorded)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{"new-recipient@example.com"}, recipients)
	mailed := setupCompletedAt(t, env, fixtures.FirsthailID)
	assert.Equal(t, &at, mailed)
}
