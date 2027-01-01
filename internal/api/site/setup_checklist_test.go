package site_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setupChecklist(t *testing.T, email string, workspaceID siteapi.EntityID) *siteapi.SiteSetupProgress {
	t.Helper()
	return readSetupChecklist(t, testhelper.Setup(t).SiteActor(t, email), workspaceID)
}

func readSetupChecklist(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.SiteSetupProgress {
	t.Helper()
	out, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return out
}

func TestSiteSetupChecklistHidesAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteSetupChecklistDismiss(t.Context(), siteapi.SiteSetupChecklistDismissParams{WorkspaceID: idStr(fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSetupChecklistDismissalBelongsToTheMember(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	workspaceID := idStr(fixtures.InitechID)
	params := siteapi.SiteSetupChecklistDismissParams{WorkspaceID: workspaceID}

	before := readSetupChecklist(t, member, workspaceID)
	require.False(t, before.Dismissed)
	// test writes: a Member's dismissal is the operation under test.
	require.NoError(t, member.SiteSetupChecklistDismiss(t.Context(), params))
	require.NoError(t, member.SiteSetupChecklistDismiss(t.Context(), params))
	dismissed := readSetupChecklist(t, member, workspaceID)
	assert.True(t, dismissed.Dismissed)
	assert.True(t, dismissed.CompletedAt.Null)
	ownerChecklist := readSetupChecklist(t, owner, workspaceID)
	assert.False(t, ownerChecklist.Dismissed)
}

func TestSiteSetupChecklistStates(t *testing.T) {
	t.Run("empty Workspace", func(t *testing.T) {
		got := setupChecklist(t, fixtures.OwnerSallyEmail, idStr(fixtures.HooliID))
		assert.Empty(t, got.Senders)
		assert.True(t, got.CompletedAt.Null)
	})

	t.Run("Contacts without a sender", func(t *testing.T) {
		got := setupChecklist(t, fixtures.InitechOwnerOlgaEmail, idStr(fixtures.InitechID))
		assert.Empty(t, got.Senders)
		assert.True(t, got.CompletedAt.Null)
	})

	t.Run("already completed Workspace", func(t *testing.T) {
		got := setupChecklist(t, fixtures.KrustyOwnerKentEmail, idStr(fixtures.KrustyID))
		assert.False(t, got.CompletedAt.Null)
	})
}

func TestSiteSetupChecklistStaysIncompleteWithUnverifiedEmailAndAPhoneOnlyContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspaceID := idStr(fixtures.GlobexID)
	read := func() *siteapi.SiteSetupProgress {
		t.Helper()
		return readSetupChecklist(t, c, workspaceID)
	}

	before := read()
	beforeSender := readinessOf(t, before, idStr(fixtures.IntegrationGlobexID))
	assert.Equal(t, siteapi.SiteSetupSenderStatusPendingDNS, beforeSender.Status)
	assert.False(t, beforeSender.RouteReady)
	assert.Equal(t, siteapi.HoldReasonUnverifiedDomain, beforeSender.RouteHold.Value)
	assert.False(t, beforeSender.TransactionalReady)
	assert.True(t, before.CompletedAt.Null)

	_, err := c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{
		Phone: siteapi.NewOptString("+14155550123"),
	}, siteapi.SiteContactsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	after := read()
	assert.True(t, after.CompletedAt.Null)
	assert.Equal(t, before.Senders, after.Senders)
}

func TestSiteSetupChecklistIncludesATelegramBot(t *testing.T) {
	got := setupChecklist(t, fixtures.SabreOwnerSueEmail, testhelper.EID[siteapi.EntityID](fixtures.SabreID))

	sender := readinessOf(t, got, idStr(fixtures.IntegrationSabreTelegramID))
	assert.Equal(t, siteapi.IntegrationChannelTelegram, sender.Channel)
}

func TestSiteSetupChecklistIgnoresTestInboxesAndArchivedIntegrations(t *testing.T) {
	got := setupChecklist(t, fixtures.HollowOwnerEmail, testhelper.EID[siteapi.EntityID](fixtures.HollowID))

	assert.Empty(t, got.Senders)
	assert.True(t, got.CompletedAt.Null)
}

func TestSiteSetupChecklistCompletesOnTransactionalAcceptance(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	send := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	before := readSetupChecklist(t, owner, acme())
	require.True(t, before.CompletedAt.Null)
	defaultSender := readinessOf(t, before, idStr(fixtures.IntegrationAcmeDefaultID))
	assert.True(t, defaultSender.TransactionalReady)
	assert.True(t, defaultSender.RouteReady)
	assert.True(t, defaultSender.RouteHold.Null)
	nonDefault := readinessOf(t, before, idStr(fixtures.IntegrationAcmePostmarkID))
	assert.True(t, nonDefault.RouteReady)
	assert.False(t, nonDefault.TransactionalReady)

	sendEmail := func(key string) *externalapi.MessageResource {
		t.Helper()
		// test writes: the send is the operation whose acceptance completes the checklist once
		result, err := send.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
			TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID),
			Destination: "first@example.com",
		}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString(key)})
		require.NoError(t, err)
		require.Equal(t, externalapi.MessageDeliveryStateSent, result.DeliveryState)
		return result
	}
	first := sendEmail("first-send")
	completed := readSetupChecklist(t, owner, acme()).CompletedAt
	require.False(t, completed.Null)
	assert.Equal(t, time.Time(first.SentAt.Value), time.Time(completed.Value))

	clock.Advance(time.Minute)
	assert.Equal(t, first.ID, sendEmail("first-send").ID)
	assert.NotEqual(t, first.ID, sendEmail("second-send").ID)
	checklist := readSetupChecklist(t, owner, acme())
	assert.Equal(t, completed, checklist.CompletedAt)

	domain, err := owner.SiteSendingDomainsVerify(t.Context(), siteapi.SiteSendingDomainsVerifyParams{
		WorkspaceID: acme(), SendingDomainID: idStr(fixtures.SendingDomainCodebasicsID),
	})
	require.NoError(t, err)
	assert.False(t, domain.Verified, "the sender lost verification")
	checklist = readSetupChecklist(t, owner, acme())
	assert.Equal(t, completed, checklist.CompletedAt)
	readiness := readinessOf(t, checklist, idStr(fixtures.IntegrationAcmeDefaultID))
	assert.Equal(t, siteapi.SiteSetupSenderStatusPendingDNS, readiness.Status)
	assert.False(t, readiness.TransactionalReady)
	_, found := testhelper.AttentionItemAbout(attentionOf(t, owner, acme()), siteapi.AttentionKindSendingDomainVerificationLost, fixtures.SendingDomainCodebasicsID)
	assert.True(t, found, "a broken route is reported in Needs attention")
}

func readinessOf(t *testing.T, checklist *siteapi.SiteSetupProgress, id siteapi.EntityID) siteapi.SiteSetupSender {
	t.Helper()
	for _, sender := range checklist.Senders {
		if sender.ID == id {
			return sender
		}
	}
	t.Fatalf("sender %s missing from the Setup checklist", id)
	return siteapi.SiteSetupSender{}
}

func TestSiteSetupChecklistStaysCompleteAfterDeliveryBounce(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	draft := idStr(fixtures.BroadcastDraftOnPostmarkID)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: draft}
	broadcast, err := owner.SiteEmailBroadcastsGet(ctx, params)
	require.NoError(t, err)
	// test writes: the fixture already uses the Postmark sender. Its accepted send completes setup.
	_, err = owner.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{
		Revision: broadcast.Revision,
	}, siteapi.SiteBroadcastsSendParams{WorkspaceID: acme(), BroadcastID: draft})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	completed := readSetupChecklist(t, owner, acme()).CompletedAt
	require.False(t, completed.Null)

	sends := env.CustomerMail.Messages()
	require.NotEmpty(t, sends)
	body := testhelper.Document(t, map[string]any{
		"RecordType": "Bounce", "ID": 3009, "Type": "HardBounce", "Email": sends[0].To, "MessageID": "<test-1@sphericon.test>",
	})
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationAcmePostmarkIngestKey).String(), strings.NewReader(body))
	req.SetBasicAuth("postmark-user", "postmark-test-token-"+"0123456789")
	require.Equal(t, http.StatusOK, env.Serve(req).Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	bounced, err := owner.SiteEmailBroadcastsGet(ctx, params)
	require.NoError(t, err)
	require.EqualValues(t, 1, bounced.Stats.HardBouncedCount)
	afterBounce := readSetupChecklist(t, owner, acme())
	assert.Equal(t, completed, afterBounce.CompletedAt)
}

func TestSiteSetupChecklistCompletesOnTelegramBroadcastAcceptance(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTelegram(t)
	owner := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspace := idStr(fixtures.LacunaID)
	draft := idStr(fixtures.BroadcastLacunaTelegramHelloID)
	before, err := owner.SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{
		WorkspaceID: workspace, BroadcastID: draft,
	})
	require.NoError(t, err)

	_, err = owner.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{
		Revision: before.Revision,
	}, siteapi.SiteBroadcastsSendParams{WorkspaceID: workspace, BroadcastID: draft})
	require.NoError(t, err)
	queued := readSetupChecklist(t, owner, workspace)
	assert.True(t, queued.CompletedAt.Null, "queued Broadcasts do not complete setup")

	env.DeliverQueuedBroadcasts(t)

	sent, err := owner.SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{
		WorkspaceID: workspace, BroadcastID: draft,
	})
	require.NoError(t, err)
	require.EqualValues(t, 4, sent.Stats.SentCount)
	checklist := readSetupChecklist(t, owner, workspace)
	assert.False(t, checklist.CompletedAt.Null, "Telegram acceptance needs no delivery receipt")
}

// Reach has turned the verified address rule off, so the Contact the Event itself creates, whose address
// nothing verified, is mailed (ADR 0428).
func TestSiteSetupChecklistCompletesOnAutomationAcceptanceForAnEventSuppliedRecipient(t *testing.T) {
	resolver := dnstest.Resolver(t, map[string]mockdns.Zone{
		"example.com.": {MX: []net.MX{{Host: "mail.example.com.", Pref: 10}}},
	})
	// A send step holds its Enrollment fence while the provider send uses a separate transaction.
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithMailResolver(resolver))
	owner := env.SiteActor(t, fixtures.ReachOwnerEmail)
	workspace := idStr(fixtures.ReachID)
	// test writes: the generated key is used to prove the Event source accepts the first recipient
	key, err := owner.SiteEventSourcesAddInput(t.Context(), &siteapi.SiteCreateEventSourceInput{Name: "Website"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceID: workspace, Platform: "segment"})
	require.NoError(t, err)
	const recipient = "new-recipient@example.com"
	event := testhelper.Document(t, map[string]any{
		"type": "track", "channel": "server", "userId": "new-recipient", "messageId": "first-event",
		"event": "active_reach", "context": map[string]any{"traits": map[string]any{"email": recipient}},
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(event))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key.Key)
	result := env.Serve(req)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	before := readSetupChecklist(t, owner, workspace)
	assert.True(t, before.CompletedAt.Null, "recording a new recipient does not complete setup")

	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})

	require.Contains(t, testhelper.MailRecipients(env.CustomerMail.Messages()), recipient)
	checklist := readSetupChecklist(t, owner, workspace)
	assert.False(t, checklist.CompletedAt.Null)
}

func TestSiteSetupChecklistIgnoresARefusedTransactionalSend(t *testing.T) {
	env := testhelper.Setup(t)
	env.CustomerMail.SetErr(messaging.ErrUnverifiedSendingDomain)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	send := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	// test writes: a send the provider refuses leaves the checklist incomplete
	_, err := send.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID),
		Destination: "first@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	checklist := readSetupChecklist(t, owner, acme())
	assert.True(t, checklist.CompletedAt.Null)
}
